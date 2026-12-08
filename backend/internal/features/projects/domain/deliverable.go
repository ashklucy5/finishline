package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Deliverable represents a verifiable output produced by a Project.
type Deliverable struct {
	id                 id.UUID
	projectID          id.UUID
	milestoneID        *id.UUID
	title              string
	acceptanceCriteria string
	status             DeliverableStatus
	createdAt          time.Time
	updatedAt          time.Time
	revision           int64
	deletedAt          *time.Time
}

// DeliverableCreateParams contains the information required
// to create a deliverable.
type DeliverableCreateParams struct {
	ProjectID          id.UUID
	MilestoneID        *id.UUID
	Title              string
	AcceptanceCriteria string
}

// DeliverableUpdateParams contains mutable deliverable details.
type DeliverableUpdateParams struct {
	MilestoneID        *id.UUID
	Title              string
	AcceptanceCriteria string
}

// DeliverableSnapshot represents complete persisted state.
type DeliverableSnapshot struct {
	ID                 id.UUID
	ProjectID          id.UUID
	MilestoneID        *id.UUID
	Title              string
	AcceptanceCriteria string
	Status             DeliverableStatus
	CreatedAt          time.Time
	UpdatedAt          time.Time
	Revision           int64
	DeletedAt          *time.Time
}

// NewDeliverable creates a new deliverable.
func NewDeliverable(
	deliverableID id.UUID,
	params DeliverableCreateParams,
	now time.Time,
) (*Deliverable, error) {
	if deliverableID.IsZero() {
		return nil, ErrInvalidDeliverableID
	}
	if params.ProjectID.IsZero() {
		return nil, ErrInvalidDeliverableProjectID
	}
	if now.IsZero() {
		return nil, ErrInvalidDeliverableTimestamp
	}

	title := strings.TrimSpace(params.Title)
	if title == "" {
		return nil, ErrDeliverableTitleRequired
	}

	if err := validateDeliverableMilestoneID(params.MilestoneID); err != nil {
		return nil, err
	}

	timestamp := now.UTC()

	return &Deliverable{
		id:                 deliverableID,
		projectID:          params.ProjectID,
		milestoneID:        cloneUUID(params.MilestoneID),
		title:              title,
		acceptanceCriteria: strings.TrimSpace(params.AcceptanceCriteria),
		status:             DeliverableStatusPlanned,
		createdAt:          timestamp,
		updatedAt:          timestamp,
		revision:           1,
	}, nil
}

// ReconstituteDeliverable restores a deliverable from persisted state.
func ReconstituteDeliverable(
	snapshot DeliverableSnapshot,
) (*Deliverable, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidDeliverableID
	}
	if snapshot.ProjectID.IsZero() {
		return nil, ErrInvalidDeliverableProjectID
	}
	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidDeliverableTimestamp
	}
	if snapshot.Revision < 1 {
		return nil, fmt.Errorf(
			"invalid deliverable revision: %d",
			snapshot.Revision,
		)
	}

	title := strings.TrimSpace(snapshot.Title)
	if title == "" {
		return nil, ErrDeliverableTitleRequired
	}
	if !snapshot.Status.IsValid() {
		return nil, ErrInvalidDeliverableStatus
	}
	if err := validateDeliverableMilestoneID(snapshot.MilestoneID); err != nil {
		return nil, err
	}

	return &Deliverable{
		id:                 snapshot.ID,
		projectID:          snapshot.ProjectID,
		milestoneID:        cloneUUID(snapshot.MilestoneID),
		title:              title,
		acceptanceCriteria: strings.TrimSpace(snapshot.AcceptanceCriteria),
		status:             snapshot.Status,
		createdAt:          snapshot.CreatedAt.UTC(),
		updatedAt:          snapshot.UpdatedAt.UTC(),
		revision:           snapshot.Revision,
		deletedAt:          normalizeTimestamp(snapshot.DeletedAt),
	}, nil
}

// UpdateDetails changes the deliverable's mutable information.
func (d *Deliverable) UpdateDetails(
	params DeliverableUpdateParams,
	now time.Time,
) error {
	if d.IsArchived() {
		return ErrDeliverableArchived
	}

	title := strings.TrimSpace(params.Title)
	criteria := strings.TrimSpace(params.AcceptanceCriteria)

	if title == "" {
		return ErrDeliverableTitleRequired
	}
	if err := validateDeliverableMilestoneID(params.MilestoneID); err != nil {
		return err
	}

	if d.title == title &&
		d.acceptanceCriteria == criteria &&
		equalUUIDPointers(d.milestoneID, params.MilestoneID) {
		return nil
	}

	if err := d.touch(now); err != nil {
		return err
	}

	d.title = title
	d.acceptanceCriteria = criteria
	d.milestoneID = cloneUUID(params.MilestoneID)

	return nil
}

// ChangeStatus performs a validated deliverable status transition.
// Acceptance is always an explicit operation by the user.
func (d *Deliverable) ChangeStatus(
	next DeliverableStatus,
	now time.Time,
) error {
	if d.IsArchived() {
		return ErrDeliverableArchived
	}
	if !next.IsValid() {
		return ErrInvalidDeliverableStatus
	}
	if !CanTransitionDeliverable(d.status, next) {
		return fmt.Errorf(
			"%w: %s -> %s",
			ErrInvalidDeliverableTransition,
			d.status,
			next,
		)
	}
	if d.status == next {
		return nil
	}

	if err := d.touch(now); err != nil {
		return err
	}

	d.status = next
	return nil
}

// Archive soft-deletes the deliverable.
func (d *Deliverable) Archive(now time.Time) error {
	if d.IsArchived() {
		return nil
	}

	if err := d.touch(now); err != nil {
		return err
	}

	timestamp := d.updatedAt
	d.deletedAt = &timestamp
	return nil
}

// Restore restores an archived deliverable.
func (d *Deliverable) Restore(now time.Time) error {
	if !d.IsArchived() {
		return ErrDeliverableNotArchived
	}

	if err := d.touch(now); err != nil {
		return err
	}

	d.deletedAt = nil
	return nil
}

// Snapshot returns a safe copy of deliverable state.
func (d *Deliverable) Snapshot() DeliverableSnapshot {
	return DeliverableSnapshot{
		ID:                 d.id,
		ProjectID:          d.projectID,
		MilestoneID:        cloneUUID(d.milestoneID),
		Title:              d.title,
		AcceptanceCriteria: d.acceptanceCriteria,
		Status:             d.status,
		CreatedAt:          d.createdAt,
		UpdatedAt:          d.updatedAt,
		Revision:           d.revision,
		DeletedAt:          cloneTime(d.deletedAt),
	}
}

func (d *Deliverable) ID() id.UUID {
	return d.id
}

func (d *Deliverable) ProjectID() id.UUID {
	return d.projectID
}

func (d *Deliverable) MilestoneID() *id.UUID {
	return cloneUUID(d.milestoneID)
}

func (d *Deliverable) Title() string {
	return d.title
}

func (d *Deliverable) AcceptanceCriteria() string {
	return d.acceptanceCriteria
}

func (d *Deliverable) Status() DeliverableStatus {
	return d.status
}

func (d *Deliverable) CreatedAt() time.Time {
	return d.createdAt
}

func (d *Deliverable) UpdatedAt() time.Time {
	return d.updatedAt
}

func (d *Deliverable) Revision() int64 {
	return d.revision
}

func (d *Deliverable) DeletedAt() *time.Time {
	return cloneTime(d.deletedAt)
}

func (d *Deliverable) IsArchived() bool {
	return d.deletedAt != nil
}

func (d *Deliverable) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidDeliverableTimestamp
	}

	timestamp := now.UTC()
	if timestamp.Before(d.updatedAt) {
		timestamp = d.updatedAt
	}

	d.updatedAt = timestamp
	d.revision++
	return nil
}

func validateDeliverableMilestoneID(milestoneID *id.UUID) error {
	if milestoneID != nil && milestoneID.IsZero() {
		return ErrInvalidDeliverableMilestoneID
	}
	return nil
}

func cloneUUID(value *id.UUID) *id.UUID {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}

func equalUUIDPointers(a, b *id.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}
