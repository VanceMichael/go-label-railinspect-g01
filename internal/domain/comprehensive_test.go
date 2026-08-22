package domain

import (
	"testing"
	"time"
)

func TestComprehensiveDomainCases(t *testing.T) {
	cases := []struct {
		name string
		from MissionStatus
		to   MissionStatus
		ok   bool
	}{
		{"draft book", MissionPlanned, MissionWindowAssigned, true},
		{"draft cancel", MissionPlanned, MissionCancelled, true},
		{"book screen", MissionWindowAssigned, MissionCollecting, true},
		{"book cancel", MissionWindowAssigned, MissionCancelled, true},
		{"screen clear", MissionCollecting, MissionAnalyzed, true},
		{"screen hold", MissionCollecting, MissionCancelled, true},
		{"clear load", MissionAnalyzed, MissionDefectsReviewed, true},
		{"load depart", MissionDefectsReviewed, MissionReleased, true},
		{"depart draft", MissionReleased, MissionPlanned, false},
		{"cancel book", MissionCancelled, MissionWindowAssigned, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.from.CanTransition(tc.to); got != tc.ok {
				t.Fatalf("got %v", got)
			}
		})
	}
}
func TestRulesRejectBadCapacity(t *testing.T) {
	window := TrackWindow{CapacityMinutes: 10, ReservedMinutes: 9}
	if err := ValidateCapacity(window, 1); err != nil {
		t.Fatal(err)
	}
	if err := ValidateCapacity(window, 2); err != ErrCapacity {
		t.Fatal(err)
	}
	window.ReservedMinutes = -1
	if err := ValidateCapacity(window, 1); err != ErrCapacity {
		t.Fatal(err)
	}
}
func TestRulesStatusFamilies(t *testing.T) {
	if !ReviewPending.CanTransition(ReviewInProgress) {
		t.Fatal("quality pending")
	}
	if ReviewAccepted.CanTransition(ReviewInProgress) {
		t.Fatal("quality released")
	}
	if !ClearancePending.CanTransition(ClearanceApproved) {
		t.Fatal("release_clearance pending")
	}
	if ClearanceApproved.CanTransition(ClearanceRejected) {
		t.Fatal("release_clearance passed")
	}
}
func TestClockAndPagination(t *testing.T) {
	now := time.Now()
	clock := FixedClock{T: now}
	if !clock.Now().Equal(now) {
		t.Fatal("clock changed")
	}
	req := PageRequest{Limit: 1000}.Normalized()
	if req.Limit != 200 {
		t.Fatal(req.Limit)
	}
	req = PageRequest{Limit: 0}.Normalized()
	if req.Limit != 50 {
		t.Fatal(req.Limit)
	}
}
func TestValidationMessages(t *testing.T) {
	bad := []Mission{{}, {TenantID: "t"}, {TenantID: "t", Reference: "r", StartMarker: "A", EndMarker: "B", RequiredMinutes: -1, SegmentCount: 1}, {TenantID: "t", Reference: "r", StartMarker: "A", EndMarker: "B", RequiredMinutes: 1, SegmentCount: 0}}
	for i, v := range bad {
		if err := ValidateMission(v); err == nil {
			t.Fatalf("case %d accepted", i)
		}
	}
}
