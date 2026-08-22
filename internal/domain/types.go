package domain

import "time"

type Role string

const (
	RoleInspectionPlanner Role = "inspection_planner"
	RoleTrackController   Role = "track_controller"
	RoleQualityEngineer   Role = "quality_engineer"
)

type MissionStatus string

const (
	MissionPlanned         MissionStatus = "planned"
	MissionWindowAssigned  MissionStatus = "window_assigned"
	MissionCollecting      MissionStatus = "collecting"
	MissionAnalyzed        MissionStatus = "analyzed"
	MissionDefectsReviewed MissionStatus = "defects_reviewed"
	MissionReleased        MissionStatus = "released"
	MissionCancelled       MissionStatus = "cancelled"
)

type WindowStatus string

const (
	WindowPlanned     WindowStatus = "planned"
	WindowOpen        WindowStatus = "open"
	WindowInUse       WindowStatus = "in_use"
	WindowUnderReview WindowStatus = "under_review"
	WindowClosed      WindowStatus = "closed"
)

type ReviewStatus string

const (
	ReviewPending    ReviewStatus = "pending"
	ReviewInProgress ReviewStatus = "in_progress"
	ReviewAccepted   ReviewStatus = "accepted"
	ReviewRejected   ReviewStatus = "rejected"
)

type ClearanceStatus string

const (
	ClearancePending  ClearanceStatus = "pending"
	ClearanceApproved ClearanceStatus = "approved"
	ClearanceRejected ClearanceStatus = "rejected"
)

type Tenant struct {
	ID        string
	Name      string
	Active    bool
	CreatedAt time.Time
}
type User struct {
	ID            string
	TenantID      string
	Email         string
	PasswordHash  []byte
	Role          Role
	Active        bool
	CreatedAt     time.Time
	DeactivatedAt *time.Time
}
type Session struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}
type Mission struct {
	ID              string
	TenantID        string
	Reference       string
	StartMarker     string
	EndMarker       string
	RequiredMinutes int64
	SegmentCount    int
	Status          MissionStatus
	WindowID        *string
	IdempotencyKey  string
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
type TrackWindow struct {
	ID              string
	TenantID        string
	WindowCode      string
	StartMarker     string
	EndMarker       string
	StartsAt        time.Time
	EndsAt          time.Time
	CapacityMinutes int64
	ReservedMinutes int64
	Status          WindowStatus
	Version         int64
	CreatedAt       time.Time
}
type DefectReview struct {
	ID          string
	MissionID   string
	Status      ReviewStatus
	EvidenceRef string
	ReviewedBy  *string
	UpdatedAt   time.Time
}
type RectificationClearance struct {
	ID         string
	MissionID  string
	Status     ClearanceStatus
	EngineerID *string
	Notes      string
	CheckedAt  *time.Time
}
type MeasurementEvent struct {
	ID         string
	MissionID  string
	Kind       string
	ActorID    string
	OccurredAt time.Time
	Metadata   map[string]string
}
type AuditEvent struct {
	ID         string
	TenantID   string
	ActorID    string
	ObjectType string
	ObjectID   string
	Action     string
	Result     string
	RequestID  string
	OccurredAt time.Time
}
type OutboxEvent struct {
	ID          string
	TenantID    string
	Topic       string
	AggregateID string
	Payload     []byte
	Attempts    int
	AvailableAt time.Time
	ClaimedAt   *time.Time
	PublishedAt *time.Time
	LastError   string
}
type OperationsSummary struct {
	TenantID       string
	Planned        int
	WindowAssigned int
	Collecting     int
	AwaitingReview int
	Released       int
	Held           int
	PendingOutbox  int
	FailedOutbox   int
}
