package domain

import (
	"testing"
	"time"
)

func TestMissionTransitions(t *testing.T) {
	cases := []struct {
		from MissionStatus
		to   MissionStatus
		ok   bool
	}{{MissionPlanned, MissionWindowAssigned, true}, {MissionWindowAssigned, MissionCollecting, true}, {MissionCollecting, MissionAnalyzed, true}, {MissionAnalyzed, MissionDefectsReviewed, true}, {MissionDefectsReviewed, MissionReleased, true}, {MissionPlanned, MissionReleased, false}, {MissionReleased, MissionPlanned, false}}
	for _, tc := range cases {
		if got := tc.from.CanTransition(tc.to); got != tc.ok {
			t.Fatalf("%s to %s got %v", tc.from, tc.to, got)
		}
	}
}
func TestLegTransitions(t *testing.T) {
	if !WindowPlanned.CanTransition(WindowOpen) {
		t.Fatal("planned should open")
	}
	if WindowOpen.CanTransition(WindowUnderReview) {
		t.Fatal("open cannot depart")
	}
	if WindowClosed.CanTransition(WindowOpen) {
		t.Fatal("closed cannot reopen")
	}
}
func TestValidation(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := ValidateMission(Mission{TenantID: "t", Reference: "R", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 10, SegmentCount: 1}); err != nil {
		t.Fatal(err)
	}
	if err := ValidateMission(Mission{TenantID: "t", Reference: "R", StartMarker: "KM-010", EndMarker: "KM-010", RequiredMinutes: 10, SegmentCount: 1}); err == nil {
		t.Fatal("same alignment should fail")
	}
	if err := ValidateWindow(TrackWindow{TenantID: "t", WindowCode: "AB1", StartMarker: "KM-010", EndMarker: "KM-080", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), CapacityMinutes: 1}, now); err != nil {
		t.Fatal(err)
	}
}
func TestSessionBoundaries(t *testing.T) {
	now := time.Unix(100, 0)
	s := Session{ExpiresAt: now}
	if IsSessionActive(s, now) != ErrExpired {
		t.Fatal("expiry must be inclusive")
	}
	s.ExpiresAt = now.Add(time.Second)
	if IsSessionActive(s, now) != nil {
		t.Fatal("session should be active")
	}
}
