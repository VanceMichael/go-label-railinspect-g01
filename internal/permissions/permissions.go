package permissions

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
)

type Action string

const (
	CreateMission   Action = "mission:create"
	AssignMission   Action = "mission:assign"
	ReviewQuality   Action = "defect:review"
	ReviewTelemetry Action = "telemetry:review"
	ViewSummary     Action = "summary:view"
)

func Allows(role domain.Role, action Action) bool {
	switch role {
	case domain.RoleInspectionPlanner:
		return action == CreateMission
	case domain.RoleTrackController:
		return action == CreateMission || action == AssignMission || action == ReviewQuality || action == ViewSummary
	case domain.RoleQualityEngineer:
		return action == ReviewTelemetry
	default:
		return false
	}
}
func Require(role domain.Role, action Action) error {
	if !Allows(role, action) {
		return domain.ErrForbidden
	}
	return nil
}
