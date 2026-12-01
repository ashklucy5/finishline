package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Project represents a managed body of work.
type Project struct {
	id          id.UUID
	title       string
	description string

	status   Status
	priority Priority

	startDate  *time.Time
	targetDate *time.Time
	timezone   string

	createdAt time.Time
	updatedAt time.Time
	revision  int64

	deletedAt *time.Time
}

// CreateParams contains the information required to create a project.
type CreateParams struct {
	Title       string
	Description string
	Priority    Priority
	StartDate   *time.Time
	TargetDate  *time.Time
	Timezone    string
}

// UpdateParams contains mutable project details.
type UpdateParams struct {
	Title       string
	Description string
	Priority    Priority
	StartDate   *time.Time
	TargetDate  *time.Time
	Timezone    string
}

// Snapshot represents the complete persisted state of a project.
type Snapshot struct {
	ID          id.UUID
	Title       string
	Description string
	Status      Status
	Priority    Priority
	StartDate   *time.Time
	TargetDate  *time.Time
	Timezone    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Revision    int64
	DeletedAt   *time.Time
}

// NewProject creates a new project aggregate.
func NewProject(
	projectID id.UUID,
	params CreateParams,
	now time.Time,
) (*Project, error) {
	if projectID.IsZero() {
		return nil, ErrInvalidProjectID
	}

	if now.IsZero() {
		return nil, ErrInvalidProjectTimestamp
	}

	priority := params.Priority

	if priority == 0 {
		priority = DefaultPriority
	}

	title := strings.TrimSpace(params.Title)
	description := strings.TrimSpace(params.Description)
	timezone := strings.TrimSpace(params.Timezone)

	if timezone == "" {
		timezone = "UTC"
	}

	startDate := normalizeCalendarDate(params.StartDate)
	targetDate := normalizeCalendarDate(params.TargetDate)

	if err := validateDetails(
		title,
		priority,
		startDate,
		targetDate,
		timezone,
	); err != nil {
		return nil, err
	}

	timestamp := now.UTC()

	return &Project{
		id:          projectID,
		title:       title,
		description: description,
		status:      StatusPlanning,
		priority:    priority,
		startDate:   startDate,
		targetDate:  targetDate,
		timezone:    timezone,
		createdAt:   timestamp,
		updatedAt:   timestamp,
		revision:    1,
	}, nil
}

// ReconstituteProject restores an aggregate from persisted state.
func ReconstituteProject(snapshot Snapshot) (*Project, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidProjectID
	}

	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidProjectTimestamp
	}

	if snapshot.Revision < 1 {
		return nil, fmt.Errorf(
			"invalid project revision: %d",
			snapshot.Revision,
		)
	}

	title := strings.TrimSpace(snapshot.Title)
	timezone := strings.TrimSpace(snapshot.Timezone)

	startDate := normalizeCalendarDate(snapshot.StartDate)
	targetDate := normalizeCalendarDate(snapshot.TargetDate)

	if err := validateDetails(
		title,
		snapshot.Priority,
		startDate,
		targetDate,
		timezone,
	); err != nil {
		return nil, err
	}

	if !snapshot.Status.IsValid() {
		return nil, ErrInvalidProjectStatus
	}

	return &Project{
		id:          snapshot.ID,
		title:       title,
		description: strings.TrimSpace(snapshot.Description),
		status:      snapshot.Status,
		priority:    snapshot.Priority,
		startDate:   startDate,
		targetDate:  targetDate,
		timezone:    timezone,
		createdAt:   snapshot.CreatedAt.UTC(),
		updatedAt:   snapshot.UpdatedAt.UTC(),
		revision:    snapshot.Revision,
		deletedAt:   normalizeTimestamp(snapshot.DeletedAt),
	}, nil
}

// UpdateDetails changes the mutable project attributes.
func (p *Project) UpdateDetails(
	params UpdateParams,
	now time.Time,
) error {
	if p.IsArchived() {
		return ErrProjectArchived
	}

	title := strings.TrimSpace(params.Title)
	description := strings.TrimSpace(params.Description)
	timezone := strings.TrimSpace(params.Timezone)

	startDate := normalizeCalendarDate(params.StartDate)
	targetDate := normalizeCalendarDate(params.TargetDate)

	if err := validateDetails(
		title,
		params.Priority,
		startDate,
		targetDate,
		timezone,
	); err != nil {
		return err
	}

	if p.title == title &&
		p.description == description &&
		p.priority == params.Priority &&
		p.timezone == timezone &&
		equalDates(p.startDate, startDate) &&
		equalDates(p.targetDate, targetDate) {
		return nil
	}

	if err := p.touch(now); err != nil {
		return err
	}

	p.title = title
	p.description = description
	p.priority = params.Priority
	p.startDate = startDate
	p.targetDate = targetDate
	p.timezone = timezone

	return nil
}

// ChangeStatus performs a validated project lifecycle transition.
func (p *Project) ChangeStatus(
	next Status,
	now time.Time,
) error {
	if p.IsArchived() {
		return ErrProjectArchived
	}

	if !next.IsValid() {
		return ErrInvalidProjectStatus
	}

	if !CanTransition(p.status, next) {
		return fmt.Errorf(
			"%w: %s -> %s",
			ErrInvalidProjectTransition,
			p.status,
			next,
		)
	}

	if p.status == next {
		return nil
	}

	if err := p.touch(now); err != nil {
		return err
	}

	p.status = next

	return nil
}

// Archive marks the project as deleted without removing its data.
func (p *Project) Archive(now time.Time) error {
	if p.IsArchived() {
		return nil
	}

	if err := p.touch(now); err != nil {
		return err
	}

	timestamp := p.updatedAt
	p.deletedAt = &timestamp

	return nil
}

// Restore removes the project's archived state.
func (p *Project) Restore(now time.Time) error {
	if !p.IsArchived() {
		return ErrProjectNotArchived
	}

	if err := p.touch(now); err != nil {
		return err
	}

	p.deletedAt = nil

	return nil
}

// Snapshot returns a safe copy of the aggregate state.
func (p *Project) Snapshot() Snapshot {
	return Snapshot{
		ID:          p.id,
		Title:       p.title,
		Description: p.description,
		Status:      p.status,
		Priority:    p.priority,
		StartDate:   cloneTime(p.startDate),
		TargetDate:  cloneTime(p.targetDate),
		Timezone:    p.timezone,
		CreatedAt:   p.createdAt,
		UpdatedAt:   p.updatedAt,
		Revision:    p.revision,
		DeletedAt:   cloneTime(p.deletedAt),
	}
}

// Getters expose immutable project state.

func (p *Project) ID() id.UUID {
	return p.id
}

func (p *Project) Title() string {
	return p.title
}

func (p *Project) Description() string {
	return p.description
}

func (p *Project) Status() Status {
	return p.status
}

func (p *Project) Priority() Priority {
	return p.priority
}

func (p *Project) StartDate() *time.Time {
	return cloneTime(p.startDate)
}

func (p *Project) TargetDate() *time.Time {
	return cloneTime(p.targetDate)
}

func (p *Project) Timezone() string {
	return p.timezone
}

func (p *Project) CreatedAt() time.Time {
	return p.createdAt
}

func (p *Project) UpdatedAt() time.Time {
	return p.updatedAt
}

func (p *Project) Revision() int64 {
	return p.revision
}

func (p *Project) DeletedAt() *time.Time {
	return cloneTime(p.deletedAt)
}

func (p *Project) IsArchived() bool {
	return p.deletedAt != nil
}

func validateDetails(
	title string,
	priority Priority,
	startDate *time.Time,
	targetDate *time.Time,
	timezone string,
) error {
	if title == "" {
		return ErrProjectTitleRequired
	}

	if !priority.IsValid() {
		return ErrInvalidProjectPriority
	}

	if timezone == "" {
		return ErrInvalidProjectTimezone
	}

	if startDate != nil &&
		targetDate != nil &&
		targetDate.Before(*startDate) {
		return ErrInvalidProjectDateRange
	}

	return nil
}

func (p *Project) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidProjectTimestamp
	}

	timestamp := now.UTC()

	// Prevent updated_at from moving backwards if the
	// system clock changes.
	if timestamp.Before(p.updatedAt) {
		timestamp = p.updatedAt
	}

	p.updatedAt = timestamp
	p.revision++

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
