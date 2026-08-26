package calibration

import (
	"testing"
	"time"
)

func TestJournalTracksLatestCalibration(t *testing.T) {
	journal := New()
	now := time.Now().UTC()
	first := Reading{ID: "1", TenantID: "T", MissionID: "M", SensorID: "gauge-left", OffsetMicrons: 40, CertifiedBy: "engineer", CertifiedAt: now}
	second := Reading{ID: "2", TenantID: "T", MissionID: "M", SensorID: "gauge-left", OffsetMicrons: -5, CertifiedBy: "engineer", CertifiedAt: now.Add(time.Second)}
	if err := journal.Record(first); err != nil {
		t.Fatal(err)
	}
	if err := journal.Record(second); err != nil {
		t.Fatal(err)
	}
	latest, err := journal.Latest("T", "gauge-left")
	if err != nil || latest.ID != "2" {
		t.Fatalf("%v %#v", err, latest)
	}
	if err := journal.VerifyLatest("T", 10); err != nil {
		t.Fatal(err)
	}
}
