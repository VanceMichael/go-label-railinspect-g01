package evidencebundle

import (
	"testing"
	"time"
)

func TestEvidenceBundleSealAndWeight(t *testing.T) {
	m, err := Build("M", "S", []Item{{Channel: "B", SampleCount: 2, Bytes: 3}, {Channel: "A", SampleCount: 1, Bytes: 5}})
	if err != nil {
		t.Fatal(err)
	}
	if m.TotalBytes() != 11 {
		t.Fatal(m.TotalBytes())
	}
	sealed, err := m.Seal(time.Now().UTC())
	if err != nil || sealed.SealedAt == nil {
		t.Fatal(err)
	}
	if _, err = sealed.Seal(time.Now()); err == nil {
		t.Fatal("sealed twice")
	}
}
