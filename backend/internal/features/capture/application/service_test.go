package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/capture/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time { return c.now }

type memoryRepository struct {
	items map[id.UUID]*domain.CaptureItem
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{items: make(map[id.UUID]*domain.CaptureItem)}
}

func cloneCaptureItem(item *domain.CaptureItem) (*domain.CaptureItem, error) {
	return domain.ReconstituteCaptureItem(item.Snapshot())
}

func (r *memoryRepository) Create(
	_ context.Context,
	item *domain.CaptureItem,
) error {
	copy, err := cloneCaptureItem(item)
	if err != nil {
		return err
	}
	r.items[item.ID()] = copy
	return nil
}

func (r *memoryRepository) FindByID(
	_ context.Context,
	captureID id.UUID,
) (*domain.CaptureItem, error) {
	item, exists := r.items[captureID]
	if !exists {
		return nil, ports.ErrCaptureItemNotFound
	}
	return cloneCaptureItem(item)
}

func (r *memoryRepository) List(
	_ context.Context,
	options ports.ListOptions,
) ([]*domain.CaptureItem, error) {
	items := make([]*domain.CaptureItem, 0)
	for _, stored := range r.items {
		if !options.IncludeArchived && stored.Status() == domain.StatusArchived {
			continue
		}
		if options.Status != nil && stored.Status() != *options.Status {
			continue
		}
		if options.Source != nil && stored.Source() != *options.Source {
			continue
		}
		copy, err := cloneCaptureItem(stored)
		if err != nil {
			return nil, err
		}
		items = append(items, copy)
	}
	return items, nil
}

func (r *memoryRepository) Save(
	_ context.Context,
	item *domain.CaptureItem,
	expectedUpdatedAt time.Time,
) error {
	stored, exists := r.items[item.ID()]
	if !exists {
		return ports.ErrCaptureItemNotFound
	}
	if !stored.UpdatedAt().Equal(expectedUpdatedAt) {
		return ports.ErrCaptureItemConflict
	}
	copy, err := cloneCaptureItem(item)
	if err != nil {
		return err
	}
	r.items[item.ID()] = copy
	return nil
}

var _ ports.Repository = (*memoryRepository)(nil)
var _ sharedclock.Clock = fixedClock{}

func newTestService(t *testing.T, now time.Time) (*Service, *memoryRepository) {
	t.Helper()
	repository := newMemoryRepository()
	service, err := NewService(repository, fixedClock{now: now})
	if err != nil {
		t.Fatalf("construct capture service: %v", err)
	}
	return service, repository
}

func TestNewServiceRequiresDependencies(t *testing.T) {
	now := time.Date(2026, time.December, 2, 10, 0, 0, 0, time.UTC)

	if _, err := NewService(nil, fixedClock{now: now}); err == nil {
		t.Fatal("expected repository validation error")
	}

	if _, err := NewService(newMemoryRepository(), nil); err == nil {
		t.Fatal("expected clock validation error")
	}
}

func TestCreateCaptureItemAndRetrieve(t *testing.T) {
	now := time.Date(2026, time.December, 2, 10, 0, 0, 0, time.UTC)
	service, _ := newTestService(t, now)

	created, err := service.CreateCaptureItem(
		context.Background(),
		CreateCaptureItemCommand{
			RawText: "  call the supplier\nabout the connector drawing  ",
			Source:  domain.SourceVoice,
		},
	)
	if err != nil {
		t.Fatalf("create capture item: %v", err)
	}

	if created.RawText() != "  call the supplier\nabout the connector drawing  " {
		t.Fatal("capture service changed the original text")
	}

	if created.Source() != domain.SourceVoice {
		t.Fatalf("source = %q, want voice", created.Source())
	}

	loaded, err := service.GetCaptureItem(context.Background(), created.ID())
	if err != nil {
		t.Fatalf("retrieve capture item: %v", err)
	}

	if loaded.ID() != created.ID() {
		t.Fatal("retrieved capture ID differs from created ID")
	}
}

func TestProcessCaptureItem(t *testing.T) {
	now := time.Date(2026, time.December, 2, 10, 0, 0, 0, time.UTC)
	service, _ := newTestService(t, now)

	created, err := service.CreateCaptureItem(
		context.Background(),
		CreateCaptureItemCommand{RawText: "review the project plan"},
	)
	if err != nil {
		t.Fatal(err)
	}

	processed, err := service.ProcessCaptureItem(
		context.Background(),
		CaptureItemIDQuery{CaptureItemID: created.ID()},
	)
	if err != nil {
		t.Fatalf("process capture item: %v", err)
	}

	if processed.Status() != domain.StatusProcessed {
		t.Fatalf("status = %q, want processed", processed.Status())
	}

	if processed.ProcessedAt() == nil {
		t.Fatal("processed item has no processed timestamp")
	}
}

func TestListCaptureItemsValidatesPagination(t *testing.T) {
	now := time.Date(2026, time.December, 2, 10, 0, 0, 0, time.UTC)
	service, _ := newTestService(t, now)

	_, err := service.ListCaptureItems(
		context.Background(),
		ListCaptureItemsQuery{Limit: 201},
	)
	if err == nil {
		t.Fatal("expected page size validation error")
	}
}

func TestProcessArchivedCaptureItemIsRejected(t *testing.T) {
	now := time.Date(2026, time.December, 2, 10, 0, 0, 0, time.UTC)
	service, _ := newTestService(t, now)

	created, err := service.CreateCaptureItem(
		context.Background(),
		CreateCaptureItemCommand{RawText: "old item"},
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := service.ArchiveCaptureItem(
		context.Background(),
		CaptureItemIDQuery{CaptureItemID: created.ID()},
	); err != nil {
		t.Fatal(err)
	}

	_, err = service.ProcessCaptureItem(
		context.Background(),
		CaptureItemIDQuery{CaptureItemID: created.ID()},
	)
	if !errors.Is(err, domain.ErrInvalidCaptureTransition) {
		t.Fatalf("got %v, want invalid transition", err)
	}
}
