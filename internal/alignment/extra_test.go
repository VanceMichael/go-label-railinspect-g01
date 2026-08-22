package alignment

import (
	"context"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
	"time"
)

func TestPlannerRejectsInvalid(t *testing.T) {
	p := NewPlanner()
	if err := p.AddControlPoint(ControlPoint{Code: "KM-010", OpenAt: time.Hour, CloseAt: time.Hour}); err != domain.ErrInvalid {
		t.Fatal(err)
	}
	if err := p.AddSegment(Segment{From: "KM-010", To: "KM-080", StartsAt: time.Now(), EndsAt: time.Now().Add(time.Hour), AvailableMinutes: 1}); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := p.Plan(ctx, "S", "A", "B", 1, time.Now())
	if err != domain.ErrNotFound && err != domain.ErrInvalid {
		t.Fatal(err)
	}
}
