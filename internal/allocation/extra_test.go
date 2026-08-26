package allocation

import (
	"context"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
	"time"
)

func TestAssignmentBounds(t *testing.T) {
	p := New()
	now := time.Now()
	_ = p.AddUnit(InspectionUnit{ID: "V", AssetCode: "R", MaxMinutes: 1, AvailableFrom: now, AvailableTo: now.Add(time.Hour)})
	if err := p.Assign(context.Background(), Assignment{ID: "A", MissionID: "S", UnitID: "V", RequiredMinutes: 2}, now.Add(time.Minute)); err != domain.ErrCapacity {
		t.Fatal(err)
	}
	if err := p.Assign(context.Background(), Assignment{ID: "A", MissionID: "S", UnitID: "X", RequiredMinutes: 1}, now); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}
