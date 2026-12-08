package domain

import (
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type ProjectDecision struct {
	id           id.UUID
	projectID    id.UUID
	title        string
	context      string
	decision     string
	rationale    string
	consequences string
	createdAt    time.Time
	updatedAt    time.Time
	revision     int64
	archivedAt   *time.Time
}

type ProjectDecisionCreateParams struct {
	ProjectID    id.UUID
	Title        string
	Context      string
	Decision     string
	Rationale    string
	Consequences string
}

type ProjectDecisionUpdateParams struct {
	Title        string
	Context      string
	Decision     string
	Rationale    string
	Consequences string
}

type ProjectDecisionSnapshot struct {
	ID           id.UUID
	ProjectID    id.UUID
	Title        string
	Context      string
	Decision     string
	Rationale    string
	Consequences string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Revision     int64
	ArchivedAt   *time.Time
}

func NewProjectDecision(
	decisionID id.UUID,
	params ProjectDecisionCreateParams,
	now time.Time,
) (*ProjectDecision, error) {
	if decisionID.IsZero() {
		return nil, ErrInvalidDecisionID
	}
	if params.ProjectID.IsZero() {
		return nil, ErrInvalidProjectID
	}
	if now.IsZero() {
		return nil, ErrInvalidTimestamp
	}

	title := strings.TrimSpace(params.Title)
	decision := strings.TrimSpace(params.Decision)
	rationale := strings.TrimSpace(params.Rationale)

	if title == "" {
		return nil, ErrInvalidTitle
	}
	if decision == "" {
		return nil, ErrInvalidDecision
	}
	if rationale == "" {
		return nil, ErrInvalidRationale
	}

	timestamp := now.UTC()

	return &ProjectDecision{
		id:           decisionID,
		projectID:    params.ProjectID,
		title:        title,
		context:      params.Context,
		decision:     decision,
		rationale:    rationale,
		consequences: params.Consequences,
		createdAt:    timestamp,
		updatedAt:    timestamp,
		revision:     1,
	}, nil
}

func ReconstituteProjectDecision(
	snapshot ProjectDecisionSnapshot,
) (*ProjectDecision, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidDecisionID
	}
	if snapshot.ProjectID.IsZero() {
		return nil, ErrInvalidProjectID
	}
	if strings.TrimSpace(snapshot.Title) == "" {
		return nil, ErrInvalidTitle
	}
	if strings.TrimSpace(snapshot.Decision) == "" {
		return nil, ErrInvalidDecision
	}
	if strings.TrimSpace(snapshot.Rationale) == "" {
		return nil, ErrInvalidRationale
	}

	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidTimestamp
	}

	if snapshot.Revision < 1 {
		return nil, ErrInvalidRevision
	}

	archivedAt := cloneTime(snapshot.ArchivedAt)
	if archivedAt != nil &&
		(archivedAt.Before(snapshot.CreatedAt) ||
			archivedAt.After(snapshot.UpdatedAt)) {
		return nil, ErrInvalidTimestamp
	}

	return &ProjectDecision{
		id:           snapshot.ID,
		projectID:    snapshot.ProjectID,
		title:        strings.TrimSpace(snapshot.Title),
		context:      snapshot.Context,
		decision:     strings.TrimSpace(snapshot.Decision),
		rationale:    strings.TrimSpace(snapshot.Rationale),
		consequences: snapshot.Consequences,
		createdAt:    snapshot.CreatedAt.UTC(),
		updatedAt:    snapshot.UpdatedAt.UTC(),
		revision:     snapshot.Revision,
		archivedAt:   archivedAt,
	}, nil
}

func (d *ProjectDecision) Update(
	params ProjectDecisionUpdateParams,
	now time.Time,
) error {
	if d.IsArchived() {
		return ErrDecisionArchived
	}

	title := strings.TrimSpace(params.Title)
	decision := strings.TrimSpace(params.Decision)
	rationale := strings.TrimSpace(params.Rationale)

	if title == "" {
		return ErrInvalidTitle
	}
	if decision == "" {
		return ErrInvalidDecision
	}
	if rationale == "" {
		return ErrInvalidRationale
	}

	if d.title == title &&
		d.context == params.Context &&
		d.decision == decision &&
		d.rationale == rationale &&
		d.consequences == params.Consequences {
		return nil
	}

	if err := d.touch(now); err != nil {
		return err
	}

	d.title = title
	d.context = params.Context
	d.decision = decision
	d.rationale = rationale
	d.consequences = params.Consequences
	return nil
}

func (d *ProjectDecision) Archive(now time.Time) error {
	if d.IsArchived() {
		return nil
	}

	if err := d.touch(now); err != nil {
		return err
	}

	timestamp := d.updatedAt
	d.archivedAt = &timestamp
	return nil
}

func (d *ProjectDecision) Restore(now time.Time) error {
	if !d.IsArchived() {
		return ErrDecisionNotArchived
	}

	if err := d.touch(now); err != nil {
		return err
	}

	d.archivedAt = nil
	return nil
}

func (d *ProjectDecision) Snapshot() ProjectDecisionSnapshot {
	return ProjectDecisionSnapshot{
		ID:           d.id,
		ProjectID:    d.projectID,
		Title:        d.title,
		Context:      d.context,
		Decision:     d.decision,
		Rationale:    d.rationale,
		Consequences: d.consequences,
		CreatedAt:    d.createdAt,
		UpdatedAt:    d.updatedAt,
		Revision:     d.revision,
		ArchivedAt:   cloneTime(d.archivedAt),
	}
}

func (d *ProjectDecision) ID() id.UUID            { return d.id }
func (d *ProjectDecision) ProjectID() id.UUID     { return d.projectID }
func (d *ProjectDecision) Title() string          { return d.title }
func (d *ProjectDecision) Context() string        { return d.context }
func (d *ProjectDecision) Decision() string       { return d.decision }
func (d *ProjectDecision) Rationale() string      { return d.rationale }
func (d *ProjectDecision) Consequences() string   { return d.consequences }
func (d *ProjectDecision) CreatedAt() time.Time   { return d.createdAt }
func (d *ProjectDecision) UpdatedAt() time.Time   { return d.updatedAt }
func (d *ProjectDecision) Revision() int64        { return d.revision }
func (d *ProjectDecision) ArchivedAt() *time.Time { return cloneTime(d.archivedAt) }
func (d *ProjectDecision) IsArchived() bool       { return d.archivedAt != nil }

func (d *ProjectDecision) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidTimestamp
	}

	timestamp := now.UTC()
	if timestamp.Before(d.updatedAt) {
		timestamp = d.updatedAt
	}

	d.updatedAt = timestamp
	d.revision++
	return nil
}
