package evidencebundle

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"testing"
)

func TestEvidenceBundleValidation(t *testing.T) {
	if _, err := Build("M", "S", nil); err != domain.ErrInvalid {
		t.Fatal(err)
	}
	if _, err := Build("M", "S", []Item{{Channel: "", SampleCount: 1, Bytes: 1}}); err != domain.ErrInvalid {
		t.Fatal(err)
	}
	m, err := Build("M", "S", []Item{{Channel: "A", SampleCount: 1, Bytes: 1, RequiresReview: true}})
	if err != nil {
		t.Fatal(err)
	}
	if m.FlaggedCount() != 1 {
		t.Fatal(m.FlaggedCount())
	}
}
