package snapshot

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"sort"
	"time"
)

type Snapshot struct {
	Version   int64
	TenantID  string
	CreatedAt time.Time
	Missions  []domain.Mission
	Legs      []domain.TrackWindow
	Hash      string
}

func Make(version int64, tenant string, inspection_missions []domain.Mission, windows []domain.TrackWindow, at time.Time) (Snapshot, error) {
	if version < 1 || tenant == "" || at.IsZero() {
		return Snapshot{}, domain.ErrInvalid
	}
	s := Snapshot{Version: version, TenantID: tenant, CreatedAt: at, Missions: append([]domain.Mission(nil), inspection_missions...), Legs: append([]domain.TrackWindow(nil), windows...)}
	sort.Slice(s.Missions, func(i, j int) bool { return s.Missions[i].ID < s.Missions[j].ID })
	sort.Slice(s.Legs, func(i, j int) bool { return s.Legs[i].ID < s.Legs[j].ID })
	s.Hash = hash(s)
	return s, nil
}
func (s Snapshot) EqualPayload(other Snapshot) bool {
	return s.Hash == other.Hash && s.TenantID == other.TenantID && s.Version == other.Version
}
func (s Snapshot) Validate() error {
	if s.Version < 1 || s.TenantID == "" || s.Hash == "" {
		return domain.ErrInvalid
	}
	if s.Hash != hash(s) {
		return domain.ErrConflict
	}
	return nil
}
func hash(s Snapshot) string {
	b, _ := json.Marshal(struct {
		V int64
		T string
		S []domain.Mission
		L []domain.TrackWindow
	}{s.Version, s.TenantID, s.Missions, s.Legs})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
