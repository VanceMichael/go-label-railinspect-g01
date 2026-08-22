package service_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/repository/memory"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/service"
)

type assignmentConflictStore struct {
	*memory.Store
	failAssignment bool
}

func (s *assignmentConflictStore) AssignMission(ctx context.Context, tenant, missionID, windowID string, missionVersion, windowVersion int64, at time.Time) (domain.Mission, error) {
	if s.failAssignment {
		return domain.Mission{}, domain.ErrConflict
	}
	return s.Store.AssignMission(ctx, tenant, missionID, windowID, missionVersion, windowVersion, at)
}

func (s *assignmentConflictStore) UpdateMission(ctx context.Context, mission domain.Mission, version int64) error {
	if s.failAssignment {
		return domain.ErrConflict
	}
	return s.Store.UpdateMission(ctx, mission, version)
}

func TestAssignMissionDoesNotLeakWindowReservationWhenMissionWriteFails(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	store := &assignmentConflictStore{Store: memory.New(), failAssignment: true}
	mission := domain.Mission{
		ID: "mission-atomicity", TenantID: "tenant-a", Reference: "DYN-2026-041",
		StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 30,
		SegmentCount: 7, Status: domain.MissionPlanned, Version: 1,
		CreatedAt: now, UpdatedAt: now,
	}
	window := domain.TrackWindow{
		ID: "window-night-41", TenantID: "tenant-a", WindowCode: "POS-0041",
		StartMarker: "KM-010", EndMarker: "KM-080", StartsAt: now.Add(time.Hour),
		EndsAt: now.Add(2 * time.Hour), CapacityMinutes: 60, Status: domain.WindowOpen,
		Version: 1, CreatedAt: now,
	}
	if err := store.CreateMission(ctx, mission); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateWindow(ctx, window); err != nil {
		t.Fatal(err)
	}
	app := service.NewApplication(store, time.Hour, slog.New(slog.NewTextHandler(io.Discard, nil)))
	controller := domain.User{ID: "controller-1", TenantID: "tenant-a", Role: domain.RoleTrackController, Active: true}

	if _, err := app.AssignMission(ctx, controller, mission.ID, window.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected assignment conflict, got %v", err)
	}
	storedMission, err := store.GetMission(ctx, "tenant-a", mission.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedMission.Status != domain.MissionPlanned || storedMission.WindowID != nil || storedMission.Version != 1 {
		t.Fatalf("failed assignment changed mission: %#v", storedMission)
	}
	storedWindow, err := store.GetWindow(ctx, "tenant-a", window.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedWindow.ReservedMinutes != 0 || storedWindow.Version != 1 {
		t.Fatalf("failed assignment consumed window capacity: %#v", storedWindow)
	}

	store.failAssignment = false
	assigned, err := app.AssignMission(ctx, controller, mission.ID, window.ID)
	if err != nil {
		t.Fatalf("valid assignment failed after conflict: %v", err)
	}
	if assigned.Status != domain.MissionWindowAssigned || assigned.WindowID == nil || *assigned.WindowID != window.ID || assigned.Version != 2 {
		t.Fatalf("unexpected assigned mission: %#v", assigned)
	}
	storedWindow, err = store.GetWindow(ctx, "tenant-a", window.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedWindow.ReservedMinutes != mission.RequiredMinutes || storedWindow.Version != 2 {
		t.Fatalf("valid assignment did not reserve exactly once: %#v", storedWindow)
	}
}
