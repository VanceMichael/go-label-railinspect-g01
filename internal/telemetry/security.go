package telemetry

import (
	"context"
	"fmt"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"sync"
	"time"
)

type Result struct {
	MissionID string
	Status    domain.ClearanceStatus
	Officer   string
	Reason    string
	CheckedAt time.Time
}
type Service struct {
	mu      sync.RWMutex
	results map[string]Result
	blocked map[string]string
}

func New() *Service { return &Service{results: map[string]Result{}, blocked: map[string]string{}} }
func (s *Service) Check(ctx context.Context, mission, officer string, signals map[string]bool) (Result, error) {
	select {
	case <-ctx.Done():
		return Result{}, ctx.Err()
	default:
	}
	if mission == "" || officer == "" {
		return Result{}, domain.ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for name, bad := range signals {
		if bad {
			r := Result{MissionID: mission, Officer: officer, Status: domain.ClearanceRejected, Reason: fmt.Sprintf("signal %s", name), CheckedAt: time.Now().UTC()}
			s.results[mission] = r
			s.blocked[mission] = r.Reason
			return r, nil
		}
	}
	r := Result{MissionID: mission, Officer: officer, Status: domain.ClearanceApproved, CheckedAt: time.Now().UTC()}
	s.results[mission] = r
	delete(s.blocked, mission)
	return r, nil
}
func (s *Service) Get(mission string) (Result, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.results[mission]
	if !ok {
		return Result{}, domain.ErrNotFound
	}
	return r, nil
}
func (s *Service) Blocked(mission string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.blocked[mission]
	return ok
}
