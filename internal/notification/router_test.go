package notification

import (
	"context"
	"errors"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
	"time"
)

func TestDelivery(t *testing.T) {
	r := New()
	sender := &MemorySender{}
	if err := r.Register("email", sender); err != nil {
		t.Fatal(err)
	}
	if err := r.Deliver(context.Background(), Message{ID: "1", Recipient: "a", Channel: "email", Body: "hello"}); err != nil {
		t.Fatal(err)
	}
	if len(sender.Sent) != 1 {
		t.Fatal(sender.Sent)
	}
	if err := r.Deliver(context.Background(), Message{ID: "2", Recipient: "a", Channel: "sms", Body: "x"}); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}

// receiptTimeoutSender simulates a supplier that has already accepted the
// message but whose receipt (ACK) times out. It records every accepted message
// so a duplicate delivery is observable, and always returns a receipt-timeout
// error to mirror the field scenario.
type receiptTimeoutSender struct {
	accepted []Message
}

func (s *receiptTimeoutSender) Send(_ context.Context, v Message) error {
	s.accepted = append(s.accepted, v)
	return errors.New("supplier receipt timeout")
}

// TestDeliveryPreservesReceiptTimeout covers the alert-13 / tenant-a field
// scenario: the supplier already received the message but the receipt (ACK)
// timed out. The delivery call must preserve that error rather than swallow it,
// and the message ID alert-13 may appear only once in this call — an inline
// retry must not re-send it and form a duplicate alert.
func TestDeliveryPreservesReceiptTimeout(t *testing.T) {
	r := New()
	sender := &receiptTimeoutSender{}
	if err := r.Register("supplier", sender); err != nil {
		t.Fatal(err)
	}

	msg := Message{
		ID:        "alert-13",
		TenantID:  "tenant-a",
		Recipient: "supplier-endpoint",
		Channel:   "supplier",
		Body:      "exceedance alert",
		CreatedAt: time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC),
	}
	err := r.Deliver(context.Background(), msg)
	if err == nil {
		t.Fatal("expected receipt timeout error to be preserved, got nil")
	}

	// The supplier must have accepted alert-13 exactly once.
	var seen int
	for _, m := range sender.accepted {
		if m.ID == "alert-13" {
			seen++
		}
	}
	if seen != 1 {
		t.Fatalf("alert-13 must be delivered exactly once, got %d", seen)
	}
}
