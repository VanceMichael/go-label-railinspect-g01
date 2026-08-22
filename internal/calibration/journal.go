package calibration

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
)

type Reading struct {
	ID            string
	TenantID      string
	MissionID     string
	SensorID      string
	OffsetMicrons int64
	CertifiedBy   string
	CertifiedAt   time.Time
}

type Journal struct {
	mu      sync.RWMutex
	entries []Reading
	latest  map[string]Reading
}

func New() *Journal {
	return &Journal{entries: make([]Reading, 0), latest: make(map[string]Reading)}
}

func (j *Journal) Record(reading Reading) error {
	if reading.ID == "" || reading.TenantID == "" || reading.MissionID == "" || reading.SensorID == "" || reading.CertifiedBy == "" || reading.CertifiedAt.IsZero() {
		return domain.ErrInvalid
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, old := range j.entries {
		if old.ID == reading.ID {
			return domain.ErrConflict
		}
	}
	key := reading.TenantID + "|" + reading.SensorID
	if old, ok := j.latest[key]; ok && !reading.CertifiedAt.After(old.CertifiedAt) {
		return fmt.Errorf("%w: calibration chronology", domain.ErrConflict)
	}
	j.entries = append(j.entries, reading)
	j.latest[key] = reading
	return nil
}

func (j *Journal) Latest(tenant, sensor string) (Reading, error) {
	j.mu.RLock()
	defer j.mu.RUnlock()
	reading, ok := j.latest[tenant+"|"+sensor]
	if !ok {
		return Reading{}, domain.ErrNotFound
	}
	return reading, nil
}

func (j *Journal) History(tenant, sensor string) []Reading {
	j.mu.RLock()
	defer j.mu.RUnlock()
	out := make([]Reading, 0)
	for _, reading := range j.entries {
		if reading.TenantID == tenant && (sensor == "" || reading.SensorID == sensor) {
			out = append(out, reading)
		}
	}
	sort.Slice(out, func(i, k int) bool { return out[i].CertifiedAt.Before(out[k].CertifiedAt) })
	return out
}

func (j *Journal) VerifyLatest(tenant string, maximumDrift int64) error {
	if maximumDrift < 0 {
		return domain.ErrInvalid
	}
	j.mu.RLock()
	defer j.mu.RUnlock()
	for key, reading := range j.latest {
		if reading.TenantID != tenant {
			continue
		}
		offset := reading.OffsetMicrons
		if offset < 0 {
			offset = -offset
		}
		if offset > maximumDrift {
			return fmt.Errorf("%w: sensor %s drift %d microns", domain.ErrState, key, offset)
		}
	}
	return nil
}
