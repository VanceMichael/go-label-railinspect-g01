package service

import (
	"context"
	"errors"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/repository/memory"
	"log/slog"
	"testing"
	"time"
)

func newTestApp(store *memory.Store, clock domain.Clock) *Application {
	return NewApplication(store, time.Hour, slog.Default()).WithClock(clock)
}

// TestAssignMissionDoesNotDoubleReserveOnRepeat ensures a second assignment
// attempt against an already-assigned mission is rejected and does not reserve
// additional window minutes.
func TestAssignMissionDoesNotDoubleReserveOnRepeat(t *testing.T) {
	store := memory.New()
	now := time.Now().UTC()
	controller := domain.User{ID: "tc", TenantID: "t", Email: "c@x", Active: true, Role: domain.RoleTrackController, CreatedAt: now}
	if err := store.CreateUser(context.Background(), controller); err != nil {
		t.Fatal(err)
	}
	mission := domain.Mission{ID: "m", TenantID: "t", Reference: "R1", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 6, SegmentCount: 1, Status: domain.MissionPlanned, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.CreateMission(context.Background(), mission); err != nil {
		t.Fatal(err)
	}
	window := domain.TrackWindow{ID: "w", TenantID: "t", WindowCode: "AB1", StartMarker: "KM-010", EndMarker: "KM-080", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), CapacityMinutes: 10, Status: domain.WindowOpen, Version: 1, CreatedAt: now}
	if err := store.CreateWindow(context.Background(), window); err != nil {
		t.Fatal(err)
	}

	app := newTestApp(store, domain.FixedClock{T: now})
	if _, err := app.AssignMission(context.Background(), controller, "m", "w"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AssignMission(context.Background(), controller, "m", "w"); err == nil {
		t.Fatal("expected repeat assignment to fail")
	}
	storedWindow, _ := store.GetWindow(context.Background(), "t", "w")
	if storedWindow.ReservedMinutes != 6 {
		t.Fatalf("double reservation leaked: reserved=%d", storedWindow.ReservedMinutes)
	}
}

// TestAssignMissionAtomicSuccess confirms the happy path advances both the
// mission and the window together with consistent versions.
func TestAssignMissionAtomicSuccess(t *testing.T) {
	store := memory.New()
	now := time.Now().UTC()
	controller := domain.User{ID: "tc", TenantID: "t", Email: "c@x", Active: true, Role: domain.RoleTrackController, CreatedAt: now}
	if err := store.CreateUser(context.Background(), controller); err != nil {
		t.Fatal(err)
	}
	mission := domain.Mission{ID: "m", TenantID: "t", Reference: "R1", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 6, SegmentCount: 1, Status: domain.MissionPlanned, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.CreateMission(context.Background(), mission); err != nil {
		t.Fatal(err)
	}
	window := domain.TrackWindow{ID: "w", TenantID: "t", WindowCode: "AB1", StartMarker: "KM-010", EndMarker: "KM-080", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), CapacityMinutes: 10, Status: domain.WindowOpen, Version: 1, CreatedAt: now}
	if err := store.CreateWindow(context.Background(), window); err != nil {
		t.Fatal(err)
	}

	app := newTestApp(store, domain.FixedClock{T: now})
	assigned, err := app.AssignMission(context.Background(), controller, "m", "w")
	if err != nil || assigned.Status != domain.MissionWindowAssigned || assigned.WindowID == nil {
		t.Fatalf("assign failed: err=%v assigned=%#v", err, assigned)
	}
	if assigned.Version != 2 {
		t.Fatalf("expected mission version 2, got %d", assigned.Version)
	}
	storedWindow, _ := store.GetWindow(context.Background(), "t", "w")
	if storedWindow.ReservedMinutes != 6 || storedWindow.Version != 2 {
		t.Fatalf("window not reserved atomically: reserved=%d version=%d", storedWindow.ReservedMinutes, storedWindow.Version)
	}
}

// TestAssignMissionRejectsSectionMismatch verifies a line-marker mismatch is
// rejected without reserving capacity (tenant/section scoping).
func TestAssignMissionRejectsSectionMismatch(t *testing.T) {
	store := memory.New()
	now := time.Now().UTC()
	controller := domain.User{ID: "tc", TenantID: "t", Email: "c@x", Active: true, Role: domain.RoleTrackController, CreatedAt: now}
	if err := store.CreateUser(context.Background(), controller); err != nil {
		t.Fatal(err)
	}
	mission := domain.Mission{ID: "m", TenantID: "t", Reference: "R1", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 6, SegmentCount: 1, Status: domain.MissionPlanned, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.CreateMission(context.Background(), mission); err != nil {
		t.Fatal(err)
	}
	window := domain.TrackWindow{ID: "w", TenantID: "t", WindowCode: "AB1", StartMarker: "KM-020", EndMarker: "KM-080", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), CapacityMinutes: 10, Status: domain.WindowOpen, Version: 1, CreatedAt: now}
	if err := store.CreateWindow(context.Background(), window); err != nil {
		t.Fatal(err)
	}

	app := newTestApp(store, domain.FixedClock{T: now})
	if _, err := app.AssignMission(context.Background(), controller, "m", "w"); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("expected invalid section, got %v", err)
	}
	storedWindow, _ := store.GetWindow(context.Background(), "t", "w")
	if storedWindow.ReservedMinutes != 0 {
		t.Fatal("reservation leaked on section mismatch", storedWindow.ReservedMinutes)
	}
}

// TestAssignMissionForbiddenForNonController ensures only the track controller
// can reserve a possession window for a mission (controller-1 authorization).
func TestAssignMissionForbiddenForNonController(t *testing.T) {
	store := memory.New()
	now := time.Now().UTC()
	planner := domain.User{ID: "ip", TenantID: "t", Email: "p@x", Active: true, Role: domain.RoleInspectionPlanner, CreatedAt: now}
	if err := store.CreateUser(context.Background(), planner); err != nil {
		t.Fatal(err)
	}
	app := newTestApp(store, domain.FixedClock{T: now})
	if _, err := app.AssignMission(context.Background(), planner, "m", "w"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}
