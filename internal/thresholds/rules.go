package thresholds

import (
	"sort"
	"time"

	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
)

type Rule struct {
	StartMarker     string
	EndMarker       string
	Metric          string
	WarningMicrons  int64
	CriticalMicrons int64
	EffectiveFrom   time.Time
	EffectiveTo     time.Time
}

type Assessment struct {
	Metric          string
	ObservedMicrons int64
	Severity        string
	ExcessMicrons   int64
	Rule            Rule
}

type Table struct {
	rules []Rule
}

func NewTable() *Table {
	return &Table{rules: make([]Rule, 0)}
}

func (t *Table) Add(rule Rule) error {
	if rule.StartMarker == "" || rule.EndMarker == "" || rule.StartMarker == rule.EndMarker || rule.Metric == "" || rule.WarningMicrons <= 0 || rule.CriticalMicrons <= rule.WarningMicrons || !rule.EffectiveTo.After(rule.EffectiveFrom) {
		return domain.ErrInvalid
	}
	t.rules = append(t.rules, rule)
	return nil
}

func (t *Table) Evaluate(startMarker, endMarker, metric string, observed int64, at time.Time) (Assessment, error) {
	if startMarker == "" || endMarker == "" || metric == "" || observed < 0 {
		return Assessment{}, domain.ErrInvalid
	}
	candidates := make([]Rule, 0)
	for _, rule := range t.rules {
		if rule.StartMarker == startMarker && rule.EndMarker == endMarker && rule.Metric == metric && !at.Before(rule.EffectiveFrom) && at.Before(rule.EffectiveTo) {
			candidates = append(candidates, rule)
		}
	}
	if len(candidates) == 0 {
		return Assessment{}, domain.ErrNotFound
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].EffectiveFrom.After(candidates[j].EffectiveFrom)
	})
	rule := candidates[0]
	result := Assessment{Metric: metric, ObservedMicrons: observed, Severity: "normal", Rule: rule}
	switch {
	case observed >= rule.CriticalMicrons:
		result.Severity = "critical"
		result.ExcessMicrons = observed - rule.CriticalMicrons
	case observed >= rule.WarningMicrons:
		result.Severity = "warning"
		result.ExcessMicrons = observed - rule.WarningMicrons
	}
	return result, nil
}
