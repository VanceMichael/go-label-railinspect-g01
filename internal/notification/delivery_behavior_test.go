package notification_test

import (
	"context"
	"errors"
	"testing"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/notification"
)

var errDeliveryReceiptTimeout = errors.New("delivery receipt timeout")

type receiptTimeoutSender struct {
	deliveries []notification.Message
	failOnce  bool
}

func (s *receiptTimeoutSender) Send(_ context.Context, message notification.Message) error {
	s.deliveries = append(s.deliveries, message)
	if s.failOnce {
		s.failOnce = false
		return errDeliveryReceiptTimeout
	}
	return nil
}

func TestAmbiguousNotificationFailureIsNotRetriedInline(t *testing.T) {
	router := notification.New()
	sender := &receiptTimeoutSender{failOnce: true}
	if err := router.Register("email", sender); err != nil {
		t.Fatal(err)
	}
	message := notification.Message{
		ID: "alert-13", TenantID: "tenant-a", Recipient: "controller@example.com",
		Channel: "email", Subject: "possession warning", Body: "inspection window closing",
	}
	if err := router.Deliver(context.Background(), message); !errors.Is(err, errDeliveryReceiptTimeout) {
		t.Fatalf("ambiguous delivery error = %v, want receipt timeout", err)
	}
	if len(sender.deliveries) != 1 || sender.deliveries[0].ID != message.ID {
		t.Fatalf("ambiguous delivery produced duplicates: %#v", sender.deliveries)
	}

	healthy := &receiptTimeoutSender{}
	router = notification.New()
	if err := router.Register("email", healthy); err != nil {
		t.Fatal(err)
	}
	if err := router.Deliver(context.Background(), message); err != nil {
		t.Fatalf("healthy delivery failed: %v", err)
	}
	if len(healthy.deliveries) != 1 || healthy.deliveries[0].ID != message.ID {
		t.Fatalf("healthy delivery count: %#v", healthy.deliveries)
	}
}
