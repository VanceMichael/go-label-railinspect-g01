package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/auth"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/repository/memory"
)

// failingDeactivationStore embeds a real in-memory store and overrides only the
// atomic deactivation method to simulate a persistence failure of the session
// revocation, the way a rolled-back database transaction would leave every row
// untouched. All other calls delegate to the underlying store.
type failingDeactivationStore struct {
	*memory.Store
	deactivationErr error
}

func (f *failingDeactivationStore) DeactivateUserAndRevokeSessions(ctx context.Context, id string, at time.Time) error {
	if f.deactivationErr != nil {
		return f.deactivationErr
	}
	return f.Store.DeactivateUserAndRevokeSessions(ctx, id, at)
}

// TestDeactivateUserFailureLeavesUserActiveAndSessionsUnrevoked is the field-flow
// contract for business labels railinspect-tenant-0003, railinspect-actor-0003,
// railinspect-target-0003, railinspect-actor-token-0003,
// railinspect-target-token-a-0003, railinspect-target-token-b-0003,
// railinspect-session-actor-0003, railinspect-session-target-a-0003,
// railinspect-session-target-b-0003: when the session-revocation persistence step
// fails, the deactivation request must return an error, the target user must
// remain active with deactivated_at nil, and both pre-existing target sessions
// must remain unrevoked.
func TestDeactivateUserFailureLeavesUserActiveAndSessionsUnrevoked(t *testing.T) {
	const (
		tenant            = "railinspect-tenant-0003"
		actor             = "railinspect-actor-0003"
		target            = "railinspect-target-0003"
		actorToken        = "railinspect-actor-token-0003"
		targetTokenA      = "railinspect-target-token-a-0003"
		targetTokenB      = "railinspect-target-token-b-0003"
		actorSessionID    = "railinspect-session-actor-0003"
		targetSessionAID  = "railinspect-session-target-a-0003"
		targetSessionBID  = "railinspect-session-target-b-0003"
		persistenceFailed = "railinspect: session revocation persistence failed"
	)
	now := time.Date(2026, time.August, 23, 9, 0, 0, 0, time.UTC)

	store := &failingDeactivationStore{
		Store:           memory.New(),
		deactivationErr: errors.New(persistenceFailed),
	}
	app := NewApplication(store, time.Hour, nil).WithClock(domain.FixedClock{T: now})

	hash, err := auth.HashPassword("actor-secret")
	if err != nil {
		t.Fatal(err)
	}
	actorUser := domain.User{ID: actor, TenantID: tenant, Email: "actor@railinspect.local", PasswordHash: hash, Role: domain.RoleTrackController, Active: true, CreatedAt: now}
	if err := store.CreateUser(context.Background(), actorUser); err != nil {
		t.Fatal(err)
	}
	actorSession := domain.Session{ID: actorSessionID, UserID: actor, TokenHash: auth.HashToken(actorToken), ExpiresAt: now.Add(time.Hour), CreatedAt: now}
	if err := store.CreateSession(context.Background(), actorSession); err != nil {
		t.Fatal(err)
	}

	targetHash, err := auth.HashPassword("target-secret")
	if err != nil {
		t.Fatal(err)
	}
	targetUser := domain.User{ID: target, TenantID: tenant, Email: "target@railinspect.local", PasswordHash: targetHash, Role: domain.RoleInspectionPlanner, Active: true, CreatedAt: now}
	if err := store.CreateUser(context.Background(), targetUser); err != nil {
		t.Fatal(err)
	}
	targetSessionA := domain.Session{ID: targetSessionAID, UserID: target, TokenHash: auth.HashToken(targetTokenA), ExpiresAt: now.Add(time.Hour), CreatedAt: now}
	if err := store.CreateSession(context.Background(), targetSessionA); err != nil {
		t.Fatal(err)
	}
	targetSessionB := domain.Session{ID: targetSessionBID, UserID: target, TokenHash: auth.HashToken(targetTokenB), ExpiresAt: now.Add(time.Hour), CreatedAt: now}
	if err := store.CreateSession(context.Background(), targetSessionB); err != nil {
		t.Fatal(err)
	}

	err = app.DeactivateUser(context.Background(), actorToken, target)
	if err == nil {
		t.Fatal("deactivation request succeeded while session revocation persistence failed")
	}
	if !errors.Is(err, store.deactivationErr) {
		t.Fatalf("deactivation returned an error that does not wrap the persistence failure: %v", err)
	}

	gotTarget, err := store.GetUser(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	if !gotTarget.Active {
		t.Fatal("target user was deactivated while the deactivation request failed")
	}
	if gotTarget.DeactivatedAt != nil {
		t.Fatalf("target deactivated_at is set to %v while the deactivation request failed", *gotTarget.DeactivatedAt)
	}

	gotA, err := store.GetSession(context.Background(), targetTokenA)
	if err != nil {
		t.Fatal(err)
	}
	if gotA.RevokedAt != nil {
		t.Fatalf("target session A revoked at %v while the deactivation request failed", *gotA.RevokedAt)
	}
	gotB, err := store.GetSession(context.Background(), targetTokenB)
	if err != nil {
		t.Fatal(err)
	}
	if gotB.RevokedAt != nil {
		t.Fatalf("target session B revoked at %v while the deactivation request failed", *gotB.RevokedAt)
	}
}

// TestDeactivateUserSuccessRevokesTargetSessionsOnly is the positive counterpart:
// a successful deactivation marks the target user inactive with deactivated_at
// set and revokes both of the target user's sessions, while leaving the actor's
// own session untouched.
func TestDeactivateUserSuccessRevokesTargetSessionsOnly(t *testing.T) {
	const (
		tenant           = "railinspect-tenant-0003"
		actor            = "railinspect-actor-0003"
		target           = "railinspect-target-0003"
		actorToken       = "railinspect-actor-token-0003"
		targetTokenA     = "railinspect-target-token-a-0003"
		targetTokenB     = "railinspect-target-token-b-0003"
		actorSessionID   = "railinspect-session-actor-0003"
		targetSessionAID = "railinspect-session-target-a-0003"
		targetSessionBID = "railinspect-session-target-b-0003"
	)
	now := time.Date(2026, time.August, 23, 9, 0, 0, 0, time.UTC)
	store := memory.New()
	app := NewApplication(store, time.Hour, nil).WithClock(domain.FixedClock{T: now})

	hash, err := auth.HashPassword("actor-secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser(context.Background(), domain.User{ID: actor, TenantID: tenant, Email: "actor@railinspect.local", PasswordHash: hash, Role: domain.RoleTrackController, Active: true, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateSession(context.Background(), domain.Session{ID: actorSessionID, UserID: actor, TokenHash: auth.HashToken(actorToken), ExpiresAt: now.Add(time.Hour), CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	targetHash, err := auth.HashPassword("target-secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser(context.Background(), domain.User{ID: target, TenantID: tenant, Email: "target@railinspect.local", PasswordHash: targetHash, Role: domain.RoleInspectionPlanner, Active: true, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateSession(context.Background(), domain.Session{ID: targetSessionAID, UserID: target, TokenHash: auth.HashToken(targetTokenA), ExpiresAt: now.Add(time.Hour), CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateSession(context.Background(), domain.Session{ID: targetSessionBID, UserID: target, TokenHash: auth.HashToken(targetTokenB), ExpiresAt: now.Add(time.Hour), CreatedAt: now}); err != nil {
		t.Fatal(err)
	}

	if err := app.DeactivateUser(context.Background(), actorToken, target); err != nil {
		t.Fatal(err)
	}

	gotTarget, err := store.GetUser(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	if gotTarget.Active {
		t.Fatal("target user not deactivated")
	}
	if gotTarget.DeactivatedAt == nil || !gotTarget.DeactivatedAt.Equal(now) {
		t.Fatalf("target deactivated_at = %v, want %v", gotTarget.DeactivatedAt, now)
	}
	if gotA, _ := store.GetSession(context.Background(), targetTokenA); gotA.RevokedAt == nil || !gotA.RevokedAt.Equal(now) {
		t.Fatalf("target session A revoked_at = %v, want %v", gotA.RevokedAt, now)
	}
	if gotB, _ := store.GetSession(context.Background(), targetTokenB); gotB.RevokedAt == nil || !gotB.RevokedAt.Equal(now) {
		t.Fatalf("target session B revoked_at = %v, want %v", gotB.RevokedAt, now)
	}
	if gotActor, _ := store.GetSession(context.Background(), actorToken); gotActor.RevokedAt != nil {
		t.Fatalf("actor session revoked at %v, expected untouched", *gotActor.RevokedAt)
	}
}
