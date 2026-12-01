package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func lifeAreaTestTime() time.Time {
	return time.Date(
		2026,
		time.December,
		2,
		10,
		0,
		0,
		0,
		time.UTC,
	)
}

func newTestLifeArea(t *testing.T) *LifeArea {
	t.Helper()

	now := lifeAreaTestTime()

	areaID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	area, err := NewLifeArea(
		areaID,
		CreateParams{
			Name:        "Education",
			Description: "Academic and professional learning",
			Color:       "#2563EB",
			SortOrder:   10,
		},
		now,
	)
	if err != nil {
		t.Fatalf("create life area: %v", err)
	}

	return area
}

func TestNewLifeArea(t *testing.T) {
	now := lifeAreaTestTime()

	areaID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	area, err := NewLifeArea(
		areaID,
		CreateParams{
			Name:        "  Education  ",
			Description: "  Learning and development  ",
			Color:       "  #2563EB  ",
			SortOrder:   5,
		},
		now,
	)
	if err != nil {
		t.Fatalf("create life area: %v", err)
	}

	if area.Name() != "Education" {
		t.Fatalf("name = %q", area.Name())
	}

	if area.Description() != "Learning and development" {
		t.Fatalf("description = %q", area.Description())
	}

	if area.Color() != "#2563EB" {
		t.Fatalf("color = %q", area.Color())
	}

	if area.SortOrder() != 5 {
		t.Fatalf("sort order = %d, want 5", area.SortOrder())
	}

	if area.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", area.Revision())
	}

	if area.IsArchived() {
		t.Fatal("new life area must not be archived")
	}
}

func TestNewLifeAreaRejectsInvalidInput(t *testing.T) {
	now := lifeAreaTestTime()

	areaID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		id     id.UUID
		params CreateParams
		now    time.Time
		want   error
	}{
		{
			name: "zero ID",
			params: CreateParams{
				Name: "Education",
			},
			now:  now,
			want: ErrInvalidLifeAreaID,
		},
		{
			name: "blank name",
			id:   areaID,
			params: CreateParams{
				Name: "   ",
			},
			now:  now,
			want: ErrLifeAreaNameRequired,
		},
		{
			name: "zero timestamp",
			id:   areaID,
			params: CreateParams{
				Name: "Education",
			},
			want: ErrInvalidLifeAreaTimestamp,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewLifeArea(
				test.id,
				test.params,
				test.now,
			)

			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestUpdateLifeAreaDetails(t *testing.T) {
	area := newTestLifeArea(t)

	previousRevision := area.Revision()
	updateTime := area.UpdatedAt().Add(time.Hour)

	err := area.UpdateDetails(
		UpdateParams{
			Name:        "Career",
			Description: "Professional growth",
			Color:       "#16A34A",
			SortOrder:   20,
		},
		updateTime,
	)
	if err != nil {
		t.Fatalf("update life area: %v", err)
	}

	if area.Name() != "Career" {
		t.Fatalf("name = %q", area.Name())
	}

	if area.Description() != "Professional growth" {
		t.Fatalf("description = %q", area.Description())
	}

	if area.Color() != "#16A34A" {
		t.Fatalf("color = %q", area.Color())
	}

	if area.SortOrder() != 20 {
		t.Fatalf("sort order = %d", area.SortOrder())
	}

	if area.Revision() != previousRevision+1 {
		t.Fatalf("revision = %d", area.Revision())
	}
}

func TestUpdateLifeAreaNoChangeDoesNotIncrementRevision(t *testing.T) {
	area := newTestLifeArea(t)
	previousRevision := area.Revision()

	err := area.UpdateDetails(
		UpdateParams{
			Name:        area.Name(),
			Description: area.Description(),
			Color:       area.Color(),
			SortOrder:   area.SortOrder(),
		},
		area.UpdatedAt().Add(time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	if area.Revision() != previousRevision {
		t.Fatalf(
			"revision changed from %d to %d without changes",
			previousRevision,
			area.Revision(),
		)
	}
}

func TestUpdateLifeAreaRejectsBlankName(t *testing.T) {
	area := newTestLifeArea(t)

	err := area.UpdateDetails(
		UpdateParams{
			Name: "   ",
		},
		area.UpdatedAt().Add(time.Hour),
	)

	if !errors.Is(err, ErrLifeAreaNameRequired) {
		t.Fatalf("got %v, want ErrLifeAreaNameRequired", err)
	}
}

func TestArchiveAndRestoreLifeArea(t *testing.T) {
	area := newTestLifeArea(t)

	archiveTime := area.UpdatedAt().Add(time.Hour)

	if err := area.Archive(archiveTime); err != nil {
		t.Fatalf("archive life area: %v", err)
	}

	if !area.IsArchived() {
		t.Fatal("life area should be archived")
	}

	if area.ArchivedAt() == nil {
		t.Fatal("archive timestamp is missing")
	}

	if area.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", area.Revision())
	}

	restoreTime := archiveTime.Add(time.Hour)

	if err := area.Restore(restoreTime); err != nil {
		t.Fatalf("restore life area: %v", err)
	}

	if area.IsArchived() {
		t.Fatal("life area should no longer be archived")
	}

	if area.Revision() != 3 {
		t.Fatalf("revision = %d, want 3", area.Revision())
	}
}

func TestArchiveLifeAreaIsIdempotent(t *testing.T) {
	area := newTestLifeArea(t)

	now := area.UpdatedAt().Add(time.Hour)

	if err := area.Archive(now); err != nil {
		t.Fatal(err)
	}

	revision := area.Revision()
	archivedAt := area.ArchivedAt()

	if err := area.Archive(now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if area.Revision() != revision {
		t.Fatal("repeated archive changed revision")
	}

	if !area.ArchivedAt().Equal(*archivedAt) {
		t.Fatal("repeated archive changed archive timestamp")
	}
}

func TestRestoreLifeAreaRejectsNonArchivedArea(t *testing.T) {
	area := newTestLifeArea(t)

	err := area.Restore(area.UpdatedAt().Add(time.Hour))

	if !errors.Is(err, ErrLifeAreaNotArchived) {
		t.Fatalf("got %v, want ErrLifeAreaNotArchived", err)
	}
}

func TestArchivedLifeAreaCannotBeUpdated(t *testing.T) {
	area := newTestLifeArea(t)

	if err := area.Archive(
		area.UpdatedAt().Add(time.Hour),
	); err != nil {
		t.Fatal(err)
	}

	err := area.UpdateDetails(
		UpdateParams{
			Name: "New name",
		},
		area.UpdatedAt().Add(time.Hour),
	)

	if !errors.Is(err, ErrLifeAreaArchived) {
		t.Fatalf("got %v, want ErrLifeAreaArchived", err)
	}
}

func TestReconstituteLifeAreaRejectsInvalidRevision(t *testing.T) {
	area := newTestLifeArea(t)
	snapshot := area.Snapshot()
	snapshot.Revision = 0

	_, err := ReconstituteLifeArea(snapshot)

	if !errors.Is(err, ErrInvalidLifeAreaRevision) {
		t.Fatalf("got %v, want ErrInvalidLifeAreaRevision", err)
	}
}

func TestLifeAreaSnapshotCopiesArchiveTimestamp(t *testing.T) {
	area := newTestLifeArea(t)

	if err := area.Archive(
		area.UpdatedAt().Add(time.Hour),
	); err != nil {
		t.Fatal(err)
	}

	snapshot := area.Snapshot()

	if snapshot.ArchivedAt == nil {
		t.Fatal("snapshot archive timestamp is missing")
	}

	original := *area.ArchivedAt()

	// Modify the timestamp inside the snapshot.
	// The original aggregate must remain unchanged.
	*snapshot.ArchivedAt = original.Add(24 * time.Hour)

	if !area.ArchivedAt().Equal(original) {
		t.Fatal("snapshot exposed mutable internal timestamp")
	}
}
