package permissions

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
)

func TestRequire(t *testing.T) {
	if err := Require(domain.RoleTrackController, AssignMission); err != nil {
		t.Fatal(err)
	}
	if err := Require(domain.RoleQualityEngineer, AssignMission); err != domain.ErrForbidden {
		t.Fatal(err)
	}
}
