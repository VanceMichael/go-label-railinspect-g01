package scheduling

import (
	"context"
	"fmt"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"sort"
	"sync"
	"time"
)

type Request struct {
	TenantID        string
	MissionID       string
	WindowID        string
	RequiredMinutes int64
	Priority        int
	RequestedAt     time.Time
}
type Allocation struct {
	ID        string
	Request   Request
	Accepted  bool
	Reason    string
	CreatedAt time.Time
}
type Registry struct {
	mu          sync.RWMutex
	capacity    map[string]int64
	reserved    map[string]int64
	allocations map[string]Allocation
}

func NewRegistry() *Registry {
	return &Registry{capacity: map[string]int64{}, reserved: map[string]int64{}, allocations: map[string]Allocation{}}
}
func (l *Registry) DefineWindow(id string, capacity int64) error {
	if id == "" || capacity <= 0 {
		return domain.ErrInvalid
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.capacity[id]; ok {
		return domain.ErrConflict
	}
	l.capacity[id] = capacity
	l.reserved[id] = 0
	return nil
}
func (l *Registry) Reserve(ctx context.Context, r Request) (Allocation, error) {
	select {
	case <-ctx.Done():
		return Allocation{}, ctx.Err()
	default:
	}
	if r.WindowID == "" || r.RequiredMinutes <= 0 {
		return Allocation{}, domain.ErrInvalid
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.capacity[r.WindowID]; !ok {
		return Allocation{}, domain.ErrNotFound
	}
	if l.reserved[r.WindowID]+r.RequiredMinutes > l.capacity[r.WindowID] {
		return Allocation{Request: r, Reason: "capacity", CreatedAt: time.Now().UTC()}, domain.ErrCapacity
	}
	id := fmt.Sprintf("%s-%d", r.MissionID, time.Now().UnixNano())
	a := Allocation{ID: id, Request: r, Accepted: true, CreatedAt: time.Now().UTC()}
	l.reserved[r.WindowID] += r.RequiredMinutes
	l.allocations[id] = a
	return a, nil
}
func (l *Registry) Release(id string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.allocations[id]
	if !ok {
		return domain.ErrNotFound
	}
	if !a.Accepted {
		return nil
	}
	l.reserved[a.Request.WindowID] -= a.Request.RequiredMinutes
	a.Accepted = false
	a.Reason = "released"
	l.allocations[id] = a
	return nil
}
func (l *Registry) Available(id string) (int64, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	cap, ok := l.capacity[id]
	if !ok {
		return 0, domain.ErrNotFound
	}
	return cap - l.reserved[id], nil
}
func (l *Registry) List(tenant string) []Allocation {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Allocation, 0)
	for _, a := range l.allocations {
		if a.Request.TenantID == tenant {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}
