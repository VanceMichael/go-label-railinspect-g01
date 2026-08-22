package repository

import (
	"context"
	"github.com/VanceMichael/go-base-railinspect-g01/internal/domain"
	"time"
)

type UserRepository interface {
	GetUserByEmail(context.Context, string) (domain.User, error)
	GetUser(context.Context, string) (domain.User, error)
	CreateUser(context.Context, domain.User) error
	DeactivateUser(context.Context, string, time.Time) error
}
type SessionRepository interface {
	CreateSession(context.Context, domain.Session) error
	GetSession(context.Context, string) (domain.Session, error)
	RevokeSession(context.Context, string, time.Time) error
	RevokeUserSessions(context.Context, string, time.Time) error
}
type MissionRepository interface {
	CreateMission(context.Context, domain.Mission) error
	GetMission(context.Context, string, string) (domain.Mission, error)
	UpdateMission(context.Context, domain.Mission, int64) error
	ListMissions(context.Context, string, domain.PageRequest) (domain.Page[domain.Mission], error)
	FindByIdempotency(context.Context, string, string) (domain.Mission, error)
}
type TrackWindowRepository interface {
	CreateWindow(context.Context, domain.TrackWindow) error
	GetWindow(context.Context, string, string) (domain.TrackWindow, error)
	ReserveCapacity(context.Context, string, string, int64, int64) error
	UpdateWindowStatus(context.Context, string, string, domain.WindowStatus, int64) error
}
type ReviewRepository interface {
	GetDefectReview(context.Context, string) (domain.DefectReview, error)
	PutDefectReview(context.Context, domain.DefectReview) error
	GetClearance(context.Context, string) (domain.RectificationClearance, error)
	PutClearance(context.Context, domain.RectificationClearance) error
}
type AuditRepository interface {
	AppendAudit(context.Context, domain.AuditEvent) error
	ListAudit(context.Context, string, domain.PageRequest) (domain.Page[domain.AuditEvent], error)
}
type OutboxRepository interface {
	Enqueue(context.Context, domain.OutboxEvent) error
	Claim(context.Context, time.Time, int) ([]domain.OutboxEvent, error)
	MarkPublished(context.Context, string, time.Time) error
	MarkFailed(context.Context, string, time.Time, string) error
	Summary(context.Context, string) (int, int, error)
}
type Store interface {
	UserRepository
	SessionRepository
	MissionRepository
	TrackWindowRepository
	ReviewRepository
	AuditRepository
	OutboxRepository
	// AssignMission atomically reserves window capacity and advances the
	// mission to window_assigned under row locks and version checks. It must
	// not leave a partial reservation if any guard fails.
	AssignMission(context.Context, string, string, string, int64, int64, time.Time) (domain.Mission, error)
	Ping(context.Context) error
}
