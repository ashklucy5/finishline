package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Goal represents a desired measurable outcome within a life area.
type Goal struct {
	id              id.UUID
	areaID          id.UUID
	title           string
	outcome         string
	successCriteria string
	targetDate      *time.Time
	status          Status
	priority        Priority
	createdAt       time.Time
	updatedAt       time.Time
	revision        int64
	deletedAt       *time.Time
}

type CreateParams struct {
	AreaID          id.UUID
	Title           string
	Outcome         string
	SuccessCriteria string
	TargetDate      *time.Time
	Priority        Priority
}

type UpdateParams struct {
	AreaID          id.UUID
	Title           string
	Outcome         string
	SuccessCriteria string
	TargetDate      *time.Time
	Priority        Priority
}

type Snapshot struct {
	ID              id.UUID
	AreaID          id.UUID
	Title           string
	Outcome         string
	SuccessCriteria string
	TargetDate      *time.Time
	Status          Status
	Priority        Priority
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Revision        int64
	DeletedAt       *time.Time
}

// NewGoal creates a new goal in draft status.
func NewGoal(
	goalID id.UUID,
	params CreateParams,
	now time.Time,
) (*Goal, error) {
	if goalID.IsZero() {
		return nil, ErrInvalidGoalID
	}

	if now.IsZero() {
		return nil, ErrInvalidGoalTimestamp
	}

	priority := params.Priority
	if priority == 0 {
		priority = DefaultPriority
	}

	title := strings.TrimSpace(params.Title)
	outcome := strings.TrimSpace(params.Outcome)
	successCriteria := strings.TrimSpace(params.SuccessCriteria)
	targetDate := normalizeCalendarDate(params.TargetDate)

	if err := validateDetails(
		params.AreaID,
		title,
		priority,
		targetDate,
	); err != nil {
		return nil, err
	}

	timestamp := now.UTC()

	return &Goal{
		id:              goalID,
		areaID:          params.AreaID,
		title:           title,
		outcome:         outcome,
		successCriteria: successCriteria,
		targetDate:      targetDate,
		status:          StatusDraft,
		priority:        priority,
		createdAt:       timestamp,
		updatedAt:       timestamp,
		revision:        1,
	}, nil
}

// ReconstituteGoal restores an aggregate from persisted state.
func ReconstituteGoal(snapshot Snapshot) (*Goal, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidGoalID
	}

	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidGoalTimestamp
	}

	if snapshot.Revision < 1 {
		return nil, fmt.Errorf(
			"%w: %d",
			ErrInvalidGoalRevision,
			snapshot.Revision,
		)
	}

	targetDate := normalizeCalendarDate(snapshot.TargetDate)

	if err := validateDetails(
		snapshot.AreaID,
		strings.TrimSpace(snapshot.Title),
		snapshot.Priority,
		targetDate,
	); err != nil {
		return nil, err
	}

	if !snapshot.Status.IsValid() {
		return nil, ErrInvalidGoalStatus
	}

	deletedAt := normalizeTimestamp(snapshot.DeletedAt)

	if deletedAt != nil &&
		(deletedAt.IsZero() ||
			deletedAt.Before(snapshot.CreatedAt)) {
		return nil, ErrInvalidGoalTimestamp
	}

	return &Goal{
		id:              snapshot.ID,
		areaID:          snapshot.AreaID,
		title:           strings.TrimSpace(snapshot.Title),
		outcome:         strings.TrimSpace(snapshot.Outcome),
		successCriteria: strings.TrimSpace(snapshot.SuccessCriteria),
		targetDate:      targetDate,
		status:          snapshot.Status,
		priority:        snapshot.Priority,
		createdAt:       snapshot.CreatedAt.UTC(),
		updatedAt:       snapshot.UpdatedAt.UTC(),
		revision:        snapshot.Revision,
		deletedAt:       deletedAt,
	}, nil
}

// UpdateDetails changes the mutable goal attributes.
func (g *Goal) UpdateDetails(
	params UpdateParams,
	now time.Time,
) error {
	if g.IsArchived() {
		return ErrGoalArchived
	}

	title := strings.TrimSpace(params.Title)
	outcome := strings.TrimSpace(params.Outcome)
	successCriteria := strings.TrimSpace(params.SuccessCriteria)
	targetDate := normalizeCalendarDate(params.TargetDate)

	if err := validateDetails(
		params.AreaID,
		title,
		params.Priority,
		targetDate,
	); err != nil {
		return err
	}

	if g.areaID == params.AreaID &&
		g.title == title &&
		g.outcome == outcome &&
		g.successCriteria == successCriteria &&
		g.priority == params.Priority &&
		equalDates(g.targetDate, targetDate) {
		return nil
	}

	if err := g.touch(now); err != nil {
		return err
	}

	g.areaID = params.AreaID
	g.title = title
	g.outcome = outcome
	g.successCriteria = successCriteria
	g.targetDate = targetDate
	g.priority = params.Priority

	return nil
}

// ChangeStatus performs a validated goal lifecycle transition.
func (g *Goal) ChangeStatus(
	next Status,
	now time.Time,
) error {
	if g.IsArchived() {
		return ErrGoalArchived
	}

	if !next.IsValid() {
		return ErrInvalidGoalStatus
	}

	if !CanTransition(g.status, next) {
		return fmt.Errorf(
			"%w: %s -> %s",
			ErrInvalidGoalTransition,
			g.status,
			next,
		)
	}

	if g.status == next {
		return nil
	}

	if err := g.touch(now); err != nil {
		return err
	}

	g.status = next
	return nil
}

// Archive soft-deletes the goal without removing its data.
func (g *Goal) Archive(now time.Time) error {
	if g.IsArchived() {
		return nil
	}

	if err := g.touch(now); err != nil {
		return err
	}

	timestamp := g.updatedAt
	g.deletedAt = &timestamp

	return nil
}

// Restore removes the goal's archived state.
func (g *Goal) Restore(now time.Time) error {
	if !g.IsArchived() {
		return ErrGoalNotArchived
	}

	if err := g.touch(now); err != nil {
		return err
	}

	g.deletedAt = nil
	return nil
}

// Snapshot returns a safe copy of the aggregate state.
func (g *Goal) Snapshot() Snapshot {
	return Snapshot{
		ID:              g.id,
		AreaID:          g.areaID,
		Title:           g.title,
		Outcome:         g.outcome,
		SuccessCriteria: g.successCriteria,
		TargetDate:      cloneTime(g.targetDate),
		Status:          g.status,
		Priority:        g.priority,
		CreatedAt:       g.createdAt,
		UpdatedAt:       g.updatedAt,
		Revision:        g.revision,
		DeletedAt:       cloneTime(g.deletedAt),
	}
}

// Getters expose immutable goal state.
func (g *Goal) ID() id.UUID {
	return g.id
}

func (g *Goal) AreaID() id.UUID {
	return g.areaID
}

func (g *Goal) Title() string {
	return g.title
}

func (g *Goal) Outcome() string {
	return g.outcome
}

func (g *Goal) SuccessCriteria() string {
	return g.successCriteria
}

func (g *Goal) TargetDate() *time.Time {
	return cloneTime(g.targetDate)
}

func (g *Goal) Status() Status {
	return g.status
}

func (g *Goal) Priority() Priority {
	return g.priority
}

func (g *Goal) CreatedAt() time.Time {
	return g.createdAt
}

func (g *Goal) UpdatedAt() time.Time {
	return g.updatedAt
}

func (g *Goal) Revision() int64 {
	return g.revision
}

func (g *Goal) DeletedAt() *time.Time {
	return cloneTime(g.deletedAt)
}

func (g *Goal) IsArchived() bool {
	return g.deletedAt != nil
}

func validateDetails(
	areaID id.UUID,
	title string,
	priority Priority,
	targetDate *time.Time,
) error {
	if areaID.IsZero() {
		return ErrInvalidGoalAreaID
	}

	if title == "" {
		return ErrGoalTitleRequired
	}

	if !priority.IsValid() {
		return ErrInvalidGoalPriority
	}

	if targetDate != nil && targetDate.IsZero() {
		return ErrInvalidGoalTargetDate
	}

	return nil
}

func (g *Goal) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidGoalTimestamp
	}

	timestamp := now.UTC()

	// Prevent updated_at from moving backwards if the system clock changes.
	if timestamp.Before(g.updatedAt) {
		timestamp = g.updatedAt
	}

	g.updatedAt = timestamp
	g.revision++

	return nil
}

func normalizeCalendarDate(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}

	year, month, day := value.Date()

	normalized := time.Date(
		year,
		month,
		day,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	return &normalized
}

func normalizeTimestamp(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}

	normalized := value.UTC()
	return &normalized
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}

func equalDates(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return a.Equal(*b)
}
