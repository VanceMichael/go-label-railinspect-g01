package timing

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"time"
)

type Stop struct {
	Code        string
	ObservedAt  time.Time
	ProcessedAt time.Time
}
type Estimate struct {
	MissionID    string
	Arrival      time.Time
	Confidence   string
	DelayMinutes int
}

func Calculate(mission string, stops []Stop, now time.Time) (Estimate, error) {
	if mission == "" || len(stops) == 0 {
		return Estimate{}, domain.ErrInvalid
	}
	last := now
	for _, s := range stops {
		if s.Code == "" || !s.ProcessedAt.After(s.ObservedAt) || s.ObservedAt.Before(last) {
			return Estimate{}, domain.ErrInvalid
		}
		last = s.ProcessedAt
	}
	delay := 0
	if last.Before(now) {
		delay = int(now.Sub(last).Minutes())
	}
	confidence := "high"
	if len(stops) > 3 {
		confidence = "medium"
	}
	return Estimate{MissionID: mission, Arrival: last, Confidence: confidence, DelayMinutes: delay}, nil
}
func AddDelay(e Estimate, minutes int) (Estimate, error) {
	if minutes < 0 {
		return Estimate{}, domain.ErrInvalid
	}
	e.Arrival = e.Arrival.Add(time.Duration(minutes) * time.Minute)
	e.DelayMinutes += minutes
	if e.DelayMinutes > 120 {
		e.Confidence = "low"
	}
	return e, nil
}
