package timing

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
	"time"
)

func TestEstimate(t *testing.T) {
	now := time.Now()
	e, err := Calculate("S", []Stop{{Code: "A", ObservedAt: now.Add(time.Hour), ProcessedAt: now.Add(2 * time.Hour)}}, now)
	if err != nil || e.Arrival.IsZero() {
		t.Fatal(err)
	}
	e, err = AddDelay(e, 121)
	if err != nil || e.Confidence != "low" {
		t.Fatalf("%v %#v", err, e)
	}
	if _, err := Calculate("", nil, now); err != domain.ErrInvalid {
		t.Fatal(err)
	}
}
