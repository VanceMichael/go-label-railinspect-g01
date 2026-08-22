package service_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/auth"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/repository/postgres"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/service"
)

func TestDeactivationFailureDoesNotPartiallyDisableAccount(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := postgres.Open(ctx, postgres.EnvURL())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := postgres.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	const tenantID = "railinspect-tenant-0003"
	const actorID = "railinspect-actor-0003"
	const targetID = "railinspect-target-0003"
	const actorToken = "railinspect-actor-token-0003"
	const targetTokenA = "railinspect-target-token-a-0003"
	const targetTokenB = "railinspect-target-token-b-0003"
	const triggerName = "railinspect_block_target_revocations_0003"
	const functionName = "railinspect_block_target_revocations_fn_0003"

	_, _ = db.Pool.Exec(ctx, "DROP TRIGGER IF EXISTS "+triggerName+" ON sessions")
	_, _ = db.Pool.Exec(ctx, "DROP FUNCTION IF EXISTS "+functionName+"()")
	_, _ = db.Pool.Exec(ctx, "DELETE FROM sessions WHERE user_id IN ($1,$2)", actorID, targetID)
	_, _ = db.Pool.Exec(ctx, "DELETE FROM users WHERE id IN ($1,$2)", actorID, targetID)
	_, _ = db.Pool.Exec(ctx, "INSERT INTO tenants(id,name,active,created_at) VALUES($1,$2,true,$3) ON CONFLICT(id) DO NOTHING", tenantID, "RailInspect atomicity", time.Now().UTC())
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = db.Pool.Exec(cleanupCtx, "DROP TRIGGER IF EXISTS "+triggerName+" ON sessions")
		_, _ = db.Pool.Exec(cleanupCtx, "DROP FUNCTION IF EXISTS "+functionName+"()")
		_, _ = db.Pool.Exec(cleanupCtx, "DELETE FROM sessions WHERE user_id IN ($1,$2)", actorID, targetID)
		_, _ = db.Pool.Exec(cleanupCtx, "DELETE FROM users WHERE id IN ($1,$2)", actorID, targetID)
	}()

	store := postgres.NewStore(db)
	now := time.Now().UTC()
	actor := domain.User{ID: actorID, TenantID: tenantID, Email: "controller-0003@railinspect.test", Role: domain.RoleTrackController, Active: true, CreatedAt: now}
	target := domain.User{ID: targetID, TenantID: tenantID, Email: "engineer-0003@railinspect.test", Role: domain.RoleQualityEngineer, Active: true, CreatedAt: now}
	for _, user := range []domain.User{actor, target} {
		if err := store.CreateUser(ctx, user); err != nil {
			t.Fatal(err)
		}
	}
	for _, session := range []domain.Session{
		{ID: "railinspect-session-actor-0003", UserID: actorID, TokenHash: auth.HashToken(actorToken), ExpiresAt: now.Add(time.Hour), CreatedAt: now},
		{ID: "railinspect-session-target-a-0003", UserID: targetID, TokenHash: auth.HashToken(targetTokenA), ExpiresAt: now.Add(time.Hour), CreatedAt: now},
		{ID: "railinspect-session-target-b-0003", UserID: targetID, TokenHash: auth.HashToken(targetTokenB), ExpiresAt: now.Add(time.Hour), CreatedAt: now},
	} {
		if err := store.CreateSession(ctx, session); err != nil {
			t.Fatal(err)
		}
	}

	_, err = db.Pool.Exec(ctx, "CREATE OR REPLACE FUNCTION "+functionName+"() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.user_id = '"+targetID+"' AND NEW.revoked_at IS NOT NULL THEN RAISE EXCEPTION 'session revocation unavailable'; END IF; RETURN NEW; END $$")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Pool.Exec(ctx, "CREATE TRIGGER "+triggerName+" BEFORE UPDATE OF revoked_at ON sessions FOR EACH ROW EXECUTE FUNCTION "+functionName+"()"); err != nil {
		t.Fatal(err)
	}

	app := service.NewApplication(store, time.Hour, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := app.DeactivateUser(ctx, actorToken, targetID); err == nil {
		t.Fatal("expected session revocation failure")
	}
	failedUser, err := store.GetUser(ctx, targetID)
	if err != nil {
		t.Fatal(err)
	}
	if !failedUser.Active || failedUser.DeactivatedAt != nil {
		t.Fatalf("failed deactivation changed account: %#v", failedUser)
	}
	for _, token := range []string{targetTokenA, targetTokenB} {
		session, getErr := store.GetSession(ctx, token)
		if getErr != nil {
			t.Fatal(getErr)
		}
		if session.RevokedAt != nil {
			t.Fatalf("failed deactivation revoked session %s: %#v", token, session)
		}
	}

	if _, err = db.Pool.Exec(ctx, "DROP TRIGGER "+triggerName+" ON sessions"); err != nil {
		t.Fatal(err)
	}
	if err := app.DeactivateUser(ctx, actorToken, targetID); err != nil {
		t.Fatalf("deactivation did not recover after storage failure: %v", err)
	}
	finalUser, err := store.GetUser(ctx, targetID)
	if err != nil {
		t.Fatal(err)
	}
	if finalUser.Active || finalUser.DeactivatedAt == nil {
		t.Fatalf("successful deactivation left account active: %#v", finalUser)
	}
	for _, token := range []string{targetTokenA, targetTokenB} {
		session, getErr := store.GetSession(ctx, token)
		if getErr != nil {
			t.Fatal(getErr)
		}
		if session.RevokedAt == nil {
			t.Fatalf("successful deactivation did not revoke session %s", token)
		}
	}
	actorSession, err := store.GetSession(ctx, actorToken)
	if err != nil {
		t.Fatal(err)
	}
	if actorSession.RevokedAt != nil {
		t.Fatalf("actor session was unexpectedly affected: %#v", actorSession)
	}
}
