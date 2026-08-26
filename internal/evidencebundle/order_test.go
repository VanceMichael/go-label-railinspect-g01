package evidencebundle

import (
	"testing"
)

func TestBuildOrderStable(t *testing.T) {
	m, err := Build("M", "S", []Item{{Channel: "B", SampleCount: 1, Bytes: 1}, {Channel: "A", SampleCount: 1, Bytes: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if m.Items[0].Channel != "A" || m.Items[1].Channel != "B" {
		t.Fatal(m.Items)
	}
}
