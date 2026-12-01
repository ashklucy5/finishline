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

	"github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/capture/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var _ ports.Repository = (*Repository)(nil)

func newCaptureContractRepository(t *testing.T) *Repository {
	t.Helper()

	ctx := context.Background()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate test encryption key: %v", err)
	}

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path:           filepath.Join(t.TempDir(), "capture-contract.db"),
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

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := migrator.Apply(ctx, database.Writer(), logger); err != nil {
		t.Fatalf("apply test migrations: %v", err)
	}

	repository, err := NewRepository(
		database.Writer(),
		database.Reader(),
	)
	if err != nil {
		t.Fatalf("construct capture repository: %v", err)
	}

	return repository
}

func newCaptureContractItem(
	t *testing.T,
	text string,
	source domain.Source,
	capturedAt time.Time,
) *domain.CaptureItem {
	t.Helper()

	captureID, err := id.NewUUIDv7At(capturedAt)
	if err != nil {
		t.Fatalf("generate capture ID: %v", err)
	}

	item, err := domain.NewCaptureItem(
		captureID,
		domain.CreateParams{
			RawText: text,
			Source:  source,
		},
		capturedAt,
	)
	if err != nil {
		t.Fatalf("create capture item: %v", err)
	}

	return item
}

func TestNewRepositoryRequiresDatabase(t *testing.T) {
	repository, err := NewRepository(nil, nil)
	if err == nil {
		t.Fatal("expected error for nil database connections")
	}
	if repository != nil {
		t.Fatal("expected nil repository")
	}
}

func TestRepositoryCreateAndFindRoundTrip(t *testing.T) {
	repository := newCaptureContractRepository(t)
	ctx := context.Background()

	capturedAt := time.Date(
		2026,
		time.December,
		2,
		10,
		15,
		30,
		123_000_000,
		time.UTC,
	)

	expected := newCaptureContractItem(
		t,
		"  preserve this exact text\nincluding the line break  ",
		domain.SourceVoice,
		capturedAt,
	)

	if err := repository.Create(ctx, expected); err != nil {
		t.Fatalf("create capture item: %v", err)
	}

	actual, err := repository.FindByID(ctx, expected.ID())
	if err != nil {
		t.Fatalf("find capture item: %v", err)
	}

	if actual.ID() != expected.ID() {
		t.Fatal("capture ID mismatch")
	}
	if actual.RawText() != expected.RawText() {
		t.Fatalf("raw text = %q, want %q", actual.RawText(), expected.RawText())
	}
	if actual.Source() != expected.Source() {
		t.Fatalf("source = %q, want %q", actual.Source(), expected.Source())
	}
	if actual.Status() != domain.StatusInbox {
		t.Fatalf("status = %q, want inbox", actual.Status())
	}
	if actual.CapturedAt().UnixMilli() != capturedAt.UnixMilli() {
		t.Fatal("captured timestamp mismatch")
	}
	if actual.ProcessedAt() != nil {
		t.Fatal("new inbox item must not have processed timestamp")
	}
}

func TestRepositoryFindByIDReturnsNotFound(t *testing.T) {
	repository := newCaptureContractRepository(t)

	captureID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	_, err = repository.FindByID(context.Background(), captureID)
	if !errors.Is(err, ports.ErrCaptureItemNotFound) {
		t.Fatalf("got %v, want ErrCaptureItemNotFound", err)
	}
}

func TestRepositoryListFiltersAndExcludesArchivedByDefault(t *testing.T) {
	repository := newCaptureContractRepository(t)
	ctx := context.Background()
	base := time.Date(2026, time.December, 2, 9, 0, 0, 0, time.UTC)

	manual := newCaptureContractItem(t, "manual note", domain.SourceManual, base)
	voice := newCaptureContractItem(t, "voice note", domain.SourceVoice, base.Add(time.Minute))
	archived := newCaptureContractItem(t, "old note", domain.SourceManual, base.Add(2*time.Minute))

	for _, item := range []*domain.CaptureItem{manual, voice, archived} {
		if err := repository.Create(ctx, item); err != nil {
			t.Fatalf("create capture item: %v", err)
		}
	}

	previousUpdatedAt := archived.UpdatedAt()
	if err := archived.ChangeStatus(domain.StatusArchived, base.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := repository.Save(ctx, archived, previousUpdatedAt); err != nil {
		t.Fatalf("archive capture item: %v", err)
	}

	visible, err := repository.List(ctx, ports.ListOptions{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(visible) != 2 {
		t.Fatalf("visible items = %d, want 2", len(visible))
	}

	manualSource := domain.SourceManual
	filtered, err := repository.List(ctx, ports.ListOptions{
		Source: &manualSource,
		Limit:  10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered) != 1 || filtered[0].ID() != manual.ID() {
		t.Fatalf("manual source filter returned %d unexpected items", len(filtered))
	}

	all, err := repository.List(ctx, ports.ListOptions{
		IncludeArchived: true,
		Limit:           10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("all items = %d, want 3", len(all))
	}
}

func TestRepositorySaveUsesOptimisticConcurrency(t *testing.T) {
	repository := newCaptureContractRepository(t)
	ctx := context.Background()
	capturedAt := time.Date(2026, time.December, 2, 10, 0, 0, 0, time.UTC)

	created := newCaptureContractItem(
		t,
		"optimistic update",
		domain.SourceManual,
		capturedAt,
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

	expectedUpdatedAt := first.UpdatedAt()
	if err := first.ChangeStatus(domain.StatusProcessed, capturedAt.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := repository.Save(ctx, first, expectedUpdatedAt); err != nil {
		t.Fatalf("save first update: %v", err)
	}

	if err := second.ChangeStatus(domain.StatusArchived, capturedAt.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := repository.Save(ctx, second, expectedUpdatedAt); !errors.Is(
		err,
		ports.ErrCaptureItemConflict,
	) {
		t.Fatalf("got %v, want ErrCaptureItemConflict", err)
	}
}
