package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Milestone represents a checkpoint within a Project.
type Milestone struct {
	id          id.UUID
	projectID   id.UUID
	title       string
	description string
	targetAt    *time.Time
	sequence    int
	status      MilestoneStatus
	createdAt   time.Time
	updatedAt   time.Time
	revision    int64
	deletedAt   *time.Time
}

// MilestoneCreateParams contains the information required
// to create a milestone.
type MilestoneCreateParams struct {
	ProjectID   id.UUID
	Title       string
	Description string
	TargetAt    *time.Time
	Sequence    int
}

// MilestoneUpdateParams contains mutable milestone details.
type MilestoneUpdateParams struct {
	Title       string
	Description string
	TargetAt    *time.Time
	Sequence    int
}

// MilestoneSnapshot represents the complete persisted state.
type MilestoneSnapshot struct {
	ID          id.UUID
	ProjectID   id.UUID
	Title       string
	Description string
	TargetAt    *time.Time
	Sequence    int
	Status      MilestoneStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Revision    int64
	DeletedAt   *time.Time
}

// NewMilestone creates a new milestone.
func NewMilestone(
	milestoneID id.UUID,
	params MilestoneCreateParams,
	now time.Time,
) (*Milestone, error) {
	if milestoneID.IsZero() {
		return nil, ErrInvalidMilestoneID
	}
	if params.ProjectID.IsZero() {
		return nil, ErrInvalidMilestoneProjectID
	}
	if now.IsZero() {
		return nil, ErrInvalidMilestoneTimestamp
	}

	title := strings.TrimSpace(params.Title)
	if title == "" {
		return nil, ErrMilestoneTitleRequired
	}

	timestamp := now.UTC()

	return &Milestone{
		id:          milestoneID,
		projectID:   params.ProjectID,
		title:       title,
		description: strings.TrimSpace(params.Description),
		targetAt:    normalizeTimestamp(params.TargetAt),
		sequence:    params.Sequence,
		status:      MilestoneStatusPlanned,
		createdAt:   timestamp,
		updatedAt:   timestamp,
		revision:    1,
	}, nil
}

// ReconstituteMilestone restores a milestone from persisted state.
func ReconstituteMilestone(
	snapshot MilestoneSnapshot,
) (*Milestone, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidMilestoneID
	}
	if snapshot.ProjectID.IsZero() {
		return nil, ErrInvalidMilestoneProjectID
	}
	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidMilestoneTimestamp
	}
	if snapshot.Revision < 1 {
		return nil, fmt.Errorf(
			"invalid milestone revision: %d",
			snapshot.Revision,
		)
	}

	title := strings.TrimSpace(snapshot.Title)
	if title == "" {
		return nil, ErrMilestoneTitleRequired
	}
	if !snapshot.Status.IsValid() {
		return nil, ErrInvalidMilestoneStatus
	}

	return &Milestone{
		id:          snapshot.ID,
		projectID:   snapshot.ProjectID,
		title:       title,
		description: strings.TrimSpace(snapshot.Description),
		targetAt:    normalizeTimestamp(snapshot.TargetAt),
		sequence:    snapshot.Sequence,
		status:      snapshot.Status,
		createdAt:   snapshot.CreatedAt.UTC(),
		updatedAt:   snapshot.UpdatedAt.UTC(),
		revision:    snapshot.Revision,
		deletedAt:   normalizeTimestamp(snapshot.DeletedAt),
	}, nil
}

// UpdateDetails updates milestone information.
func (m *Milestone) UpdateDetails(
	params MilestoneUpdateParams,
	now time.Time,
) error {
	if m.IsArchived() {
		return ErrMilestoneArchived
	}

	title := strings.TrimSpace(params.Title)
	description := strings.TrimSpace(params.Description)
	targetAt := normalizeTimestamp(params.TargetAt)

	if title == "" {
		return ErrMilestoneTitleRequired
	}

	if m.title == title &&
		m.description == description &&
		equalDates(m.targetAt, targetAt) &&
		m.sequence == params.Sequence {
		return nil
	}

	if err := m.touch(now); err != nil {
		return err
	}

	m.title = title
	m.description = description
	m.targetAt = targetAt
	m.sequence = params.Sequence

	return nil
}

// ChangeStatus performs a validated milestone status transition.
func (m *Milestone) ChangeStatus(
	next MilestoneStatus,
	now time.Time,
) error {
	if m.IsArchived() {
		return ErrMilestoneArchived
	}
	if !next.IsValid() {
		return ErrInvalidMilestoneStatus
	}
	if !CanTransitionMilestone(m.status, next) {
		return fmt.Errorf(
			"%w: %s -> %s",
			ErrInvalidMilestoneTransition,
			m.status,
			next,
		)
	}
	if m.status == next {
		return nil
	}

	if err := m.touch(now); err != nil {
		return err
	}

	m.status = next
	return nil
}

// Archive soft-deletes the milestone.
func (m *Milestone) Archive(now time.Time) error {
	if m.IsArchived() {
		return nil
	}

	if err := m.touch(now); err != nil {
		return err
	}

	timestamp := m.updatedAt
	m.deletedAt = &timestamp
	return nil
}

// Restore restores an archived milestone.
func (m *Milestone) Restore(now time.Time) error {
	if !m.IsArchived() {
		return ErrMilestoneNotArchived
	}

	if err := m.touch(now); err != nil {
		return err
	}

	m.deletedAt = nil
	return nil
}

// Snapshot returns a safe copy of milestone state.
func (m *Milestone) Snapshot() MilestoneSnapshot {
	return MilestoneSnapshot{
		ID:          m.id,
		ProjectID:   m.projectID,
		Title:       m.title,
		Description: m.description,
		TargetAt:    cloneTime(m.targetAt),
		Sequence:    m.sequence,
		Status:      m.status,
		CreatedAt:   m.createdAt,
		UpdatedAt:   m.updatedAt,
		Revision:    m.revision,
		DeletedAt:   cloneTime(m.deletedAt),
	}
}

func (m *Milestone) ID() id.UUID {
	return m.id
}

func (m *Milestone) ProjectID() id.UUID {
	return m.projectID
}

func (m *Milestone) Title() string {
	return m.title
}

func (m *Milestone) Description() string {
	return m.description
}

func (m *Milestone) TargetAt() *time.Time {
	return cloneTime(m.targetAt)
}

func (m *Milestone) Sequence() int {
	return m.sequence
}

func (m *Milestone) Status() MilestoneStatus {
	return m.status
}

func (m *Milestone) CreatedAt() time.Time {
	return m.createdAt
}

func (m *Milestone) UpdatedAt() time.Time {
	return m.updatedAt
}

func (m *Milestone) Revision() int64 {
	return m.revision
}

func (m *Milestone) DeletedAt() *time.Time {
	return cloneTime(m.deletedAt)
}

func (m *Milestone) IsArchived() bool {
	return m.deletedAt != nil
}

func (m *Milestone) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidMilestoneTimestamp
	}

	timestamp := now.UTC()
	if timestamp.Before(m.updatedAt) {
		timestamp = m.updatedAt
	}

	m.updatedAt = timestamp
	m.revision++
	return nil
}
