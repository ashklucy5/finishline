package domain

import (
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// LifeArea represents a top-level domain of the user's life.
type LifeArea struct {
	id          id.UUID
	name        string
	description string
	color       string
	sortOrder   int64

	archivedAt *time.Time

	createdAt time.Time
	updatedAt time.Time
	revision  int64
}

// CreateParams contains the information required to create a life area.
type CreateParams struct {
	Name        string
	Description string
	Color       string
	SortOrder   int64
}

// UpdateParams contains mutable life area details.
type UpdateParams struct {
	Name        string
	Description string
	Color       string
	SortOrder   int64
}

// Snapshot represents the complete persisted state of a life area.
type Snapshot struct {
	ID          id.UUID
	Name        string
	Description string
	Color       string
	SortOrder   int64

	ArchivedAt *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
	Revision  int64
}

// NewLifeArea creates a new life area.
func NewLifeArea(
	areaID id.UUID,
	params CreateParams,
	now time.Time,
) (*LifeArea, error) {
	if areaID.IsZero() {
		return nil, ErrInvalidLifeAreaID
	}

	if now.IsZero() {
		return nil, ErrInvalidLifeAreaTimestamp
	}

	name := strings.TrimSpace(params.Name)

	if name == "" {
		return nil, ErrLifeAreaNameRequired
	}

	timestamp := now.UTC()

	return &LifeArea{
		id:          areaID,
		name:        name,
		description: strings.TrimSpace(params.Description),
		color:       strings.TrimSpace(params.Color),
		sortOrder:   params.SortOrder,
		createdAt:   timestamp,
		updatedAt:   timestamp,
		revision:    1,
	}, nil
}

// ReconstituteLifeArea restores a life area from persisted state.
func ReconstituteLifeArea(snapshot Snapshot) (*LifeArea, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidLifeAreaID
	}

	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidLifeAreaTimestamp
	}

	if snapshot.Revision < 1 {
		return nil, ErrInvalidLifeAreaRevision
	}

	name := strings.TrimSpace(snapshot.Name)

	if name == "" {
		return nil, ErrLifeAreaNameRequired
	}

	archivedAt := normalizeTimestamp(snapshot.ArchivedAt)

	if archivedAt != nil {
		if archivedAt.IsZero() ||
			archivedAt.Before(snapshot.CreatedAt) {
			return nil, ErrInvalidLifeAreaTimestamp
		}
	}

	return &LifeArea{
		id:          snapshot.ID,
		name:        name,
		description: strings.TrimSpace(snapshot.Description),
		color:       strings.TrimSpace(snapshot.Color),
		sortOrder:   snapshot.SortOrder,
		archivedAt:  archivedAt,
		createdAt:   snapshot.CreatedAt.UTC(),
		updatedAt:   snapshot.UpdatedAt.UTC(),
		revision:    snapshot.Revision,
	}, nil
}

// UpdateDetails changes the mutable life area attributes.
func (a *LifeArea) UpdateDetails(
	params UpdateParams,
	now time.Time,
) error {
	if a.IsArchived() {
		return ErrLifeAreaArchived
	}

	name := strings.TrimSpace(params.Name)
	description := strings.TrimSpace(params.Description)
	color := strings.TrimSpace(params.Color)

	if name == "" {
		return ErrLifeAreaNameRequired
	}

	if a.name == name &&
		a.description == description &&
		a.color == color &&
		a.sortOrder == params.SortOrder {
		return nil
	}

	if err := a.touch(now); err != nil {
		return err
	}

	a.name = name
	a.description = description
	a.color = color
	a.sortOrder = params.SortOrder

	return nil
}

// Archive marks the life area as archived without deleting its data.
func (a *LifeArea) Archive(now time.Time) error {
	if a.IsArchived() {
		return nil
	}

	if err := a.touch(now); err != nil {
		return err
	}

	timestamp := a.updatedAt
	a.archivedAt = &timestamp

	return nil
}

// Restore removes the archived state of a life area.
func (a *LifeArea) Restore(now time.Time) error {
	if !a.IsArchived() {
		return ErrLifeAreaNotArchived
	}

	if err := a.touch(now); err != nil {
		return err
	}

	a.archivedAt = nil

	return nil
}

// Snapshot returns a safe copy of the aggregate state.
func (a *LifeArea) Snapshot() Snapshot {
	return Snapshot{
		ID:          a.id,
		Name:        a.name,
		Description: a.description,
		Color:       a.color,
		SortOrder:   a.sortOrder,
		ArchivedAt:  cloneTime(a.archivedAt),
		CreatedAt:   a.createdAt,
		UpdatedAt:   a.updatedAt,
		Revision:    a.revision,
	}
}

// Getters expose immutable life area state.

func (a *LifeArea) ID() id.UUID {
	return a.id
}

func (a *LifeArea) Name() string {
	return a.name
}

func (a *LifeArea) Description() string {
	return a.description
}

func (a *LifeArea) Color() string {
	return a.color
}

func (a *LifeArea) SortOrder() int64 {
	return a.sortOrder
}

func (a *LifeArea) CreatedAt() time.Time {
	return a.createdAt
}

func (a *LifeArea) UpdatedAt() time.Time {
	return a.updatedAt
}

func (a *LifeArea) Revision() int64 {
	return a.revision
}

func (a *LifeArea) ArchivedAt() *time.Time {
	return cloneTime(a.archivedAt)
}

func (a *LifeArea) IsArchived() bool {
	return a.archivedAt != nil
}

func (a *LifeArea) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidLifeAreaTimestamp
	}

	timestamp := now.UTC()

	// Prevent updated_at from moving backwards if the system clock changes.
	if timestamp.Before(a.updatedAt) {
		timestamp = a.updatedAt
	}

	a.updatedAt = timestamp
	a.revision++

	return nil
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
