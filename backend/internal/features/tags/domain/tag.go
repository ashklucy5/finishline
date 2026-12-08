package domain

import (
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TagCreateParams struct {
	Name  string
	Color string
}

type TagSnapshot struct {
	ID        id.UUID
	Name      string
	Color     string
	CreatedAt time.Time
}

type Tag struct {
	id        id.UUID
	name      string
	color     string
	createdAt time.Time
}

func NewTag(
	tagID id.UUID,
	params TagCreateParams,
	now time.Time,
) (*Tag, error) {
	return ReconstituteTag(TagSnapshot{
		ID:        tagID,
		Name:      params.Name,
		Color:     params.Color,
		CreatedAt: now,
	})
}

func ReconstituteTag(snapshot TagSnapshot) (*Tag, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidTagID
	}
	if snapshot.CreatedAt.IsZero() {
		return nil, ErrInvalidTagTimestamp
	}

	name := strings.TrimSpace(snapshot.Name)
	if name == "" {
		return nil, ErrTagNameRequired
	}

	return &Tag{
		id:        snapshot.ID,
		name:      name,
		color:     strings.TrimSpace(snapshot.Color),
		createdAt: snapshot.CreatedAt.UTC(),
	}, nil
}

func (t *Tag) Snapshot() TagSnapshot {
	return TagSnapshot{
		ID:        t.id,
		Name:      t.name,
		Color:     t.color,
		CreatedAt: t.createdAt,
	}
}

func (t *Tag) ID() id.UUID {
	return t.id
}

func (t *Tag) Name() string {
	return t.name
}

func (t *Tag) Color() string {
	return t.color
}

func (t *Tag) CreatedAt() time.Time {
	return t.createdAt
}
