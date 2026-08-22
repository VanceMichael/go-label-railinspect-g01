package scheduling

import (
	"context"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
	"time"
)

func TestWindowCapacity(t *testing.T) {
	l := NewRegistry()
	if err := l.DefineWindow("L1", 100); err != nil {
		t.Fatal(err)
	}
	a, err := l.Reserve(context.Background(), Request{TenantID: "T", MissionID: "S1", WindowID: "L1", RequiredMinutes: 60})
	if err != nil || !a.Accepted {
		t.Fatalf("reserve: %v", err)
	}
	if _, err = l.Reserve(context.Background(), Request{TenantID: "T", MissionID: "S2", WindowID: "L1", RequiredMinutes: 50}); err != domain.ErrCapacity {
		t.Fatalf("want capacity, got %v", err)
	}
	available, _ := l.Available("L1")
	if available != 40 {
		t.Fatalf("available %d", available)
	}
	if err := l.Release(a.ID); err != nil {
		t.Fatal(err)
	}
	available, _ = l.Available("L1")
	if available != 100 {
		t.Fatalf("release did not restore: %d", available)
	}
}
func TestWindowTenantIsolation(t *testing.T) {
	l := NewRegistry()
	_ = l.DefineWindow("L", 10)
	_, _ = l.Reserve(context.Background(), Request{TenantID: "A", MissionID: "S", WindowID: "L", RequiredMinutes: 1})
	if got := len(l.List("B")); got != 0 {
		t.Fatalf("leaked %d allocations", got)
	}
	if _, err := l.Reserve(context.Background(), Request{WindowID: "L", RequiredMinutes: 0}); err != domain.ErrInvalid {
		t.Fatal(err)
	}
}
func TestWindowReservationCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	l := NewRegistry()
	_ = l.DefineWindow("L", 10)
	if _, err := l.Reserve(ctx, Request{TenantID: "T", MissionID: "S", WindowID: "L", RequiredMinutes: 1}); err != context.Canceled {
		t.Fatal(err)
	}
	_ = time.Now()
}
