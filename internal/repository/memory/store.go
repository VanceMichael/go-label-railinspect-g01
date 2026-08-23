package memory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"sort"
	"sync"
	"time"
)

type Store struct {
	mu         sync.RWMutex
	users      map[string]domain.User
	byEmail    map[string]string
	sessions   map[string]domain.Session
	missions   map[string]domain.Mission
	idem       map[string]string
	windows    map[string]domain.TrackWindow
	reviews    map[string]domain.DefectReview
	clearances map[string]domain.RectificationClearance
	audit      []domain.AuditEvent
	outbox     map[string]domain.OutboxEvent
}

func New() *Store {
	return &Store{users: map[string]domain.User{}, byEmail: map[string]string{}, sessions: map[string]domain.Session{}, missions: map[string]domain.Mission{}, idem: map[string]string{}, windows: map[string]domain.TrackWindow{}, reviews: map[string]domain.DefectReview{}, clearances: map[string]domain.RectificationClearance{}, outbox: map[string]domain.OutboxEvent{}}
}
func (s *Store) Ping(context.Context) error { return nil }
func (s *Store) GetUserByEmail(_ context.Context, email string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.byEmail[email]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return cloneUser(s.users[id]), nil
}
func (s *Store) GetUser(_ context.Context, id string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return cloneUser(u), nil
}
func (s *Store) CreateUser(_ context.Context, u domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.byEmail[u.Email]; exists {
		return domain.ErrConflict
	}
	s.users[u.ID] = cloneUser(u)
	s.byEmail[u.Email] = u.ID
	return nil
}
func (s *Store) DeactivateUser(_ context.Context, id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	if !ok {
		return domain.ErrNotFound
	}
	u.Active = false
	u.DeactivatedAt = &at
	s.users[id] = u
	return nil
}
func (s *Store) CreateSession(_ context.Context, v domain.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[v.TokenHash] = v
	return nil
}
func (s *Store) GetSession(_ context.Context, token string) (domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.sessions[tokenHash(token)]
	if !ok {
		return domain.Session{}, domain.ErrNotFound
	}
	return v, nil
}
func (s *Store) RevokeSession(_ context.Context, token string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := tokenHash(token)
	v, ok := s.sessions[key]
	if !ok {
		return domain.ErrNotFound
	}
	v.RevokedAt = &at
	s.sessions[key] = v
	return nil
}
func (s *Store) RevokeUserSessions(_ context.Context, user string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, v := range s.sessions {
		if v.UserID == user {
			v.RevokedAt = &at
			s.sessions[key] = v
		}
	}
	return nil
}

// DeactivateUserAndRevokeSessions performs the user deactivation and the session
// revocation under a single store lock, so the two writes are observable atomically.
// When either step cannot be applied the user record and its sessions are left
// untouched: a user that does not exist yields ErrNotFound without revoking any
// session, and a revocation pass over the in-memory map cannot fail.
func (s *Store) DeactivateUserAndRevokeSessions(_ context.Context, id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	if !ok {
		return domain.ErrNotFound
	}
	u.Active = false
	u.DeactivatedAt = &at
	s.users[id] = u
	for key, v := range s.sessions {
		if v.UserID == id {
			v.RevokedAt = &at
			s.sessions[key] = v
		}
	}
	return nil
}
func (s *Store) CreateMission(_ context.Context, v domain.Mission) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := v.TenantID + "|" + v.IdempotencyKey
	if v.IdempotencyKey != "" {
		if old, ok := s.idem[key]; ok {
			if old == v.ID {
				return nil
			}
			return domain.ErrConflict
		}
	}
	if _, ok := s.missions[v.ID]; ok {
		return domain.ErrConflict
	}
	s.missions[v.ID] = v
	if v.IdempotencyKey != "" {
		s.idem[key] = v.ID
	}
	return nil
}
func (s *Store) GetMission(_ context.Context, tenant, id string) (domain.Mission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.missions[id]
	if !ok || v.TenantID != tenant {
		return domain.Mission{}, domain.ErrNotFound
	}
	return v, nil
}
func (s *Store) UpdateMission(_ context.Context, v domain.Mission, version int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.missions[v.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if old.Version != version {
		return domain.ErrConflict
	}
	v.Version = version + 1
	s.missions[v.ID] = v
	return nil
}
func (s *Store) ListMissions(_ context.Context, tenant string, req domain.PageRequest) (domain.Page[domain.Mission], error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	req = req.Normalized()
	all := make([]domain.Mission, 0)
	for _, v := range s.missions {
		if v.TenantID == tenant {
			all = append(all, v)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.Before(all[j].CreatedAt) })
	total := len(all)
	if len(all) > req.Limit {
		all = all[:req.Limit]
	}
	return domain.Page[domain.Mission]{Items: all, Total: total}, nil
}
func (s *Store) FindByIdempotency(_ context.Context, tenant, key string) (domain.Mission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.idem[tenant+"|"+key]
	if !ok {
		return domain.Mission{}, domain.ErrNotFound
	}
	return s.missions[id], nil
}
func (s *Store) CreateWindow(_ context.Context, v domain.TrackWindow) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.windows[v.ID]; ok {
		return domain.ErrConflict
	}
	s.windows[v.ID] = v
	return nil
}
func (s *Store) GetWindow(_ context.Context, tenant, id string) (domain.TrackWindow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.windows[id]
	if !ok || v.TenantID != tenant {
		return domain.TrackWindow{}, domain.ErrNotFound
	}
	return v, nil
}
func (s *Store) ReserveCapacity(_ context.Context, tenant, id string, weight, version int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.windows[id]
	if !ok || v.TenantID != tenant {
		return domain.ErrNotFound
	}
	if v.Version != version {
		return domain.ErrConflict
	}
	if err := domain.ValidateCapacity(v, weight); err != nil {
		return err
	}
	v.ReservedMinutes += weight
	v.Version++
	s.windows[id] = v
	return nil
}
func (s *Store) UpdateWindowStatus(_ context.Context, tenant, id string, status domain.WindowStatus, version int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.windows[id]
	if !ok || v.TenantID != tenant {
		return domain.ErrNotFound
	}
	if v.Version != version {
		return domain.ErrConflict
	}
	if !v.Status.CanTransition(status) {
		return domain.ErrState
	}
	v.Status = status
	v.Version++
	s.windows[id] = v
	return nil
}
func (s *Store) AssignMission(_ context.Context, tenant, missionID, windowID string, missionVersion, windowVersion int64, at time.Time) (domain.Mission, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	mission, ok := s.missions[missionID]
	if !ok || mission.TenantID != tenant {
		return domain.Mission{}, domain.ErrNotFound
	}
	window, ok := s.windows[windowID]
	if !ok || window.TenantID != tenant {
		return domain.Mission{}, domain.ErrNotFound
	}
	if mission.Version != missionVersion || window.Version != windowVersion {
		return domain.Mission{}, domain.ErrConflict
	}
	if !mission.CanTransition(domain.MissionWindowAssigned) || window.Status != domain.WindowOpen {
		return domain.Mission{}, domain.ErrState
	}
	if mission.StartMarker != window.StartMarker || mission.EndMarker != window.EndMarker {
		return domain.Mission{}, domain.ErrInvalid
	}
	if err := domain.ValidateCapacity(window, mission.RequiredMinutes); err != nil {
		return domain.Mission{}, err
	}
	window.ReservedMinutes += mission.RequiredMinutes
	window.Version++
	mission.Status = domain.MissionWindowAssigned
	mission.WindowID = &windowID
	mission.UpdatedAt = at
	mission.Version++
	s.windows[windowID] = window
	s.missions[missionID] = mission
	return mission, nil
}
func (s *Store) GetDefectReview(_ context.Context, id string) (domain.DefectReview, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.reviews[id]
	if !ok {
		return domain.DefectReview{}, domain.ErrNotFound
	}
	return v, nil
}
func (s *Store) PutDefectReview(_ context.Context, v domain.DefectReview) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reviews[v.MissionID] = v
	return nil
}
func (s *Store) GetClearance(_ context.Context, id string) (domain.RectificationClearance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.clearances[id]
	if !ok {
		return domain.RectificationClearance{}, domain.ErrNotFound
	}
	return v, nil
}
func (s *Store) PutClearance(_ context.Context, v domain.RectificationClearance) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clearances[v.MissionID] = v
	return nil
}
func (s *Store) AppendAudit(_ context.Context, v domain.AuditEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit = append(s.audit, v)
	return nil
}
func (s *Store) ListAudit(_ context.Context, tenant string, req domain.PageRequest) (domain.Page[domain.AuditEvent], error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.AuditEvent, 0)
	for _, v := range s.audit {
		if v.TenantID == tenant {
			out = append(out, v)
		}
	}
	return domain.Page[domain.AuditEvent]{Items: out, Total: len(out)}, nil
}
func (s *Store) Enqueue(_ context.Context, v domain.OutboxEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outbox[v.ID] = v
	return nil
}
func (s *Store) Claim(_ context.Context, now time.Time, n int) ([]domain.OutboxEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.OutboxEvent, 0)
	for id, v := range s.outbox {
		if v.PublishedAt == nil && v.ClaimedAt == nil && !v.AvailableAt.After(now) && len(out) < n {
			v.ClaimedAt = &now
			v.Attempts++
			s.outbox[id] = v
			out = append(out, v)
		}
	}
	return out, nil
}
func (s *Store) MarkPublished(_ context.Context, id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.outbox[id]
	if !ok {
		return domain.ErrNotFound
	}
	v.PublishedAt = &at
	s.outbox[id] = v
	return nil
}
func (s *Store) MarkFailed(_ context.Context, id string, at time.Time, err string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.outbox[id]
	if !ok {
		return domain.ErrNotFound
	}
	v.LastError = err
	v.ClaimedAt = nil
	v.AvailableAt = at.Add(time.Minute * time.Duration(v.Attempts))
	s.outbox[id] = v
	return nil
}
func (s *Store) Summary(_ context.Context, tenant string) (int, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pending, failed := 0, 0
	for _, v := range s.outbox {
		if v.TenantID == tenant && v.PublishedAt == nil {
			pending++
			if v.Attempts >= 5 {
				failed++
			}
		}
	}
	return pending, failed, nil
}
func tokenHash(v string) string { sum := sha256.Sum256([]byte(v)); return hex.EncodeToString(sum[:]) }
func cloneUser(v domain.User) domain.User {
	v.PasswordHash = append([]byte(nil), v.PasswordHash...)
	return v
}
