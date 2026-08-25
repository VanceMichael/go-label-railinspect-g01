package service_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/auth"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/repository"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/repository/memory"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/service"
)

type cancellationAwareAuthStore struct {
	repository.Store
}

func (s *cancellationAwareAuthStore) GetSession(ctx context.Context, token string) (domain.Session, error) {
	if err := ctx.Err(); err != nil {
		return domain.Session{}, err
	}
	return s.Store.GetSession(ctx, token)
}

func (s *cancellationAwareAuthStore) GetUser(ctx context.Context, id string) (domain.User, error) {
	if err := ctx.Err(); err != nil {
		return domain.User{}, err
	}
	return s.Store.GetUser(ctx, id)
}

func TestCanceledAuthenticationReturnsNoPrincipal(t *testing.T) {
	ctx := context.Background()
	base := memory.New()
	store := &cancellationAwareAuthStore{Store: base}
	app := service.NewApplication(store, time.Hour, slog.Default())
	token := "cancelled-auth-token"
	user := domain.User{
		ID: "engineer-auth", TenantID: "tenant-a", Email: "engineer@example.com",
		Role: domain.RoleQualityEngineer, Active: true,
	}
	session := domain.Session{
		ID: "session-auth", UserID: user.ID, TokenHash: auth.HashToken(token),
		ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(),
	}
	if err := base.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if err := base.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	gotUser, gotSession, err := app.Authenticate(canceled, token)
	if err == nil || gotUser.ID != "" || gotSession.ID != "" {
		t.Fatalf("canceled authentication returned a principal: %v %#v %#v", err, gotUser, gotSession)
	}

	gotUser, gotSession, err = app.Authenticate(ctx, token)
	if err != nil || gotUser.ID != user.ID || gotSession.ID != session.ID {
		t.Fatalf("active authentication failed: %v %#v %#v", err, gotUser, gotSession)
	}
}
