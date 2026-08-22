package domain

import "time"

func (s MissionStatus) CanTransition(next MissionStatus) bool {
	allowed := map[MissionStatus]map[MissionStatus]bool{
		MissionPlanned:         {MissionWindowAssigned: true, MissionCancelled: true},
		MissionWindowAssigned:  {MissionCollecting: true, MissionCancelled: true},
		MissionCollecting:      {MissionAnalyzed: true, MissionCancelled: true},
		MissionAnalyzed:        {MissionDefectsReviewed: true, MissionCancelled: true},
		MissionDefectsReviewed: {MissionReleased: true},
		MissionReleased:        {},
		MissionCancelled:       {},
	}
	return allowed[s][next]
}

func (s Mission) CanTransition(next MissionStatus) bool { return s.Status.CanTransition(next) }

func (s WindowStatus) CanTransition(next WindowStatus) bool {
	return map[WindowStatus]map[WindowStatus]bool{WindowPlanned: {WindowOpen: true}, WindowOpen: {WindowInUse: true, WindowClosed: true}, WindowInUse: {WindowUnderReview: true, WindowClosed: true}, WindowUnderReview: {WindowClosed: true}, WindowClosed: {}}[s][next]
}
func (s ReviewStatus) CanTransition(next ReviewStatus) bool {
	return map[ReviewStatus]map[ReviewStatus]bool{ReviewPending: {ReviewInProgress: true, ReviewRejected: true}, ReviewInProgress: {ReviewAccepted: true, ReviewRejected: true}, ReviewRejected: {ReviewInProgress: true}, ReviewAccepted: {}}[s][next]
}
func (s ClearanceStatus) CanTransition(next ClearanceStatus) bool {
	return map[ClearanceStatus]map[ClearanceStatus]bool{ClearancePending: {ClearanceApproved: true, ClearanceRejected: true}, ClearanceRejected: {ClearancePending: true}, ClearanceApproved: {}}[s][next]
}

func ValidateMission(s Mission) error {
	if s.TenantID == "" || s.Reference == "" || s.StartMarker == "" || s.EndMarker == "" || s.RequiredMinutes <= 0 || s.SegmentCount <= 0 {
		return ErrInvalid
	}
	if s.StartMarker == s.EndMarker {
		return ErrInvalid
	}
	return nil
}
func ValidateWindow(l TrackWindow, now time.Time) error {
	if l.TenantID == "" || l.WindowCode == "" || l.StartMarker == "" || l.EndMarker == "" || l.CapacityMinutes <= 0 || !l.StartsAt.After(now) || !l.EndsAt.After(l.StartsAt) {
		return ErrInvalid
	}
	return nil
}
func ValidateCapacity(l TrackWindow, requiredMinutes int64) error {
	if requiredMinutes <= 0 || l.ReservedMinutes < 0 || l.ReservedMinutes+requiredMinutes > l.CapacityMinutes {
		return ErrCapacity
	}
	return nil
}
func ReviewAllowsRelease(c DefectReview) bool              { return c.Status == ReviewAccepted }
func ClearanceAllowsRelease(s RectificationClearance) bool { return s.Status == ClearanceApproved }
func IsSessionActive(s Session, now time.Time) error {
	if s.RevokedAt != nil {
		return ErrRevoked
	}
	if !now.Before(s.ExpiresAt) {
		return ErrExpired
	}
	return nil
}
