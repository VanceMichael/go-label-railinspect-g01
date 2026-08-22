package reviewflow_test

import (
	"context"
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/reviewflow"
)

func TestReadingReviewCaseDoesNotExposeStoredDocuments(t *testing.T) {
	now := time.Date(2026, 8, 22, 4, 0, 0, 0, time.UTC)
	workflow := reviewflow.NewWorkflow()
	if err := workflow.Open(context.Background(), reviewflow.Case{
		ID: "case-ownership", MissionID: "mission-ownership", TenantID: "tenant-a",
	}); err != nil {
		t.Fatal(err)
	}
	if err := workflow.Attach(context.Background(), "mission-ownership", reviewflow.Document{
		Number: "CERT-ORIGINAL", Kind: "possession", IssuedAt: now, ExpiresAt: now.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	view, err := workflow.Get("mission-ownership")
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Documents) != 1 || view.Documents[0].Number != "CERT-ORIGINAL" {
		t.Fatalf("unexpected initial review case: %#v", view)
	}
	view.Documents[0].Number = "LOCALLY-EDITED"

	stored, err := workflow.Get("mission-ownership")
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Documents) != 1 || stored.Documents[0].Number != "CERT-ORIGINAL" {
		t.Fatalf("local view mutation changed stored document: %#v", stored)
	}
}
