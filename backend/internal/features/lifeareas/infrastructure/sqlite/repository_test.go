package sqlite

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newLifeAreaContractRepository(t *testing.T) *Repository {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate test encryption key: %v", err)
	}

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path: filepath.Join(
				t.TempDir(),
				"life-area-contract.db",
			),
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)

	clear(key)

	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	if _, err := migrator.Apply(
		ctx,
		database.Writer(),
		logger,
	); err != nil {
		t.Fatalf("apply test migrations: %v", err)
	}

	repository, err := NewRepository(
		database.Writer(),
	)
	if err != nil {
		t.Fatalf("construct life area repository: %v", err)
	}

	return repository
}

func newLifeAreaContractItem(
	t *testing.T,
	name string,
	sortOrder int64,
	createdAt time.Time,
) *domain.LifeArea {
	t.Helper()

	areaID, err := id.NewUUIDv7At(createdAt)
	if err != nil {
		t.Fatalf("generate life area ID: %v", err)
	}

	area, err := domain.NewLifeArea(
		areaID,
		domain.CreateParams{
			Name:        name,
			Description: "Life area repository test",
			Color:       "#2563EB",
			SortOrder:   sortOrder,
		},
		createdAt,
	)
	if err != nil {
		t.Fatalf("construct life area: %v", err)
	}

	return area
}

func TestNewLifeAreaRepositoryRequiresDatabase(t *testing.T) {
	repository, err := NewRepository(nil)

	if err == nil {
		t.Fatal("expected error for nil database")
	}

	if repository != nil {
		t.Fatal("expected nil repository")
	}
}

func TestLifeAreaRepositoryCreateAndFindRoundTrip(t *testing.T) {
	repository := newLifeAreaContractRepository(t)
	ctx := context.Background()

	createdAt := time.Date(
		2026,
		time.December,
		2,
		10,
		15,
		30,
		123_000_000,
		time.UTC,
	)

	expected := newLifeAreaContractItem(
		t,
		"Education",
		10,
		createdAt,
	)

	if err := repository.Create(ctx, expected); err != nil {
		t.Fatalf("create life area: %v", err)
	}

	actual, err := repository.FindByID(
		ctx,
		expected.ID(),
	)
	if err != nil {
		t.Fatalf("find life area: %v", err)
	}

	want := expected.Snapshot()
	got := actual.Snapshot()

	if got.ID != want.ID {
		t.Fatal("life area ID mismatch")
	}

	if got.Name != want.Name {
		t.Fatalf("name = %q, want %q", got.Name, want.Name)
	}

	if got.Description != want.Description {
		t.Fatal("description mismatch")
	}

	if got.Color != want.Color {
		t.Fatal("color mismatch")
	}

	if got.SortOrder != want.SortOrder {
		t.Fatalf(
			"sort order = %d, want %d",
			got.SortOrder,
			want.SortOrder,
		)
	}

	if got.Revision != want.Revision {
		t.Fatalf(
			"revision = %d, want %d",
			got.Revision,
			want.Revision,
		)
	}

	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Fatal("created timestamp mismatch")
	}

	if !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Fatal("updated timestamp mismatch")
	}

	if actual.IsArchived() {
		t.Fatal("new life area should not be archived")
	}
}

func TestLifeAreaRepositoryCreateRejectsNil(t *testing.T) {
	repository := newLifeAreaContractRepository(t)

	err := repository.Create(
		context.Background(),
		nil,
	)

	if err == nil {
		t.Fatal("expected error for nil life area")
	}
}

func TestLifeAreaRepositoryFindReturnsNotFound(t *testing.T) {
	repository := newLifeAreaContractRepository(t)

	areaID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	_, err = repository.FindByID(
		context.Background(),
		areaID,
	)

	if !errors.Is(err, ports.ErrLifeAreaNotFound) {
		t.Fatalf(
			"got %v, want ErrLifeAreaNotFound",
			err,
		)
	}
}

func TestLifeAreaRepositoryListOrderingAndArchiveFilter(t *testing.T) {
	repository := newLifeAreaContractRepository(t)
	ctx := context.Background()

	base := time.Date(
		2026,
		time.December,
		2,
		10,
		0,
		0,
		0,
		time.UTC,
	)

	education := newLifeAreaContractItem(
		t,
		"Education",
		20,
		base,
	)

	career := newLifeAreaContractItem(
		t,
		"Career",
		10,
		base.Add(time.Minute),
	)

	personal := newLifeAreaContractItem(
		t,
		"Personal",
		0,
		base.Add(2*time.Minute),
	)

	for _, area := range []*domain.LifeArea{
		education,
		career,
		personal,
	} {
		if err := repository.Create(ctx, area); err != nil {
			t.Fatalf("create life area: %v", err)
		}
	}

	previousRevision := personal.Revision()

	if err := personal.Archive(
		base.Add(3 * time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := repository.Save(
		ctx,
		personal,
		previousRevision,
	); err != nil {
		t.Fatalf("archive personal area: %v", err)
	}

	visible, err := repository.List(
		ctx,
		ports.ListOptions{
			Limit: 10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(visible) != 2 {
		t.Fatalf("visible count = %d, want 2", len(visible))
	}

	if visible[0].ID() != career.ID() ||
		visible[1].ID() != education.ID() {
		t.Fatal("life areas are not ordered by sort_order")
	}

	all, err := repository.List(
		ctx,
		ports.ListOptions{
			IncludeArchived: true,
			Limit:           10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(all) != 3 {
		t.Fatalf("all areas = %d, want 3", len(all))
	}

	if all[0].ID() != personal.ID() {
		t.Fatal("archived life area ordering is incorrect")
	}
}

func TestLifeAreaRepositorySaveUsesOptimisticConcurrency(t *testing.T) {
	repository := newLifeAreaContractRepository(t)
	ctx := context.Background()

	now := time.Date(
		2026,
		time.December,
		2,
		10,
		0,
		0,
		0,
		time.UTC,
	)

	created := newLifeAreaContractItem(
		t,
		"Education",
		10,
		now,
	)

	if err := repository.Create(ctx, created); err != nil {
		t.Fatal(err)
	}

	first, err := repository.FindByID(ctx, created.ID())
	if err != nil {
		t.Fatal(err)
	}

	second, err := repository.FindByID(ctx, created.ID())
	if err != nil {
		t.Fatal(err)
	}

	expectedRevision := first.Revision()

	if err := first.UpdateDetails(
		domain.UpdateParams{
			Name:        "Career",
			Description: first.Description(),
			Color:       first.Color(),
			SortOrder:   first.SortOrder(),
		},
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := repository.Save(
		ctx,
		first,
		expectedRevision,
	); err != nil {
		t.Fatalf("save first update: %v", err)
	}

	if err := second.UpdateDetails(
		domain.UpdateParams{
			Name:        "Personal",
			Description: second.Description(),
			Color:       second.Color(),
			SortOrder:   second.SortOrder(),
		},
		now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	err = repository.Save(
		ctx,
		second,
		expectedRevision,
	)

	if !errors.Is(err, ports.ErrLifeAreaRevisionConflict) {
		t.Fatalf(
			"got %v, want ErrLifeAreaRevisionConflict",
			err,
		)
	}
}

func TestLifeAreaRepositoryRejectsDuplicateName(t *testing.T) {
	repository := newLifeAreaContractRepository(t)
	ctx := context.Background()

	now := time.Date(
		2026,
		time.December,
		2,
		10,
		0,
		0,
		0,
		time.UTC,
	)

	first := newLifeAreaContractItem(
		t,
		"Education",
		10,
		now,
	)

	second := newLifeAreaContractItem(
		t,
		"Education",
		20,
		now.Add(time.Minute),
	)

	if err := repository.Create(ctx, first); err != nil {
		t.Fatal(err)
	}

	if err := repository.Create(ctx, second); err == nil {
		t.Fatal("expected duplicate life area name to be rejected")
	}
}

var _ ports.Repository = (*Repository)(nil)
