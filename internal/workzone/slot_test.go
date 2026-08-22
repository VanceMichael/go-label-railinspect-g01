package workzone

import (
	"context"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
	"time"
)

func TestSlotConflicts(t *testing.T) {
	c := New()
	now := time.Now()
	_ = c.Add(Slot{ID: "S", LineSection: "T", MaxMinutes: 100, OpenAt: now, CloseAt: now.Add(time.Hour)})
	b := Reservation{ID: "B", MissionID: "X", SlotID: "S", RequiredMinutes: 60, Start: now.Add(time.Minute), End: now.Add(20 * time.Minute)}
	if err := c.Reserve(context.Background(), b); err != nil {
		t.Fatal(err)
	}
	b.ID = "C"
	b.RequiredMinutes = 10
	if err := c.Reserve(context.Background(), b); err != domain.ErrConflict {
		t.Fatal(err)
	}
}
