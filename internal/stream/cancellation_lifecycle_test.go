package stream

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCanceledTelemetryPublishReleasesSubscriberLifecycle(t *testing.T) {
	bus := New[string]()
	subscriberID, deliveries, err := bus.Subscribe(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(context.Background(), "reading-1"); err != nil {
		t.Fatalf("initial publish failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	publishStarted := make(chan struct{})
	publishResult := make(chan error, 1)
	go func() {
		close(publishStarted)
		publishResult <- bus.Publish(ctx, "reading-2")
	}()
	<-publishStarted

	cancel()

	select {
	case err := <-publishResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled publish returned %v", err)
		}
	case <-time.After(2 * time.Second):
		<-deliveries
		err := <-publishResult
		t.Fatalf("canceled publish stayed blocked until capacity was released, then returned %v", err)
	}
	if got := <-deliveries; got != "reading-1" {
		t.Fatalf("unexpected buffered delivery %q", got)
	}
	select {
	case got := <-deliveries:
		t.Fatalf("canceled telemetry was delivered as %q", got)
	default:
	}
	bus.Unsubscribe(subscriberID)
	if _, open := <-deliveries; open {
		t.Fatal("subscriber channel remained open after removal")
	}

	healthy := New[string]()
	_, received, err := healthy.Subscribe(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := healthy.Publish(context.Background(), "reading-ok"); err != nil {
		t.Fatalf("publish with available capacity failed: %v", err)
	}
	if got := <-received; got != "reading-ok" {
		t.Fatalf("unexpected telemetry delivery %q", got)
	}
}
