package service_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/repository/memory"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/service"
)

func TestMissionIdempotencyDoesNotCrossTenantBoundaries(t *testing.T) {
	ctx := context.Background()
	store := memory.New()
	app := service.NewApplication(store, time.Hour, slog.New(slog.NewTextHandler(io.Discard, nil)))
	plannerA := domain.User{ID: "planner-a", TenantID: "tenant-a", Role: domain.RoleInspectionPlanner, Active: true}
	plannerB := domain.User{ID: "planner-b", TenantID: "tenant-b", Role: domain.RoleInspectionPlanner, Active: true}
	firstInput := domain.Mission{ID: "mission-a", Reference: "DYN-A-001", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 20, SegmentCount: 2}
	first, err := app.CreateMission(ctx, plannerA, firstInput, "shared-possession-request")
	if err != nil {
		t.Fatal(err)
	}
	replay, err := app.CreateMission(ctx, plannerA, domain.Mission{ID: "different-id", Reference: "ignored-replay", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 99, SegmentCount: 9}, "shared-possession-request")
	if err != nil {
		t.Fatal(err)
	}
	if replay.ID != first.ID || replay.TenantID != plannerA.TenantID || replay.Reference != first.Reference {
		t.Fatalf("same-tenant idempotent replay changed the original mission: first=%#v replay=%#v", first, replay)
	}

	second, err := app.CreateMission(ctx, plannerB, domain.Mission{ID: "mission-b", Reference: "DYN-B-001", StartMarker: "KM-010", EndMarker: "KM-080", RequiredMinutes: 35, SegmentCount: 3}, "shared-possession-request")
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != "mission-b" || second.TenantID != plannerB.TenantID || second.Reference != "DYN-B-001" || second.RequiredMinutes != 35 {
		t.Fatalf("tenant B received another tenant's idempotent mission: %#v", second)
	}
	if _, err := store.GetMission(ctx, plannerB.TenantID, "mission-b"); err != nil {
		t.Fatalf("tenant B mission was not persisted independently: %v", err)
	}
	if _, err := store.GetMission(ctx, plannerA.TenantID, first.ID); err != nil {
		t.Fatalf("tenant A mission disappeared after tenant B creation: %v", err)
	}
}
