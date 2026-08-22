package calibration

import (
	"errors"
	"testing"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
)

func TestCalibrationHistoryIsTenantAndSensorScoped(t *testing.T) {
	journal := New()
	now := time.Now().UTC()
	_ = journal.Record(Reading{ID: "a", TenantID: "A", MissionID: "M", SensorID: "gauge", OffsetMicrons: 8, CertifiedBy: "e1", CertifiedAt: now})
	_ = journal.Record(Reading{ID: "b", TenantID: "B", MissionID: "M", SensorID: "gauge", OffsetMicrons: 80, CertifiedBy: "e2", CertifiedAt: now})
	_ = journal.Record(Reading{ID: "c", TenantID: "A", MissionID: "M", SensorID: "accel", OffsetMicrons: 4, CertifiedBy: "e1", CertifiedAt: now.Add(time.Second)})
	if got := journal.History("A", ""); len(got) != 2 {
		t.Fatalf("history %#v", got)
	}
	if err := journal.VerifyLatest("A", 10); err != nil {
		t.Fatal(err)
	}
	if err := journal.VerifyLatest("B", 10); !errors.Is(err, domain.ErrState) {
		t.Fatal(err)
	}
}
