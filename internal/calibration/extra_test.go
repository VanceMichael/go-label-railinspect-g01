package calibration

import (
	"errors"
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
)

func TestJournalRejectsInvalidAndDuplicateReadings(t *testing.T) {
	journal := New()
	if err := journal.Record(Reading{ID: "", TenantID: "T"}); err != domain.ErrInvalid {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	reading := Reading{ID: "x", TenantID: "T", MissionID: "M", SensorID: "accel", CertifiedBy: "engineer", CertifiedAt: now}
	if err := journal.Record(reading); err != nil {
		t.Fatal(err)
	}
	if err := journal.Record(reading); err != domain.ErrConflict {
		t.Fatal(err)
	}
	older := reading
	older.ID = "older"
	older.CertifiedAt = now.Add(-time.Second)
	if err := journal.Record(older); !errors.Is(err, domain.ErrConflict) {
		t.Fatal(err)
	}
}
