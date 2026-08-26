package filter

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
	"time"
)

func TestApplyFilters(t *testing.T) {
	now := time.Now()
	items := []Mission{{ID: "1", TenantID: "A", Reference: "ABC", Status: domain.MissionWindowAssigned, StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 20, CreatedAt: now}, {ID: "2", TenantID: "B", Reference: "ABC", Status: domain.MissionWindowAssigned, StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 20, CreatedAt: now}}
	out := Apply(items, Input{TenantID: "A", StartMarker: "KM-010", MaxMinutes: 30})
	if len(out) != 1 || out[0].ID != "1" {
		t.Fatalf("%#v", out)
	}
	out = Apply(items, Input{Statuses: []domain.MissionStatus{domain.MissionPlanned}})
	if len(out) != 0 {
		t.Fatal(out)
	}
}
