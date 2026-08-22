package operationsview

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
	"time"
)

func TestBuildSummary(t *testing.T) {
	now := time.Now()
	s := Build([]MissionRow{{Reference: "A", Status: domain.MissionWindowAssigned, RequiredMinutes: 10, CreatedAt: now}, {Reference: "B", Status: domain.MissionPlanned, RequiredMinutes: 5, CreatedAt: now.Add(time.Minute)}}, 1)
	if s.Total != 2 || s.RequiredMinutes != 15 || len(s.Latest) != 1 {
		t.Fatalf("%#v", s)
	}
	if s.ByStatus[domain.MissionPlanned] != 1 {
		t.Fatal(s.ByStatus)
	}
}
