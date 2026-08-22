package postgres

import (
	"context"
	"errors"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/jackc/pgx/v5"
	"time"
)

func (s *Store) AssignMission(ctx context.Context, tenant, missionID, windowID string, missionVersion, windowVersion int64, at time.Time) (domain.Mission, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return domain.Mission{}, err
	}
	defer tx.Rollback(ctx)
	var mission domain.Mission
	var missionStatus string
	err = tx.QueryRow(ctx, `SELECT id,tenant_id,reference,start_marker,end_marker,required_minutes,segment_count,status,window_id,idempotency_key,version,created_at,updated_at FROM inspection_missions WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenant, missionID).Scan(&mission.ID, &mission.TenantID, &mission.Reference, &mission.StartMarker, &mission.EndMarker, &mission.RequiredMinutes, &mission.SegmentCount, &missionStatus, &mission.WindowID, &mission.IdempotencyKey, &mission.Version, &mission.CreatedAt, &mission.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Mission{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Mission{}, err
	}
	mission.Status = domain.MissionStatus(missionStatus)
	var window domain.TrackWindow
	var windowStatus string
	err = tx.QueryRow(ctx, `SELECT id,tenant_id,window_code,start_marker,end_marker,starts_at,ends_at,capacity_minutes,reserved_minutes,status,version,created_at FROM track_windows WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenant, windowID).Scan(&window.ID, &window.TenantID, &window.WindowCode, &window.StartMarker, &window.EndMarker, &window.StartsAt, &window.EndsAt, &window.CapacityMinutes, &window.ReservedMinutes, &windowStatus, &window.Version, &window.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Mission{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Mission{}, err
	}
	window.Status = domain.WindowStatus(windowStatus)
	if mission.Version != missionVersion || window.Version != windowVersion {
		return domain.Mission{}, domain.ErrConflict
	}
	if !mission.CanTransition(domain.MissionWindowAssigned) || window.Status != domain.WindowOpen {
		return domain.Mission{}, domain.ErrState
	}
	if mission.StartMarker != window.StartMarker || mission.EndMarker != window.EndMarker {
		return domain.Mission{}, domain.ErrInvalid
	}
	if err := domain.ValidateCapacity(window, mission.RequiredMinutes); err != nil {
		return domain.Mission{}, err
	}
	if _, err = tx.Exec(ctx, `UPDATE track_windows SET reserved_minutes=reserved_minutes+$3,version=version+1 WHERE tenant_id=$1 AND id=$2`, tenant, windowID, mission.RequiredMinutes); err != nil {
		return domain.Mission{}, err
	}
	if _, err = tx.Exec(ctx, `UPDATE inspection_missions SET status=$3,window_id=$4,updated_at=$5,version=version+1 WHERE tenant_id=$1 AND id=$2`, tenant, missionID, domain.MissionWindowAssigned, windowID, at); err != nil {
		return domain.Mission{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.Mission{}, err
	}
	mission.Status = domain.MissionWindowAssigned
	mission.WindowID = &windowID
	mission.UpdatedAt = at
	mission.Version++
	return mission, nil
}
