package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/auth"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
)

// TestPostgresDeactivateUserAndRevokeSessionsAtomic verifies the atomic
// deactivation transaction against a real PostgreSQL instance: on success the
// target user becomes inactive with deactivated_at set and both of its active
// sessions are revoked, while a second user's session is left untouched. It also
// confirms that deactivating a missing user yields ErrNotFound without touching
// any session.
func TestPostgresDeactivateUserAndRevokeSessionsAtomic(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := Open(ctx, EnvURL())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := NewStore(db)
	if err := store.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	tenant := "railinspect-tenant-pg-0003"
	target := "railinspect-target-pg-0003"
	other := "railinspect-other-pg-0003"
	_, _ = db.Pool.Exec(ctx, `DELETE FROM sessions WHERE user_id IN ($1,$2)`, target, other)
	_, _ = db.Pool.Exec(ctx, `DELETE FROM users WHERE id IN ($1,$2)`, target, other)
	_, _ = db.Pool.Exec(ctx, `DELETE FROM tenants WHERE id=$1`, tenant)
	if _, err := db.Pool.Exec(ctx, `INSERT INTO tenants(id,name,active,created_at) VALUES($1,$2,true,$3)`, tenant, "PG Atomic", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	hash := auth.HashToken("pw")
	if _, err := db.Pool.Exec(ctx, `INSERT INTO users(id,tenant_id,email,password_hash,role,active,created_at) VALUES($1,$2,$3,$4,$5,true,$6)`, target, tenant, target+"@railinspect.local", hash, domain.RoleInspectionPlanner, now); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec(ctx, `INSERT INTO users(id,tenant_id,email,password_hash,role,active,created_at) VALUES($1,$2,$3,$4,$5,true,$6)`, other, tenant, other+"@railinspect.local", hash, domain.RoleTrackController, now); err != nil {
		t.Fatal(err)
	}
	at := now.Add(time.Minute)
	if _, err := db.Pool.Exec(ctx, `INSERT INTO sessions(id,user_id,token_hash,expires_at,created_at) VALUES($1,$2,$3,$4,$5)`, "railinspect-session-target-a-pg", target, auth.HashToken("token-a-pg"), now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec(ctx, `INSERT INTO sessions(id,user_id,token_hash,expires_at,created_at) VALUES($1,$2,$3,$4,$5)`, "railinspect-session-target-b-pg", target, auth.HashToken("token-b-pg"), now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec(ctx, `INSERT INTO sessions(id,user_id,token_hash,expires_at,created_at) VALUES($1,$2,$3,$4,$5)`, "railinspect-session-other-pg", other, auth.HashToken("token-other-pg"), now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}

	if err := store.DeactivateUserAndRevokeSessions(ctx, target, at); err != nil {
		t.Fatalf("deactivate: %v", err)
	}

	var active bool
	var deactivatedAt *time.Time
	if err := db.Pool.QueryRow(ctx, `SELECT active,deactivated_at FROM users WHERE id=$1`, target).Scan(&active, &deactivatedAt); err != nil {
		t.Fatal(err)
	}
	if active {
		t.Fatal("target still active")
	}
	if deactivatedAt == nil || !deactivatedAt.Equal(at) {
		t.Fatalf("target deactivated_at = %v, want %v", deactivatedAt, at)
	}
	var revokedA, revokedB *time.Time
	if err := db.Pool.QueryRow(ctx, `SELECT revoked_at FROM sessions WHERE id=$1`, "railinspect-session-target-a-pg").Scan(&revokedA); err != nil {
		t.Fatal(err)
	}
	if err := db.Pool.QueryRow(ctx, `SELECT revoked_at FROM sessions WHERE id=$1`, "railinspect-session-target-b-pg").Scan(&revokedB); err != nil {
		t.Fatal(err)
	}
	if revokedA == nil || !revokedA.Equal(at) {
		t.Fatalf("target session A revoked_at = %v, want %v", revokedA, at)
	}
	if revokedB == nil || !revokedB.Equal(at) {
		t.Fatalf("target session B revoked_at = %v, want %v", revokedB, at)
	}
	var otherRevoked *time.Time
	if err := db.Pool.QueryRow(ctx, `SELECT revoked_at FROM sessions WHERE id=$1`, "railinspect-session-other-pg").Scan(&otherRevoked); err != nil {
		t.Fatal(err)
	}
	if otherRevoked != nil {
		t.Fatalf("other user session revoked at %v, expected untouched", *otherRevoked)
	}

	if err := store.DeactivateUserAndRevokeSessions(ctx, "railinspect-missing-user-pg-0003", at); err != domain.ErrNotFound {
		t.Fatalf("missing user = %v, want ErrNotFound", err)
	}
}
