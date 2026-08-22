package allocation

import (
	"context"
	"fmt"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"sort"
	"sync"
	"time"
)

type InspectionUnit struct {
	ID            string
	AssetCode     string
	Operator      string
	MaxMinutes    int64
	AvailableFrom time.Time
	AvailableTo   time.Time
}
type Assignment struct {
	ID              string
	MissionID       string
	UnitID          string
	RequiredMinutes int64
	Status          string
	AssignedAt      time.Time
}
type Planner struct {
	mu          sync.RWMutex
	units       map[string]InspectionUnit
	assignments map[string]Assignment
}

func New() *Planner {
	return &Planner{units: map[string]InspectionUnit{}, assignments: map[string]Assignment{}}
}
func (p *Planner) AddUnit(v InspectionUnit) error {
	if v.ID == "" || v.AssetCode == "" || v.MaxMinutes <= 0 || !v.AvailableTo.After(v.AvailableFrom) {
		return domain.ErrInvalid
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.units[v.ID]; ok {
		return domain.ErrConflict
	}
	p.units[v.ID] = v
	return nil
}
func (p *Planner) Assign(ctx context.Context, a Assignment, at time.Time) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if a.ID == "" || a.MissionID == "" || a.UnitID == "" || a.RequiredMinutes <= 0 {
		return domain.ErrInvalid
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	v, ok := p.units[a.UnitID]
	if !ok {
		return domain.ErrNotFound
	}
	if a.RequiredMinutes > v.MaxMinutes || at.Before(v.AvailableFrom) || !at.Before(v.AvailableTo) {
		return domain.ErrCapacity
	}
	for _, old := range p.assignments {
		if old.UnitID == a.UnitID && old.Status != "cancelled" {
			return domain.ErrConflict
		}
	}
	a.Status = "assigned"
	a.AssignedAt = at
	p.assignments[a.ID] = a
	return nil
}
func (p *Planner) Complete(id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	a, ok := p.assignments[id]
	if !ok {
		return domain.ErrNotFound
	}
	if a.Status != "assigned" {
		return domain.ErrState
	}
	a.Status = "completed"
	p.assignments[id] = a
	return nil
}
func (p *Planner) List(unit string) []Assignment {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]Assignment, 0)
	for _, a := range p.assignments {
		if unit == "" || a.UnitID == unit {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AssignedAt.Before(out[j].AssignedAt) })
	return out
}
func (p *Planner) Describe(id string) (Assignment, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	a, ok := p.assignments[id]
	if !ok {
		return Assignment{}, fmt.Errorf("%w: assignment", domain.ErrNotFound)
	}
	return a, nil
}
