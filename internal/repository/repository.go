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

// DeactivateUserAndRevokeSessions atomically marks the target user inactive and revokes
// every active session for that user. Either both writes persist together or neither does,
// so a failure while persisting the session revocation leaves the user active (active=true,
// deactivated_at nil) and its existing sessions unrevoked.
type DeactivationRepository interface {
	DeactivateUserAndRevokeSessions(context.Context, string, time.Time) error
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
type AssignmentRepository interface {
	AssignMission(context.Context, string, string, string, int64, int64, time.Time) (domain.Mission, error)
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
	DeactivationRepository
	MissionRepository
	TrackWindowRepository
	AssignmentRepository
	ReviewRepository
	AuditRepository
	OutboxRepository
	Ping(context.Context) error
}
