package thresholds

import (
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
)

func TestEvaluateSelectsEffectiveRailThreshold(t *testing.T) {
	table := NewTable()
	now := time.Now().UTC()
	rule := Rule{StartMarker: "KM-010", EndMarker: "KM-080", Metric: "gauge", WarningMicrons: 100, CriticalMicrons: 180, EffectiveFrom: now.Add(-time.Hour), EffectiveTo: now.Add(time.Hour)}
	if err := table.Add(rule); err != nil {
		t.Fatal(err)
	}
	assessment, err := table.Evaluate("KM-010", "KM-080", "gauge", 210, now)
	if err != nil || assessment.Severity != "critical" || assessment.ExcessMicrons != 30 {
		t.Fatalf("%v %#v", err, assessment)
	}
	if _, err := table.Evaluate("KM-010", "KM-080", "acceleration", 10, now); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}
