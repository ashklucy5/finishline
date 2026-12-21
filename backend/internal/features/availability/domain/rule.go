package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	calendarDateLayout = "2006-01-02"
	localClockLayout   = "15:04"
)

// AvailabilityRule is a recurring local-time working window.
//
// Effective dates are inclusive local calendar dates in TimeZone.
// StartTime and EndTime form a same-day, half-open interval [start, end).
// Overnight availability uses separate rules on the affected weekdays.
type AvailabilityRule struct {
	id             id.UUID
	weekday        time.Weekday
	startTime      string
	endTime        string
	timeZone       string
	effectiveFrom  string
	effectiveUntil *string
	createdAt      time.Time
	updatedAt      time.Time
	revision       int64
	deletedAt      *time.Time
}

type AvailabilityRuleParams struct {
	Weekday        time.Weekday
	StartTime      string
	EndTime        string
	TimeZone       string
	EffectiveFrom  string
	EffectiveUntil *string
}

// Snapshot is the persistence-neutral representation of a rule.
type Snapshot struct {
	ID             id.UUID
	Weekday        time.Weekday
	StartTime      string
	EndTime        string
	TimeZone       string
	EffectiveFrom  string
	EffectiveUntil *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Revision       int64
	DeletedAt      *time.Time
}

// NewAvailabilityRule validates a rule definition without persistence metadata.
func NewAvailabilityRule(
	params AvailabilityRuleParams,
) (*AvailabilityRule, error) {
	rule := &AvailabilityRule{
		weekday:        params.Weekday,
		startTime:      strings.TrimSpace(params.StartTime),
		endTime:        strings.TrimSpace(params.EndTime),
		timeZone:       strings.TrimSpace(params.TimeZone),
		effectiveFrom:  strings.TrimSpace(params.EffectiveFrom),
		effectiveUntil: normalizedOptionalDate(params.EffectiveUntil),
	}

	if err := rule.Validate(); err != nil {
		return nil, err
	}

	return rule, nil
}

// NewPersistedAvailabilityRule creates a new rule with revision 1.
func NewPersistedAvailabilityRule(
	ruleID id.UUID,
	params AvailabilityRuleParams,
	now time.Time,
) (*AvailabilityRule, error) {
	if ruleID.IsZero() {
		return nil, ErrInvalidAvailabilityRuleID
	}
	if now.IsZero() {
		return nil, ErrInvalidAvailabilityTimestamp
	}

	rule, err := NewAvailabilityRule(params)
	if err != nil {
		return nil, err
	}

	timestamp := now.UTC()

	rule.id = ruleID
	rule.createdAt = timestamp
	rule.updatedAt = timestamp
	rule.revision = 1

	return rule, nil
}

// ReconstituteAvailabilityRule restores a rule from persisted state.
func ReconstituteAvailabilityRule(
	snapshot Snapshot,
) (*AvailabilityRule, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidAvailabilityRuleID
	}

	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidAvailabilityTimestamp
	}

	if snapshot.Revision < 1 {
		return nil, fmt.Errorf(
			"%w: %d",
			ErrInvalidAvailabilityRevision,
			snapshot.Revision,
		)
	}

	rule, err := NewAvailabilityRule(AvailabilityRuleParams{
		Weekday:        snapshot.Weekday,
		StartTime:      snapshot.StartTime,
		EndTime:        snapshot.EndTime,
		TimeZone:       snapshot.TimeZone,
		EffectiveFrom:  snapshot.EffectiveFrom,
		EffectiveUntil: snapshot.EffectiveUntil,
	})
	if err != nil {
		return nil, err
	}

	deletedAt := cloneTime(snapshot.DeletedAt)

	if deletedAt != nil &&
		(deletedAt.Before(snapshot.CreatedAt) ||
			deletedAt.After(snapshot.UpdatedAt)) {
		return nil, ErrInvalidAvailabilityTimestamp
	}

	rule.id = snapshot.ID
	rule.createdAt = snapshot.CreatedAt.UTC()
	rule.updatedAt = snapshot.UpdatedAt.UTC()
	rule.revision = snapshot.Revision
	rule.deletedAt = deletedAt

	return rule, nil
}

// Validate checks the recurring local-time window and effective-date range.
func (r *AvailabilityRule) Validate() error {
	if r == nil {
		return fmt.Errorf("availability rule is required")
	}

	if r.weekday < time.Sunday ||
		r.weekday > time.Saturday {
		return ErrInvalidAvailabilityWeekday
	}

	start, err := parseLocalClock(r.startTime)
	if err != nil {
		return fmt.Errorf("start time: %w", err)
	}

	end, err := parseLocalClock(r.endTime)
	if err != nil {
		return fmt.Errorf("end time: %w", err)
	}

	if !end.After(start) {
		return ErrInvalidAvailabilityWindow
	}

	if r.timeZone == "" || r.timeZone == "Local" {
		return fmt.Errorf(
			"%w: an explicit IANA time zone is required",
			ErrInvalidAvailabilityTimeZone,
		)
	}

	if _, err := time.LoadLocation(r.timeZone); err != nil {
		return fmt.Errorf(
			"%w: %s",
			ErrInvalidAvailabilityTimeZone,
			r.timeZone,
		)
	}

	from, err := parseCalendarDate(r.effectiveFrom)
	if err != nil {
		return fmt.Errorf("effective from: %w", err)
	}

	if r.effectiveUntil != nil {
		until, err := parseCalendarDate(*r.effectiveUntil)
		if err != nil {
			return fmt.Errorf("effective until: %w", err)
		}

		if until.Before(from) {
			return ErrInvalidAvailabilityDateRange
		}
	}

	return nil
}

// AppliesOn reports whether this rule applies to a local calendar date.
func (r *AvailabilityRule) AppliesOn(
	localDate string,
) (bool, error) {
	if err := r.Validate(); err != nil {
		return false, err
	}

	date, err := parseCalendarDate(localDate)
	if err != nil {
		return false, err
	}

	if date.Weekday() != r.weekday {
		return false, nil
	}

	from, _ := parseCalendarDate(r.effectiveFrom)

	if date.Before(from) {
		return false, nil
	}

	if r.effectiveUntil != nil {
		until, _ := parseCalendarDate(*r.effectiveUntil)

		if date.After(until) {
			return false, nil
		}
	}

	return true, nil
}

// UpdateDetails changes the rule and increments its revision only when needed.
func (r *AvailabilityRule) UpdateDetails(
	params AvailabilityRuleParams,
	now time.Time,
) error {
	if r.IsArchived() {
		return ErrAvailabilityRuleArchived
	}

	candidate, err := NewAvailabilityRule(params)
	if err != nil {
		return err
	}

	if r.weekday == candidate.weekday &&
		r.startTime == candidate.startTime &&
		r.endTime == candidate.endTime &&
		r.timeZone == candidate.timeZone &&
		r.effectiveFrom == candidate.effectiveFrom &&
		equalStrings(r.effectiveUntil, candidate.effectiveUntil) {
		return nil
	}

	if err := r.touch(now); err != nil {
		return err
	}

	r.weekday = candidate.weekday
	r.startTime = candidate.startTime
	r.endTime = candidate.endTime
	r.timeZone = candidate.timeZone
	r.effectiveFrom = candidate.effectiveFrom
	r.effectiveUntil = cloneString(candidate.effectiveUntil)

	return nil
}

// Archive soft-deletes the rule without removing its history.
func (r *AvailabilityRule) Archive(now time.Time) error {
	if r.IsArchived() {
		return nil
	}

	if err := r.touch(now); err != nil {
		return err
	}

	timestamp := r.updatedAt
	r.deletedAt = &timestamp

	return nil
}

// Restore makes an archived rule active again.
func (r *AvailabilityRule) Restore(now time.Time) error {
	if !r.IsArchived() {
		return ErrAvailabilityRuleNotArchived
	}

	if err := r.touch(now); err != nil {
		return err
	}

	r.deletedAt = nil
	return nil
}

// Snapshot returns an independent copy of the rule state.
func (r *AvailabilityRule) Snapshot() Snapshot {
	if r == nil {
		return Snapshot{}
	}

	return Snapshot{
		ID:             r.id,
		Weekday:        r.weekday,
		StartTime:      r.startTime,
		EndTime:        r.endTime,
		TimeZone:       r.timeZone,
		EffectiveFrom:  r.effectiveFrom,
		EffectiveUntil: cloneString(r.effectiveUntil),
		CreatedAt:      r.createdAt,
		UpdatedAt:      r.updatedAt,
		Revision:       r.revision,
		DeletedAt:      cloneTime(r.deletedAt),
	}
}

func (r *AvailabilityRule) ID() id.UUID {
	if r == nil {
		return id.UUID{}
	}
	return r.id
}

func (r *AvailabilityRule) Weekday() time.Weekday {
	if r == nil {
		return time.Sunday
	}
	return r.weekday
}

func (r *AvailabilityRule) StartTime() string {
	if r == nil {
		return ""
	}
	return r.startTime
}

func (r *AvailabilityRule) EndTime() string {
	if r == nil {
		return ""
	}
	return r.endTime
}

func (r *AvailabilityRule) TimeZone() string {
	if r == nil {
		return ""
	}
	return r.timeZone
}

func (r *AvailabilityRule) EffectiveFrom() string {
	if r == nil {
		return ""
	}
	return r.effectiveFrom
}

func (r *AvailabilityRule) EffectiveUntil() *string {
	if r == nil {
		return nil
	}
	return cloneString(r.effectiveUntil)
}

func (r *AvailabilityRule) CreatedAt() time.Time {
	if r == nil {
		return time.Time{}
	}
	return r.createdAt
}

func (r *AvailabilityRule) UpdatedAt() time.Time {
	if r == nil {
		return time.Time{}
	}
	return r.updatedAt
}

func (r *AvailabilityRule) Revision() int64 {
	if r == nil {
		return 0
	}
	return r.revision
}

func (r *AvailabilityRule) DeletedAt() *time.Time {
	if r == nil {
		return nil
	}
	return cloneTime(r.deletedAt)
}

func (r *AvailabilityRule) IsArchived() bool {
	return r != nil && r.deletedAt != nil
}

func (r *AvailabilityRule) Clone() *AvailabilityRule {
	if r == nil {
		return nil
	}

	return &AvailabilityRule{
		id:             r.id,
		weekday:        r.weekday,
		startTime:      r.startTime,
		endTime:        r.endTime,
		timeZone:       r.timeZone,
		effectiveFrom:  r.effectiveFrom,
		effectiveUntil: cloneString(r.effectiveUntil),
		createdAt:      r.createdAt,
		updatedAt:      r.updatedAt,
		revision:       r.revision,
		deletedAt:      cloneTime(r.deletedAt),
	}
}

func (r *AvailabilityRule) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidAvailabilityTimestamp
	}

	timestamp := now.UTC()

	if timestamp.Before(r.updatedAt) {
		timestamp = r.updatedAt
	}

	r.updatedAt = timestamp
	r.revision++

	return nil
}

func parseLocalClock(value string) (time.Time, error) {
	parsed, err := time.Parse(localClockLayout, value)

	if err != nil || parsed.Format(localClockLayout) != value {
		return time.Time{}, ErrInvalidAvailabilityTime
	}

	return parsed, nil
}

func parseCalendarDate(value string) (time.Time, error) {
	parsed, err := time.Parse(calendarDateLayout, value)

	if err != nil || parsed.Format(calendarDateLayout) != value {
		return time.Time{}, ErrInvalidAvailabilityDate
	}

	return parsed.UTC(), nil
}

func normalizedOptionalDate(value *string) *string {
	if value == nil {
		return nil
	}

	normalized := strings.TrimSpace(*value)
	return &normalized
}

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}

func equalStrings(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}

	return *left == *right
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}

	copied := value.UTC()
	return &copied
}
