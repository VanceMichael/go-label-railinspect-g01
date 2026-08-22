package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/auth"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/repository"
	"log/slog"
	"strings"
	"time"
)

type Application struct {
	store repository.Store
	ttl   time.Duration
	log   *slog.Logger
	clock domain.Clock
}

func NewApplication(store repository.Store, ttl time.Duration, logger *slog.Logger) *Application {
	return &Application{store: store, ttl: ttl, log: logger, clock: domain.RealClock{}}
}
func (a *Application) WithClock(clock domain.Clock) *Application { a.clock = clock; return a }
func (a *Application) Ping(ctx context.Context) error            { return a.store.Ping(ctx) }

type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	User      domain.User
}

func (a *Application) Login(ctx context.Context, email, password string) (LoginResult, error) {
	u, err := a.store.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return LoginResult{}, fmt.Errorf("lookup user: %w", err)
	}
	if !u.Active {
		return LoginResult{}, domain.ErrForbidden
	}
	if err := auth.Compare(u.PasswordHash, password); err != nil {
		return LoginResult{}, domain.ErrForbidden
	}
	raw, err := randomToken()
	if err != nil {
		return LoginResult{}, fmt.Errorf("token: %w", err)
	}
	now := a.clock.Now()
	session := domain.Session{ID: randomID(), UserID: u.ID, TokenHash: auth.HashToken(raw), ExpiresAt: now.Add(a.ttl), CreatedAt: now}
	if err := a.store.CreateSession(ctx, session); err != nil {
		return LoginResult{}, fmt.Errorf("create session: %w", err)
	}
	return LoginResult{Token: raw, ExpiresAt: session.ExpiresAt, User: u}, nil
}
func (a *Application) Logout(ctx context.Context, token string) error {
	if token == "" {
		return domain.ErrInvalid
	}
	if err := a.store.RevokeSession(ctx, token, a.clock.Now()); err != nil && !errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}
func (a *Application) Authenticate(ctx context.Context, token string) (domain.User, domain.Session, error) {
	if token == "" {
		return domain.User{}, domain.Session{}, domain.ErrForbidden
	}
	s, err := a.store.GetSession(ctx, token)
	if err != nil {
		return domain.User{}, domain.Session{}, domain.ErrForbidden
	}
	if err := domain.IsSessionActive(s, a.clock.Now()); err != nil {
		return domain.User{}, domain.Session{}, domain.ErrForbidden
	}
	u, err := a.store.GetUser(ctx, s.UserID)
	if err != nil || !u.Active {
		return domain.User{}, domain.Session{}, domain.ErrForbidden
	}
	return u, s, nil
}
func (a *Application) DeactivateUser(ctx context.Context, actor, target string) error {
	u, _, err := a.Authenticate(ctx, actor)
	if err != nil {
		return err
	}
	if u.Role != domain.RoleTrackController {
		return domain.ErrForbidden
	}
	if err := a.store.DeactivateUser(ctx, target, a.clock.Now()); err != nil {
		return fmt.Errorf("deactivate: %w", err)
	}
	return nil
}

func (a *Application) CreateMission(ctx context.Context, u domain.User, s domain.Mission, idem string) (domain.Mission, error) {
	if u.Role != domain.RoleInspectionPlanner && u.Role != domain.RoleTrackController {
		return domain.Mission{}, domain.ErrForbidden
	}
	s.ID = nonEmpty(s.ID, randomID())
	s.TenantID = u.TenantID
	s.Reference = strings.TrimSpace(s.Reference)
	s.Status = domain.MissionPlanned
	s.IdempotencyKey = idem
	s.CreatedAt = a.clock.Now()
	s.UpdatedAt = s.CreatedAt
	s.Version = 1
	if err := domain.ValidateMission(s); err != nil {
		return domain.Mission{}, err
	}
	if idem != "" {
		old, err := a.store.FindByIdempotency(ctx, u.TenantID, idem)
		if err == nil {
			return old, nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return domain.Mission{}, err
		}
	}
	if err := a.store.CreateMission(ctx, s); err != nil {
		return domain.Mission{}, fmt.Errorf("create mission: %w", err)
	}
	return s, nil
}
func (a *Application) GetMission(ctx context.Context, u domain.User, id string) (domain.Mission, error) {
	return a.store.GetMission(ctx, u.TenantID, id)
}
func (a *Application) ListMissions(ctx context.Context, u domain.User, req domain.PageRequest) (domain.Page[domain.Mission], error) {
	if u.Role != domain.RoleInspectionPlanner && u.Role != domain.RoleTrackController && u.Role != domain.RoleQualityEngineer {
		return domain.Page[domain.Mission]{}, domain.ErrForbidden
	}
	return a.store.ListMissions(ctx, u.TenantID, req)
}
func (a *Application) AssignMission(ctx context.Context, u domain.User, id, windowID string) (domain.Mission, error) {
	if u.Role != domain.RoleTrackController {
		return domain.Mission{}, domain.ErrForbidden
	}
	s, err := a.store.GetMission(ctx, u.TenantID, id)
	if err != nil {
		return domain.Mission{}, err
	}
	window, err := a.store.GetWindow(ctx, u.TenantID, windowID)
	if err != nil {
		return domain.Mission{}, err
	}
	if !s.CanTransition(domain.MissionWindowAssigned) || window.Status != domain.WindowOpen {
		return domain.Mission{}, domain.ErrState
	}
	if s.StartMarker != window.StartMarker || s.EndMarker != window.EndMarker {
		return domain.Mission{}, domain.ErrInvalid
	}
	assigned, err := a.store.AssignMission(ctx, u.TenantID, id, windowID, s.Version, window.Version, a.clock.Now())
	if err != nil {
		return domain.Mission{}, fmt.Errorf("assign inspection mission: %w", err)
	}
	if assigned.WindowID == nil || *assigned.WindowID != windowID {
		return domain.Mission{}, domain.ErrState
	}
	if err := a.store.UpdateWindowStatus(ctx, u.TenantID, windowID, domain.WindowInUse, window.Version); err != nil {
		return domain.Mission{}, fmt.Errorf("activate inspection window: %w", err)
	}
	return assigned, nil
}
func (a *Application) TransitionMission(ctx context.Context, u domain.User, id string, next domain.MissionStatus) (domain.Mission, error) {
	if u.Role != domain.RoleTrackController && u.Role != domain.RoleQualityEngineer {
		return domain.Mission{}, domain.ErrForbidden
	}
	s, err := a.store.GetMission(ctx, u.TenantID, id)
	if err != nil {
		return domain.Mission{}, err
	}
	if !s.CanTransition(next) {
		return domain.Mission{}, domain.ErrState
	}
	if next != domain.MissionCancelled && s.WindowID == nil {
		return domain.Mission{}, domain.ErrState
	}
	if next == domain.MissionDefectsReviewed {
		review, err := a.store.GetDefectReview(ctx, id)
		if err != nil || !domain.ReviewAllowsRelease(review) {
			return domain.Mission{}, domain.ErrState
		}
	}
	if next == domain.MissionReleased {
		review, reviewErr := a.store.GetDefectReview(ctx, id)
		clearance, clearanceErr := a.store.GetClearance(ctx, id)
		if reviewErr != nil || clearanceErr != nil || !domain.ReviewAllowsRelease(review) || !domain.ClearanceAllowsRelease(clearance) {
			return domain.Mission{}, domain.ErrState
		}
	}
	s.Status = next
	s.UpdatedAt = a.clock.Now()
	if err := a.store.UpdateMission(ctx, s, s.Version); err != nil {
		return domain.Mission{}, err
	}
	return s, nil
}

func (a *Application) CreateWindow(ctx context.Context, u domain.User, l domain.TrackWindow) (domain.TrackWindow, error) {
	if u.Role != domain.RoleQualityEngineer && u.Role != domain.RoleTrackController {
		return domain.TrackWindow{}, domain.ErrForbidden
	}
	l.ID = nonEmpty(l.ID, randomID())
	l.TenantID = u.TenantID
	l.Status = domain.WindowPlanned
	l.Version = 1
	l.CreatedAt = a.clock.Now()
	if err := domain.ValidateWindow(l, a.clock.Now()); err != nil {
		return domain.TrackWindow{}, err
	}
	if err := a.store.CreateWindow(ctx, l); err != nil {
		return domain.TrackWindow{}, err
	}
	return l, nil
}
func (a *Application) OpenWindow(ctx context.Context, u domain.User, id string) (domain.TrackWindow, error) {
	if u.Role != domain.RoleTrackController {
		return domain.TrackWindow{}, domain.ErrForbidden
	}
	l, err := a.store.GetWindow(ctx, u.TenantID, id)
	if err != nil {
		return domain.TrackWindow{}, err
	}
	if err := a.store.UpdateWindowStatus(ctx, u.TenantID, id, domain.WindowOpen, l.Version); err != nil {
		return domain.TrackWindow{}, err
	}
	l.Status = domain.WindowOpen
	l.Version++
	return l, nil
}

func (a *Application) PutDefectReview(ctx context.Context, u domain.User, c domain.DefectReview) (domain.DefectReview, error) {
	if u.Role != domain.RoleTrackController {
		return domain.DefectReview{}, domain.ErrForbidden
	}
	if _, err := a.store.GetMission(ctx, u.TenantID, c.MissionID); err != nil {
		return domain.DefectReview{}, err
	}
	c.EvidenceRef = strings.TrimSpace(c.EvidenceRef)
	if c.EvidenceRef == "" || c.Status == "" {
		return domain.DefectReview{}, domain.ErrInvalid
	}
	old, err := a.store.GetDefectReview(ctx, c.MissionID)
	if err == nil && !old.Status.CanTransition(c.Status) {
		return domain.DefectReview{}, domain.ErrState
	}
	c.ID = nonEmpty(c.ID, randomID())
	c.UpdatedAt = a.clock.Now()
	if c.Status == domain.ReviewAccepted || c.Status == domain.ReviewRejected {
		c.ReviewedBy = &u.ID
	}
	if err := a.store.PutDefectReview(ctx, c); err != nil {
		return domain.DefectReview{}, err
	}
	return c, nil
}
func (a *Application) PutClearance(ctx context.Context, u domain.User, s domain.RectificationClearance) (domain.RectificationClearance, error) {
	if u.Role != domain.RoleQualityEngineer && u.Role != domain.RoleTrackController {
		return domain.RectificationClearance{}, domain.ErrForbidden
	}
	if _, err := a.store.GetMission(ctx, u.TenantID, s.MissionID); err != nil {
		return domain.RectificationClearance{}, err
	}
	review, err := a.store.GetDefectReview(ctx, s.MissionID)
	if err != nil || !domain.ReviewAllowsRelease(review) {
		return domain.RectificationClearance{}, domain.ErrState
	}
	s.Notes = strings.TrimSpace(s.Notes)
	if s.Status == "" || s.Notes == "" {
		return domain.RectificationClearance{}, domain.ErrInvalid
	}
	s.ID = nonEmpty(s.ID, randomID())
	if s.Status == domain.ClearanceApproved {
		now := a.clock.Now()
		s.CheckedAt = &now
		s.EngineerID = &u.ID
	}
	if err := a.store.PutClearance(ctx, s); err != nil {
		return domain.RectificationClearance{}, err
	}
	return s, nil
}
func (a *Application) Summary(ctx context.Context, u domain.User) (domain.OperationsSummary, error) {
	if u.Role != domain.RoleTrackController {
		return domain.OperationsSummary{}, domain.ErrForbidden
	}
	items, err := a.store.ListMissions(ctx, u.TenantID, domain.PageRequest{Limit: 200})
	if err != nil {
		return domain.OperationsSummary{}, err
	}
	summary := domain.OperationsSummary{TenantID: u.TenantID}
	for _, s := range items.Items {
		switch s.Status {
		case domain.MissionPlanned:
			summary.Planned++
		case domain.MissionWindowAssigned:
			summary.WindowAssigned++
		case domain.MissionCollecting:
			summary.Collecting++
		case domain.MissionAnalyzed, domain.MissionDefectsReviewed:
			summary.AwaitingReview++
		case domain.MissionReleased:
			summary.Released++
		}
	}
	pending, failed, err := a.store.Summary(ctx, u.TenantID)
	if err != nil {
		return domain.OperationsSummary{}, err
	}
	summary.PendingOutbox = pending
	summary.FailedOutbox = failed
	return summary, nil
}

func randomID() string { b := make([]byte, 16); _, _ = rand.Read(b); return hex.EncodeToString(b) }
func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func nonEmpty(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
