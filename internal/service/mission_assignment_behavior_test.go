package service_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/repository"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/repository/memory"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/service"
)

var errWindowActivation = errors.New("window activation unavailable")

type assignmentStatusFaultStore struct {
	repository.Store
	failWindowActivation bool
}

func (s *assignmentStatusFaultStore) UpdateWindowStatus(ctx context.Context, tenant, id string, status domain.WindowStatus, version int64) error {
	if s.failWindowActivation {
		return errWindowActivation
	}
	return s.Store.UpdateWindowStatus(ctx, tenant, id, status, version)
}

func TestMissionAssignmentRollsBackWindowActivationFailure(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 22, 1, 0, 0, 0, time.UTC)
	base := memory.New()
	store := &assignmentStatusFaultStore{Store: base, failWindowActivation: true}
	app := service.NewApplication(store, time.Hour, slog.Default())
	controller := domain.User{ID: "controller-1", TenantID: "tenant-a", Role: domain.RoleTrackController, Active: true}
	mission := domain.Mission{
		ID: "mission-1", TenantID: "tenant-a", Reference: "NIGHT-010-080",
		StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 30,
		SegmentCount: 2, Status: domain.MissionPlanned, Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	window := domain.TrackWindow{
		ID: "window-1", TenantID: "tenant-a", WindowCode: "POS-17",
		StartMarker: "KM-010", EndMarker: "KM-080", StartsAt: now.Add(time.Hour),
		EndsAt: now.Add(3 * time.Hour), CapacityMinutes: 60, Status: domain.WindowOpen,
		Version: 1, CreatedAt: now,
	}
	if err := base.CreateMission(ctx, mission); err != nil {
		t.Fatal(err)
	}
	if err := base.CreateWindow(ctx, window); err != nil {
		t.Fatal(err)
	}

	if _, err := app.AssignMission(ctx, controller, mission.ID, window.ID); !errors.Is(err, errWindowActivation) {
		t.Fatalf("want activation failure, got %v", err)
	}
	storedMission, err := base.GetMission(ctx, controller.TenantID, mission.ID)
	if err != nil {
		t.Fatal(err)
	}
	storedWindow, err := base.GetWindow(ctx, controller.TenantID, window.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedMission.Status != domain.MissionPlanned || storedMission.WindowID != nil || storedMission.Version != 1 {
		t.Fatalf("failed assignment changed mission: %#v", storedMission)
	}
	if storedWindow.Status != domain.WindowOpen || storedWindow.ReservedMinutes != 0 || storedWindow.Version != 1 {
		t.Fatalf("failed assignment changed window: %#v", storedWindow)
	}

	store.failWindowActivation = false
	assigned, err := app.AssignMission(ctx, controller, mission.ID, window.ID)
	if err != nil {
		t.Fatalf("retry assignment: %v", err)
	}
	if assigned.Status != domain.MissionWindowAssigned || assigned.WindowID == nil || *assigned.WindowID != window.ID {
		t.Fatalf("unexpected retry result: %#v", assigned)
	}
	storedMission, err = base.GetMission(ctx, controller.TenantID, mission.ID)
	if err != nil {
		t.Fatal(err)
	}
	storedWindow, err = base.GetWindow(ctx, controller.TenantID, window.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedMission.Status != domain.MissionWindowAssigned || storedMission.WindowID == nil || *storedMission.WindowID != window.ID {
		t.Fatalf("retry did not persist mission assignment: %#v", storedMission)
	}
	if storedWindow.Status != domain.WindowInUse || storedWindow.ReservedMinutes != mission.RequiredMinutes {
		t.Fatalf("retry did not persist window lifecycle: %#v", storedWindow)
	}
}
