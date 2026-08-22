package memory

import (
	"context"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
	"time"
)

func TestMemoryUsersAndSessions(t *testing.T) {
	s := New()
	now := time.Now()
	u := domain.User{ID: "u", TenantID: "t", Email: "u@example.com", Active: true, Role: domain.RoleTrackController, CreatedAt: now}
	if err := s.CreateUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetUserByEmail(context.Background(), u.Email); err != nil {
		t.Fatal(err)
	}
	session := domain.Session{ID: "s", UserID: "u", TokenHash: "hash", ExpiresAt: now.Add(time.Hour), CreatedAt: now}
	if err := s.CreateSession(context.Background(), session); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetSession(context.Background(), "wrong"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if err := s.DeactivateUser(context.Background(), "u", now); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetUser(context.Background(), "u")
	if got.Active {
		t.Fatal("user still active")
	}
}
func TestMemoryMissionIdempotency(t *testing.T) {
	s := New()
	now := time.Now()
	v := domain.Mission{ID: "s", TenantID: "t", Reference: "R", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 1, SegmentCount: 1, Status: domain.MissionPlanned, IdempotencyKey: "k", Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := s.CreateMission(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	if _, err := s.FindByIdempotency(context.Background(), "t", "k"); err != nil {
		t.Fatal(err)
	}
	v.ID = "s2"
	if err := s.CreateMission(context.Background(), v); err != domain.ErrConflict {
		t.Fatal(err)
	}
	page, err := s.ListMissions(context.Background(), "t", domain.PageRequest{Limit: 10})
	if err != nil || page.Total != 1 {
		t.Fatal(err, page)
	}
}
func TestMemoryWindowConcurrencyVersion(t *testing.T) {
	s := New()
	now := time.Now()
	l := domain.TrackWindow{ID: "l", TenantID: "t", WindowCode: "F", StartMarker: "KM-010", EndMarker: "KM-080", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), CapacityMinutes: 10, Status: domain.WindowPlanned, Version: 1, CreatedAt: now}
	if err := s.CreateWindow(context.Background(), l); err != nil {
		t.Fatal(err)
	}
	if err := s.ReserveCapacity(context.Background(), "t", "l", 5, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.ReserveCapacity(context.Background(), "t", "l", 5, 1); err != domain.ErrConflict {
		t.Fatal(err)
	}
	if err := s.ReserveCapacity(context.Background(), "t", "l", 6, 2); err != domain.ErrCapacity {
		t.Fatal(err)
	}
}

func TestMemoryAssignmentIsAtomicAndSectionScoped(t *testing.T) {
	s := New()
	now := time.Now().UTC()
	mission := domain.Mission{ID: "s", TenantID: "t", Reference: "R", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 6, SegmentCount: 1, Status: domain.MissionPlanned, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := s.CreateMission(context.Background(), mission); err != nil {
		t.Fatal(err)
	}
	window := domain.TrackWindow{ID: "l", TenantID: "t", WindowCode: "AB1", StartMarker: "KM-010", EndMarker: "KM-080", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), CapacityMinutes: 10, Status: domain.WindowOpen, Version: 1, CreatedAt: now}
	if err := s.CreateWindow(context.Background(), window); err != nil {
		t.Fatal(err)
	}
	assigned, err := s.AssignMission(context.Background(), "t", "s", "l", 1, 1, now)
	if err != nil || assigned.Status != domain.MissionWindowAssigned {
		t.Fatalf("%v %#v", err, assigned)
	}
	storedWindow, _ := s.GetWindow(context.Background(), "t", "l")
	if storedWindow.ReservedMinutes != 6 {
		t.Fatal(storedWindow.ReservedMinutes)
	}
}

func TestMemoryAssignmentRejectsSectionMismatchWithoutReservation(t *testing.T) {
	s := New()
	now := time.Now().UTC()
	_ = s.CreateMission(context.Background(), domain.Mission{ID: "s", TenantID: "t", Reference: "R", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 6, SegmentCount: 1, Status: domain.MissionPlanned, Version: 1, CreatedAt: now, UpdatedAt: now})
	_ = s.CreateWindow(context.Background(), domain.TrackWindow{ID: "l", TenantID: "t", WindowCode: "AB1", StartMarker: "KM-020", EndMarker: "KM-080", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), CapacityMinutes: 10, Status: domain.WindowOpen, Version: 1, CreatedAt: now})
	if _, err := s.AssignMission(context.Background(), "t", "s", "l", 1, 1, now); err != domain.ErrInvalid {
		t.Fatal(err)
	}
	window, _ := s.GetWindow(context.Background(), "t", "l")
	if window.ReservedMinutes != 0 {
		t.Fatal("reservation leaked", window.ReservedMinutes)
	}
}

// TestMemoryAssignmentIsAtomicOnStaleVersion verifies that when a caller passes
// a stale mission version, the atomic assignment is rejected with ErrConflict
// and no window capacity is reserved — the reservation and mission advance
// are applied together or not at all.
func TestMemoryAssignmentIsAtomicOnStaleVersion(t *testing.T) {
	s := New()
	now := time.Now().UTC()
	mission := domain.Mission{ID: "s", TenantID: "t", Reference: "R", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 6, SegmentCount: 1, Status: domain.MissionPlanned, Version: 1, CreatedAt: now, UpdatedAt: now}
	_ = s.CreateMission(context.Background(), mission)
	_ = s.CreateWindow(context.Background(), domain.TrackWindow{ID: "l", TenantID: "t", WindowCode: "AB1", StartMarker: "KM-010", EndMarker: "KM-080", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), CapacityMinutes: 10, Status: domain.WindowOpen, Version: 1, CreatedAt: now})
	// Advance the stored mission so the caller's version (1) is stale (store=2).
	mission.Version = 2
	mission.UpdatedAt = now.Add(time.Minute)
	if err := s.UpdateMission(context.Background(), mission, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AssignMission(context.Background(), "t", "s", "l", 1, 1, now); err != domain.ErrConflict {
		t.Fatalf("expected conflict, got %v", err)
	}
	window, _ := s.GetWindow(context.Background(), "t", "l")
	if window.ReservedMinutes != 0 || window.Version != 1 {
		t.Fatalf("capacity leaked on stale version: reserved=%d version=%d", window.ReservedMinutes, window.Version)
	}
	stored, _ := s.GetMission(context.Background(), "t", "s")
	if stored.Status != domain.MissionPlanned || stored.WindowID != nil {
		t.Fatalf("mission advanced despite conflict: status=%s window=%v", stored.Status, stored.WindowID)
	}
}

// TestMemoryAssignmentIsAtomicOnStaleWindowVersion mirrors the above for a
// stale window version, confirming the mission is not advanced when the
// window reservation cannot be applied.
func TestMemoryAssignmentIsAtomicOnStaleWindowVersion(t *testing.T) {
	s := New()
	now := time.Now().UTC()
	_ = s.CreateMission(context.Background(), domain.Mission{ID: "s", TenantID: "t", Reference: "R", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 6, SegmentCount: 1, Status: domain.MissionPlanned, Version: 1, CreatedAt: now, UpdatedAt: now})
	_ = s.CreateWindow(context.Background(), domain.TrackWindow{ID: "l", TenantID: "t", WindowCode: "AB1", StartMarker: "KM-010", EndMarker: "KM-080", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), CapacityMinutes: 10, Status: domain.WindowOpen, Version: 1, CreatedAt: now})
	// Caller passes a stale window version (2) while the store is at 1.
	if _, err := s.AssignMission(context.Background(), "t", "s", "l", 1, 2, now); err != domain.ErrConflict {
		t.Fatalf("expected conflict, got %v", err)
	}
	window, _ := s.GetWindow(context.Background(), "t", "l")
	if window.ReservedMinutes != 0 || window.Version != 1 {
		t.Fatalf("capacity leaked on stale window version: reserved=%d version=%d", window.ReservedMinutes, window.Version)
	}
	stored, _ := s.GetMission(context.Background(), "t", "s")
	if stored.Status != domain.MissionPlanned || stored.WindowID != nil {
		t.Fatalf("mission advanced despite conflict: status=%s window=%v", stored.Status, stored.WindowID)
	}
}
