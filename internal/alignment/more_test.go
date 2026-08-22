package alignment

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
	"time"
)

func TestControlPointAndSegmentValidation(t *testing.T) {
	p := NewPlanner()
	h := ControlPoint{Code: "KM-010", OpenAt: 0, CloseAt: 24 * time.Hour}
	if err := p.AddControlPoint(h); err != nil {
		t.Fatal(err)
	}
	if err := p.AddControlPoint(h); err != domain.ErrConflict {
		t.Fatal(err)
	}
	if err := p.AddSegment(Segment{From: "KM-010", To: "KM-010", StartsAt: time.Now(), EndsAt: time.Now().Add(time.Hour), AvailableMinutes: 1}); err != domain.ErrInvalid {
		t.Fatal(err)
	}
}
