package filter

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"strings"
	"time"
)

type Mission struct {
	ID              string
	TenantID        string
	Reference       string
	Status          domain.MissionStatus
	StartMarker     string
	EndMarker       string
	RequiredMinutes int64
	CreatedAt       time.Time
}
type Input struct {
	TenantID    string
	Text        string
	Statuses    []domain.MissionStatus
	StartMarker string
	EndMarker   string
	MinMinutes  int64
	MaxMinutes  int64
	Since       *time.Time
	Until       *time.Time
}

func Apply(items []Mission, in Input) []Mission {
	out := make([]Mission, 0)
	statuses := map[domain.MissionStatus]bool{}
	for _, s := range in.Statuses {
		statuses[s] = true
	}
	text := strings.ToLower(strings.TrimSpace(in.Text))
	for _, item := range items {
		if in.TenantID != "" && item.TenantID != in.TenantID {
			continue
		}
		if text != "" && !strings.Contains(strings.ToLower(item.Reference), text) {
			continue
		}
		if len(statuses) > 0 && !statuses[item.Status] {
			continue
		}
		if in.StartMarker != "" && item.StartMarker != in.StartMarker {
			continue
		}
		if in.EndMarker != "" && item.EndMarker != in.EndMarker {
			continue
		}
		if in.MinMinutes > 0 && item.RequiredMinutes < in.MinMinutes {
			continue
		}
		if in.MaxMinutes > 0 && item.RequiredMinutes > in.MaxMinutes {
			continue
		}
		if in.Since != nil && item.CreatedAt.Before(*in.Since) {
			continue
		}
		if in.Until != nil && !item.CreatedAt.Before(*in.Until) {
			continue
		}
		out = append(out, item)
	}
	return out
}
func Normalize(in Input) Input {
	in.Text = strings.TrimSpace(in.Text)
	in.StartMarker = strings.ToUpper(strings.TrimSpace(in.StartMarker))
	in.EndMarker = strings.ToUpper(strings.TrimSpace(in.EndMarker))
	if in.MinMinutes < 0 {
		in.MinMinutes = 0
	}
	if in.MaxMinutes < 0 {
		in.MaxMinutes = 0
	}
	return in
}
