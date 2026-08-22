package postgres

import (
	"context"
	"errors"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/jackc/pgx/v5"
	"time"
)

func (s *Store) CreateMission(ctx context.Context, v domain.Mission) error {
	_, err := s.db.Exec(ctx, `INSERT INTO inspection_missions(id,tenant_id,reference,start_marker,end_marker,required_minutes,segment_count,status,window_id,idempotency_key,version,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, v.ID, v.TenantID, v.Reference, v.StartMarker, v.EndMarker, v.RequiredMinutes, v.SegmentCount, v.Status, v.WindowID, v.IdempotencyKey, v.Version, v.CreatedAt, v.UpdatedAt)
	if isUnique(err) {
		return domain.ErrConflict
	}
	return err
}
func (s *Store) GetMission(ctx context.Context, tenant, id string) (domain.Mission, error) {
	return s.mission(ctx, `SELECT id,tenant_id,reference,start_marker,end_marker,required_minutes,segment_count,status,window_id,idempotency_key,version,created_at,updated_at FROM inspection_missions WHERE tenant_id=$1 AND id=$2`, tenant, id)
}
func (s *Store) mission(ctx context.Context, q string, args ...any) (domain.Mission, error) {
	var v domain.Mission
	var status string
	err := s.db.QueryRow(ctx, q, args...).Scan(&v.ID, &v.TenantID, &v.Reference, &v.StartMarker, &v.EndMarker, &v.RequiredMinutes, &v.SegmentCount, &status, &v.WindowID, &v.IdempotencyKey, &v.Version, &v.CreatedAt, &v.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, domain.ErrNotFound
	}
	v.Status = domain.MissionStatus(status)
	return v, err
}
func (s *Store) UpdateMission(ctx context.Context, v domain.Mission, version int64) error {
	tag, err := s.db.Exec(ctx, `UPDATE inspection_missions SET reference=$3,start_marker=$4,end_marker=$5,required_minutes=$6,segment_count=$7,status=$8,window_id=$9,updated_at=$10,version=version+1 WHERE tenant_id=$1 AND id=$2 AND version=$11`, v.TenantID, v.ID, v.Reference, v.StartMarker, v.EndMarker, v.RequiredMinutes, v.SegmentCount, v.Status, v.WindowID, v.UpdatedAt, version)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (s *Store) ListMissions(ctx context.Context, tenant string, req domain.PageRequest) (domain.Page[domain.Mission], error) {
	req = req.Normalized()
	rows, err := s.db.Query(ctx, `SELECT id,tenant_id,reference,start_marker,end_marker,required_minutes,segment_count,status,window_id,idempotency_key,version,created_at,updated_at FROM inspection_missions WHERE tenant_id=$1 ORDER BY created_at,id LIMIT $2`, tenant, req.Limit)
	if err != nil {
		return domain.Page[domain.Mission]{}, err
	}
	defer rows.Close()
	out := make([]domain.Mission, 0)
	for rows.Next() {
		var v domain.Mission
		var st string
		if err := rows.Scan(&v.ID, &v.TenantID, &v.Reference, &v.StartMarker, &v.EndMarker, &v.RequiredMinutes, &v.SegmentCount, &st, &v.WindowID, &v.IdempotencyKey, &v.Version, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return domain.Page[domain.Mission]{}, err
		}
		v.Status = domain.MissionStatus(st)
		out = append(out, v)
	}
	var total int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM inspection_missions WHERE tenant_id=$1`, tenant).Scan(&total); err != nil {
		return domain.Page[domain.Mission]{}, err
	}
	return domain.Page[domain.Mission]{Items: out, Total: total}, rows.Err()
}
func (s *Store) FindByIdempotency(ctx context.Context, tenant, key string) (domain.Mission, error) {
	return s.mission(ctx, `SELECT id,tenant_id,reference,start_marker,end_marker,required_minutes,segment_count,status,window_id,idempotency_key,version,created_at,updated_at FROM inspection_missions WHERE tenant_id=$1 AND idempotency_key=$2`, tenant, key)
}
func (s *Store) CreateWindow(ctx context.Context, v domain.TrackWindow) error {
	_, err := s.db.Exec(ctx, `INSERT INTO track_windows(id,tenant_id,window_code,start_marker,end_marker,starts_at,ends_at,capacity_minutes,reserved_minutes,status,version,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, v.ID, v.TenantID, v.WindowCode, v.StartMarker, v.EndMarker, v.StartsAt, v.EndsAt, v.CapacityMinutes, v.ReservedMinutes, v.Status, v.Version, v.CreatedAt)
	return err
}
func (s *Store) GetWindow(ctx context.Context, tenant, id string) (domain.TrackWindow, error) {
	var v domain.TrackWindow
	var st string
	err := s.db.QueryRow(ctx, `SELECT id,tenant_id,window_code,start_marker,end_marker,starts_at,ends_at,capacity_minutes,reserved_minutes,status,version,created_at FROM track_windows WHERE tenant_id=$1 AND id=$2`, tenant, id).Scan(&v.ID, &v.TenantID, &v.WindowCode, &v.StartMarker, &v.EndMarker, &v.StartsAt, &v.EndsAt, &v.CapacityMinutes, &v.ReservedMinutes, &st, &v.Version, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, domain.ErrNotFound
	}
	v.Status = domain.WindowStatus(st)
	return v, err
}
func (s *Store) ReserveCapacity(ctx context.Context, tenant, id string, weight, version int64) error {
	tag, err := s.db.Exec(ctx, `UPDATE track_windows SET reserved_minutes=reserved_minutes+$4,version=version+1 WHERE tenant_id=$1 AND id=$2 AND version=$3 AND reserved_minutes+$4<=capacity_minutes`, tenant, id, version, weight)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (s *Store) UpdateWindowStatus(ctx context.Context, tenant, id string, status domain.WindowStatus, version int64) error {
	tag, err := s.db.Exec(ctx, `UPDATE track_windows SET status=$4,version=version+1 WHERE tenant_id=$1 AND id=$2 AND version=$3`, tenant, id, version, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	return nil
}

var _ = time.UTC
