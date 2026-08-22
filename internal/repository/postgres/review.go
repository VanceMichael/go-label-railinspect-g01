package postgres

import (
	"context"
	"errors"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Store) GetDefectReview(ctx context.Context, id string) (domain.DefectReview, error) {
	var v domain.DefectReview
	var st string
	err := s.db.QueryRow(ctx, `SELECT id,mission_id,status,evidence_ref,reviewed_by,updated_at FROM defect_reviews WHERE mission_id=$1`, id).Scan(&v.ID, &v.MissionID, &st, &v.EvidenceRef, &v.ReviewedBy, &v.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, domain.ErrNotFound
	}
	v.Status = domain.ReviewStatus(st)
	return v, err
}
func (s *Store) PutDefectReview(ctx context.Context, v domain.DefectReview) error {
	_, err := s.db.Exec(ctx, `INSERT INTO defect_reviews(id,mission_id,status,evidence_ref,reviewed_by,updated_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(mission_id) DO UPDATE SET status=EXCLUDED.status,evidence_ref=EXCLUDED.evidence_ref,reviewed_by=EXCLUDED.reviewed_by,updated_at=EXCLUDED.updated_at`, v.ID, v.MissionID, v.Status, v.EvidenceRef, v.ReviewedBy, v.UpdatedAt)
	return err
}
func (s *Store) GetClearance(ctx context.Context, id string) (domain.RectificationClearance, error) {
	var v domain.RectificationClearance
	var st string
	err := s.db.QueryRow(ctx, `SELECT id,mission_id,status,engineer_id,notes,checked_at FROM rectification_clearances WHERE mission_id=$1`, id).Scan(&v.ID, &v.MissionID, &st, &v.EngineerID, &v.Notes, &v.CheckedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, domain.ErrNotFound
	}
	v.Status = domain.ClearanceStatus(st)
	return v, err
}
func (s *Store) PutClearance(ctx context.Context, v domain.RectificationClearance) error {
	_, err := s.db.Exec(ctx, `INSERT INTO rectification_clearances(id,mission_id,status,engineer_id,notes,checked_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(mission_id) DO UPDATE SET status=EXCLUDED.status,engineer_id=EXCLUDED.engineer_id,notes=EXCLUDED.notes,checked_at=EXCLUDED.checked_at`, v.ID, v.MissionID, v.Status, v.EngineerID, v.Notes, v.CheckedAt)
	return err
}
