package operationsview

import (
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"sort"
	"time"
)

type MissionRow struct {
	Reference       string
	Status          domain.MissionStatus
	RequiredMinutes int64
	CreatedAt       time.Time
}
type Summary struct {
	Total           int
	RequiredMinutes int64
	ByStatus        map[domain.MissionStatus]int
	Latest          []MissionRow
}

func Build(rows []MissionRow, limit int) Summary {
	if limit < 1 {
		limit = 10
	}
	out := Summary{ByStatus: map[domain.MissionStatus]int{}}
	copyRows := append([]MissionRow(nil), rows...)
	sort.Slice(copyRows, func(i, j int) bool { return copyRows[i].CreatedAt.After(copyRows[j].CreatedAt) })
	for _, r := range copyRows {
		out.Total++
		out.RequiredMinutes += r.RequiredMinutes
		out.ByStatus[r.Status]++
	}
	if len(copyRows) > limit {
		copyRows = copyRows[:limit]
	}
	out.Latest = copyRows
	return out
}
func Window(rows []MissionRow, start, end time.Time) []MissionRow {
	out := make([]MissionRow, 0)
	for _, r := range rows {
		if !r.CreatedAt.Before(start) && r.CreatedAt.Before(end) {
			out = append(out, r)
		}
	}
	return out
}
