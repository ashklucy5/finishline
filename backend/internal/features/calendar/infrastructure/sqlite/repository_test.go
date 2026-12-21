package sqlite

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/calendar/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type calendarRepositoryFixture struct {
	database *platformsqlite.Database
	repo     *Repository
	now      time.Time
}

func newCalendarRepositoryFixture(t *testing.T) *calendarRepositoryFixture {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path:           filepath.Join(t.TempDir(), "calendar.db"),
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	clear(key)

	if err != nil {
		t.Fatalf("open calendar database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close calendar database: %v", err)
		}
	})

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	if _, err := migrator.Apply(ctx, database.Writer(), logger); err != nil {
		t.Fatalf("apply embedded Atlas migrations: %v", err)
	}

	repository, err := NewRepository(database.Writer())
	if err != nil {
		t.Fatalf("construct calendar repository: %v", err)
	}

	return &calendarRepositoryFixture{
		database: database,
		repo:     repository,
		now: time.Date(
			2026,
			time.December,
			8,
			10,
			0,
			0,
			0,
			time.UTC,
		),
	}
}

func (f *calendarRepositoryFixture) createBlock(
	t *testing.T,
	title string,
	blockType domain.CalendarBlockType,
	start time.Time,
	end time.Time,
	offset time.Duration,
) *domain.CalendarBlock {
	t.Helper()

	now := f.now.Add(offset)

	blockID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	block, err := domain.NewCalendarBlock(
		blockID,
		domain.CreateParams{
			Title:     title,
			BlockType: blockType,
			Source:    domain.CalendarBlockSourceManual,
			StartAt:   start,
			EndAt:     end,
			TimeZone:  "Asia/Tokyo",
		},
		now,
	)
	if err != nil {
		t.Fatalf("construct calendar block: %v", err)
	}

	if err := f.repo.Create(context.Background(), block); err != nil {
		t.Fatalf("persist calendar block: %v", err)
	}

	return block
}

func TestNewCalendarRepositoryRequiresDatabase(t *testing.T) {
	repository, err := NewRepository(nil)

	if err == nil {
		t.Fatal("expected nil database error")
	}
	if repository != nil {
		t.Fatal("expected nil repository")
	}
}

func TestCalendarRepositoryCreateFindAndList(t *testing.T) {
	f := newCalendarRepositoryFixture(t)
	ctx := context.Background()

	start := f.now.Add(time.Hour)
	end := start.Add(time.Hour)

	created := f.createBlock(
		t,
		"Doctor appointment",
		domain.CalendarBlockTypeExternalCommitment,
		start,
		end,
		time.Minute,
	)

	stored, err := f.repo.FindByID(ctx, created.ID())
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}

	if stored.ID() != created.ID() ||
		stored.Title() != created.Title() ||
		stored.BlockType() != created.BlockType() ||
		stored.TimeZone() != "Asia/Tokyo" ||
		stored.Revision() != 1 {
		t.Fatalf("persistence round-trip mismatch: %+v", stored.Snapshot())
	}

	listed, err := f.repo.List(
		ctx,
		ports.ListOptions{Limit: 20},
	)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(listed) != 1 {
		t.Fatalf("list count = %d, want 1", len(listed))
	}
}

func TestCalendarRepositoryListsHalfOpenOverlappingWindows(t *testing.T) {
	f := newCalendarRepositoryFixture(t)
	ctx := context.Background()

	base := time.Date(
		2026,
		time.December,
		14,
		9,
		0,
		0,
		0,
		time.UTC,
	)

	// This block ends exactly when the requested window starts.
	f.createBlock(
		t,
		"Before window",
		domain.CalendarBlockTypeExternalCommitment,
		base,
		base.Add(time.Hour),
		time.Minute,
	)

	// This block starts inside the requested window.
	second := f.createBlock(
		t,
		"Inside window",
		domain.CalendarBlockTypeProtectedTime,
		base.Add(time.Hour),
		base.Add(2*time.Hour),
		2*time.Minute,
	)

	// This block overlaps the beginning of the requested window.
	third := f.createBlock(
		t,
		"Overlapping window",
		domain.CalendarBlockTypeBreak,
		base.Add(30*time.Minute),
		base.Add(90*time.Minute),
		3*time.Minute,
	)

	// This block starts exactly when the requested window ends.
	f.createBlock(
		t,
		"After window",
		domain.CalendarBlockTypeUnavailable,
		base.Add(2*time.Hour),
		base.Add(3*time.Hour),
		4*time.Minute,
	)

	windowStart := base.Add(time.Hour)
	windowEnd := base.Add(2 * time.Hour)

	listed, err := f.repo.List(
		ctx,
		ports.ListOptions{
			WindowStart: &windowStart,
			WindowEnd:   &windowEnd,
			Limit:       20,
		},
	)
	if err != nil {
		t.Fatalf("list overlapping blocks: %v", err)
	}

	if len(listed) != 2 {
		t.Fatalf("overlapping block count = %d, want 2", len(listed))
	}

	if listed[0].ID() != third.ID() ||
		listed[1].ID() != second.ID() {
		t.Fatal("overlapping blocks are not ordered by start time")
	}
}

func TestCalendarRepositoryFiltersByBlockType(t *testing.T) {
	f := newCalendarRepositoryFixture(t)
	ctx := context.Background()

	base := f.now.Add(time.Hour)

	f.createBlock(
		t,
		"Appointment",
		domain.CalendarBlockTypeExternalCommitment,
		base,
		base.Add(time.Hour),
		time.Minute,
	)

	breakBlock := f.createBlock(
		t,
		"Rest break",
		domain.CalendarBlockTypeBreak,
		base.Add(2*time.Hour),
		base.Add(3*time.Hour),
		2*time.Minute,
	)

	blockType := domain.CalendarBlockTypeBreak

	listed, err := f.repo.List(
		ctx,
		ports.ListOptions{
			BlockType: &blockType,
			Limit:     20,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(listed) != 1 || listed[0].ID() != breakBlock.ID() {
		t.Fatalf("unexpected filtered blocks: %d", len(listed))
	}
}

func TestCalendarRepositoryArchiveAndRestore(t *testing.T) {
	f := newCalendarRepositoryFixture(t)
	ctx := context.Background()

	start := f.now.Add(time.Hour)

	block := f.createBlock(
		t,
		"Protected time",
		domain.CalendarBlockTypeProtectedTime,
		start,
		start.Add(time.Hour),
		time.Minute,
	)

	if err := block.Archive(f.now.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Save(ctx, block, 1); err != nil {
		t.Fatalf("save archive: %v", err)
	}

	active, err := f.repo.List(
		ctx,
		ports.ListOptions{Limit: 20},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatalf("active count = %d, want 0", len(active))
	}

	all, err := f.repo.List(
		ctx,
		ports.ListOptions{
			IncludeArchived: true,
			Limit:           20,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || !all[0].IsArchived() {
		t.Fatal("archived block was not preserved")
	}

	if err := block.Restore(f.now.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Save(ctx, block, 2); err != nil {
		t.Fatalf("save restore: %v", err)
	}

	stored, err := f.repo.FindByID(ctx, block.ID())
	if err != nil {
		t.Fatal(err)
	}

	if stored.IsArchived() || stored.Revision() != 3 {
		t.Fatal("restored block state is incorrect")
	}
}

func TestCalendarRepositoryRejectsStaleRevision(t *testing.T) {
	f := newCalendarRepositoryFixture(t)
	ctx := context.Background()

	start := f.now.Add(time.Hour)

	block := f.createBlock(
		t,
		"External commitment",
		domain.CalendarBlockTypeExternalCommitment,
		start,
		start.Add(time.Hour),
		time.Minute,
	)

	first, err := f.repo.FindByID(ctx, block.ID())
	if err != nil {
		t.Fatal(err)
	}

	stale, err := f.repo.FindByID(ctx, block.ID())
	if err != nil {
		t.Fatal(err)
	}

	firstParams := domain.UpdateParams{
		Title:       "Updated commitment",
		BlockType:   first.BlockType(),
		Source:      first.Source(),
		StartAt:     first.StartAt().Add(time.Hour),
		EndAt:       first.EndAt().Add(time.Hour),
		TimeZone:    first.TimeZone(),
		Description: first.Description(),
	}

	if err := first.UpdateDetails(
		firstParams,
		f.now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Save(ctx, first, 1); err != nil {
		t.Fatalf("save first update: %v", err)
	}

	staleParams := domain.UpdateParams{
		Title:       "Stale update",
		BlockType:   stale.BlockType(),
		Source:      stale.Source(),
		StartAt:     stale.StartAt().Add(2 * time.Hour),
		EndAt:       stale.EndAt().Add(2 * time.Hour),
		TimeZone:    stale.TimeZone(),
		Description: stale.Description(),
	}

	if err := stale.UpdateDetails(
		staleParams,
		f.now.Add(3*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Save(ctx, stale, 1); !errors.Is(
		err,
		ports.ErrCalendarBlockRevisionConflict,
	) {
		t.Fatalf("stale save error = %v, want revision conflict", err)
	}
}

func TestCalendarRepositoryConcurrentUpdatesOnlyOneSucceeds(t *testing.T) {
	f := newCalendarRepositoryFixture(t)
	ctx := context.Background()

	start := f.now.Add(time.Hour)

	block := f.createBlock(
		t,
		"Original commitment",
		domain.CalendarBlockTypeExternalCommitment,
		start,
		start.Add(time.Hour),
		time.Minute,
	)

	first, err := f.repo.FindByID(ctx, block.ID())
	if err != nil {
		t.Fatal(err)
	}

	second, err := f.repo.FindByID(ctx, block.ID())
	if err != nil {
		t.Fatal(err)
	}

	if err := first.UpdateDetails(
		domain.UpdateParams{
			Title:       "First update",
			Description: first.Description(),
			BlockType:   first.BlockType(),
			Source:      first.Source(),
			StartAt:     first.StartAt(),
			EndAt:       first.EndAt(),
			TimeZone:    first.TimeZone(),
		},
		f.now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := second.UpdateDetails(
		domain.UpdateParams{
			Title:       "Second update",
			Description: second.Description(),
			BlockType:   second.BlockType(),
			Source:      second.Source(),
			StartAt:     second.StartAt(),
			EndAt:       second.EndAt(),
			TimeZone:    second.TimeZone(),
		},
		f.now.Add(3*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	startGate := make(chan struct{})
	results := make(chan error, 2)

	var wg sync.WaitGroup

	for _, candidate := range []*domain.CalendarBlock{first, second} {
		wg.Add(1)

		go func(candidate *domain.CalendarBlock) {
			defer wg.Done()
			<-startGate
			results <- f.repo.Save(ctx, candidate, 1)
		}(candidate)
	}

	close(startGate)
	wg.Wait()
	close(results)

	var successes int
	var conflicts int

	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ports.ErrCalendarBlockRevisionConflict):
			conflicts++
		default:
			t.Fatalf("unexpected concurrent save error: %v", err)
		}
	}

	if successes != 1 || conflicts != 1 {
		t.Fatalf(
			"successes = %d, conflicts = %d; want 1 and 1",
			successes,
			conflicts,
		)
	}

	stored, err := f.repo.FindByID(ctx, block.ID())
	if err != nil {
		t.Fatal(err)
	}

	if stored.Revision() != 2 {
		t.Fatalf("stored revision = %d, want 2", stored.Revision())
	}
}

func TestCalendarRepositoryFindMissing(t *testing.T) {
	f := newCalendarRepositoryFixture(t)

	missingID, err := id.NewUUIDv7At(f.now)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.repo.FindByID(
		context.Background(),
		missingID,
	); !errors.Is(err, ports.ErrCalendarBlockNotFound) {
		t.Fatalf("missing lookup error = %v", err)
	}
}
