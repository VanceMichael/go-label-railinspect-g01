package workzone

import (
	"context"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"sync"
	"time"
)

type Slot struct {
	ID              string
	LineSection     string
	Zone            string
	MaxMinutes      int64
	ReservedMinutes int64
	OpenAt          time.Time
	CloseAt         time.Time
}
type Reservation struct {
	ID              string
	MissionID       string
	SlotID          string
	RequiredMinutes int64
	Start           time.Time
	End             time.Time
}
type Calendar struct {
	mu           sync.Mutex
	slots        map[string]Slot
	reservations map[string]Reservation
}

func New() *Calendar {
	return &Calendar{slots: map[string]Slot{}, reservations: map[string]Reservation{}}
}
func (c *Calendar) Add(s Slot) error {
	if s.ID == "" || s.LineSection == "" || s.MaxMinutes <= 0 || !s.CloseAt.After(s.OpenAt) {
		return domain.ErrInvalid
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.slots[s.ID]; ok {
		return domain.ErrConflict
	}
	c.slots[s.ID] = s
	return nil
}
func (c *Calendar) Reserve(ctx context.Context, b Reservation) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if b.ID == "" || b.MissionID == "" || b.SlotID == "" || b.RequiredMinutes <= 0 || !b.End.After(b.Start) {
		return domain.ErrInvalid
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.slots[b.SlotID]
	if !ok {
		return domain.ErrNotFound
	}
	if b.Start.Before(s.OpenAt) || b.End.After(s.CloseAt) || s.ReservedMinutes+b.RequiredMinutes > s.MaxMinutes {
		return domain.ErrCapacity
	}
	for _, old := range c.reservations {
		if old.SlotID == b.SlotID && b.Start.Before(old.End) && old.Start.Before(b.End) {
			return domain.ErrConflict
		}
	}
	c.reservations[b.ID] = b
	s.ReservedMinutes += b.RequiredMinutes
	c.slots[b.SlotID] = s
	return nil
}
func (c *Calendar) Cancel(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, ok := c.reservations[id]
	if !ok {
		return domain.ErrNotFound
	}
	s := c.slots[b.SlotID]
	s.ReservedMinutes -= b.RequiredMinutes
	delete(c.reservations, id)
	c.slots[b.SlotID] = s
	return nil
}
func (c *Calendar) Utilization(id string) (float64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.slots[id]
	if !ok {
		return 0, domain.ErrNotFound
	}
	return float64(s.ReservedMinutes) / float64(s.MaxMinutes), nil
}
