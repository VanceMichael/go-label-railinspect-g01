package alignment

import (
	"context"
	"errors"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"sort"
	"time"
)

type ControlPoint struct {
	Code            string
	Timezone        string
	OpenAt          time.Duration
	CloseAt         time.Duration
	HandoverMinutes int
}
type Segment struct {
	From             string
	To               string
	StartsAt         time.Time
	EndsAt           time.Time
	WindowCode       string
	AvailableMinutes int64
}
type Plan struct {
	MissionID    string
	Segments     []Segment
	TotalMinutes int
	TotalStops   int
}
type Planner struct {
	controlPoints map[string]ControlPoint
	segments      []Segment
}

func NewPlanner() *Planner {
	return &Planner{controlPoints: map[string]ControlPoint{}, segments: []Segment{}}
}
func (p *Planner) AddControlPoint(h ControlPoint) error {
	if h.Code == "" || h.HandoverMinutes < 0 || h.CloseAt <= h.OpenAt {
		return domain.ErrInvalid
	}
	if _, ok := p.controlPoints[h.Code]; ok {
		return domain.ErrConflict
	}
	p.controlPoints[h.Code] = h
	return nil
}
func (p *Planner) AddSegment(s Segment) error {
	if s.From == "" || s.To == "" || s.From == s.To || !s.EndsAt.After(s.StartsAt) || s.AvailableMinutes < 0 {
		return domain.ErrInvalid
	}
	if _, ok := p.controlPoints[s.From]; !ok {
		return domain.ErrNotFound
	}
	if _, ok := p.controlPoints[s.To]; !ok {
		return domain.ErrNotFound
	}
	p.segments = append(p.segments, s)
	return nil
}
func (p *Planner) Plan(ctx context.Context, mission string, from, to string, requiredMinutes int64, earliest time.Time) (Plan, error) {
	if requiredMinutes <= 0 {
		return Plan{}, domain.ErrInvalid
	}
	queue := []Segment{}
	for _, s := range p.segments {
		if s.From == from && s.AvailableMinutes >= requiredMinutes && !s.StartsAt.Before(earliest) {
			queue = append(queue, s)
		}
	}
	sort.Slice(queue, func(i, j int) bool { return queue[i].EndsAt.Before(queue[j].EndsAt) })
	if len(queue) == 0 {
		return Plan{}, domain.ErrNotFound
	}
	for _, first := range queue {
		if first.To == to {
			return Plan{MissionID: mission, Segments: []Segment{first}, TotalMinutes: int(first.EndsAt.Sub(first.StartsAt).Minutes())}, nil
		}
		for _, second := range p.segments {
			select {
			case <-ctx.Done():
				return Plan{}, ctx.Err()
			default:
			}
			if second.From == first.To && second.To == to && second.StartsAt.After(first.EndsAt.Add(time.Duration(p.controlPoints[first.To].HandoverMinutes)*time.Minute)) && second.AvailableMinutes >= requiredMinutes {
				total := int(second.EndsAt.Sub(first.StartsAt).Minutes())
				return Plan{MissionID: mission, Segments: []Segment{first, second}, TotalMinutes: total, TotalStops: 1}, nil
			}
		}
	}
	return Plan{}, errors.New("no feasible alignment")
}
