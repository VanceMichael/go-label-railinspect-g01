package permissions

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
)

func TestRoleMatrix(t *testing.T) {
	if !Allows(domain.RoleInspectionPlanner, CreateMission) {
		t.Fatal("inspection_planner create")
	}
	if Allows(domain.RoleInspectionPlanner, AssignMission) {
		t.Fatal("inspection_planner assign")
	}
	if !Allows(domain.RoleTrackController, ViewSummary) {
		t.Fatal("track_controller summary")
	}
	if !Allows(domain.RoleQualityEngineer, ReviewTelemetry) {
		t.Fatal("quality telemetry")
	}
}
