package evidencebundle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"sort"
	"time"
)

type Item struct {
	Channel        string
	Description    string
	SampleCount    int
	Bytes          int64
	RequiresReview bool
}
type EvidenceBundle struct {
	ID        string
	MissionID string
	Version   int
	Items     []Item
	SealedAt  *time.Time
	Hash      string
}

func Validate(items []Item) error {
	if len(items) == 0 {
		return domain.ErrInvalid
	}
	for _, item := range items {
		if item.Channel == "" || item.SampleCount <= 0 || item.Bytes <= 0 {
			return domain.ErrInvalid
		}
	}
	return nil
}
func Build(id, mission string, items []Item) (EvidenceBundle, error) {
	if err := Validate(items); err != nil {
		return EvidenceBundle{}, err
	}
	copyItems := append([]Item(nil), items...)
	sort.Slice(copyItems, func(i, j int) bool { return copyItems[i].Channel < copyItems[j].Channel })
	m := EvidenceBundle{ID: id, MissionID: mission, Version: 1, Items: copyItems}
	m.Hash = hash(m)
	return m, nil
}
func (m EvidenceBundle) Seal(now time.Time) (EvidenceBundle, error) {
	if m.SealedAt != nil {
		return EvidenceBundle{}, domain.ErrConflict
	}
	m.SealedAt = &now
	m.Hash = hash(m)
	return m, nil
}
func (m EvidenceBundle) TotalBytes() int64 {
	var n int64
	for _, i := range m.Items {
		n += i.Bytes * int64(i.SampleCount)
	}
	return n
}
func (m EvidenceBundle) FlaggedCount() int {
	n := 0
	for _, i := range m.Items {
		if i.RequiresReview {
			n += i.SampleCount
		}
	}
	return n
}
func hash(m EvidenceBundle) string {
	b, _ := json.Marshal(struct {
		ID      string
		Mission string
		Version int
		Items   []Item
	}{m.ID, m.MissionID, m.Version, m.Items})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
