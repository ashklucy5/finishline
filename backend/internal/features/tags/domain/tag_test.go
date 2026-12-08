package domain

import (
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestNewTag(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	tagID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	tag, err := NewTag(
		tagID,
		TagCreateParams{
			Name:  "  Research  ",
			Color: "  #2563EB  ",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if tag.Name() != "Research" {
		t.Fatalf("name = %q, want Research", tag.Name())
	}
	if tag.Color() != "#2563EB" {
		t.Fatalf("color = %q, want #2563EB", tag.Color())
	}
	if tag.ID() != tagID {
		t.Fatal("Tag ID changed")
	}
}

func TestNewTagRejectsInvalidValues(t *testing.T) {
	now := time.Now().UTC()
	tagID, _ := id.NewUUIDv7At(now)

	tests := []struct {
		name string
		id   id.UUID
		data TagCreateParams
		now  time.Time
		want error
	}{
		{
			name: "zero ID",
			id:   id.UUID{},
			data: TagCreateParams{Name: "Research"},
			now:  now,
			want: ErrInvalidTagID,
		},
		{
			name: "empty name",
			id:   tagID,
			data: TagCreateParams{Name: "  "},
			now:  now,
			want: ErrTagNameRequired,
		},
		{
			name: "zero timestamp",
			id:   tagID,
			data: TagCreateParams{Name: "Research"},
			now:  time.Time{},
			want: ErrInvalidTagTimestamp,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewTag(test.id, test.data, test.now)
			if err != test.want {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestTagSnapshotRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 4, 11, 0, 0, 0, time.UTC)
	tagID, _ := id.NewUUIDv7At(now)

	tag, err := NewTag(
		tagID,
		TagCreateParams{Name: "Education", Color: "#16A34A"},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := ReconstituteTag(tag.Snapshot())
	if err != nil {
		t.Fatal(err)
	}

	if restored.ID() != tag.ID() ||
		restored.Name() != tag.Name() ||
		restored.Color() != tag.Color() ||
		!restored.CreatedAt().Equal(tag.CreatedAt()) {
		t.Fatal("Tag snapshot round trip changed data")
	}
}
