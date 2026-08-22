package alignment

import (
	"context"
	"testing"
	"time"
)

func TestTwoHopPlan(t *testing.T) {
	p := NewPlanner()
	_ = p.AddControlPoint(ControlPoint{Code: "KM-010", OpenAt: 0, CloseAt: 24 * time.Hour})
	_ = p.AddControlPoint(ControlPoint{Code: "KM-045", OpenAt: 0, CloseAt: 24 * time.Hour, HandoverMinutes: 30})
	_ = p.AddControlPoint(ControlPoint{Code: "KM-080", OpenAt: 0, CloseAt: 24 * time.Hour})
	now := time.Now().UTC()
	_ = p.AddSegment(Segment{From: "KM-010", To: "KM-045", StartsAt: now.Add(time.Hour), EndsAt: now.Add(5 * time.Hour), AvailableMinutes: 100})
	_ = p.AddSegment(Segment{From: "KM-045", To: "KM-080", StartsAt: now.Add(6 * time.Hour), EndsAt: now.Add(12 * time.Hour), AvailableMinutes: 100})
	plan, err := p.Plan(context.Background(), "S", "KM-010", "KM-080", 10, now)
	if err != nil || len(plan.Segments) != 2 {
		t.Fatalf("plan: %v %#v", err, plan)
	}
}
