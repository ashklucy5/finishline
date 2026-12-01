package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type lifeAreaFixedClock struct {
	now time.Time
}

func (c lifeAreaFixedClock) Now() time.Time {
	return c.now
}

type lifeAreaMemoryRepository struct {
	items map[id.UUID]*domain.LifeArea
}

func newLifeAreaMemoryRepository() *lifeAreaMemoryRepository {
	return &lifeAreaMemoryRepository{
		items: make(map[id.UUID]*domain.LifeArea),
	}
}

func cloneLifeArea(
	area *domain.LifeArea,
) (*domain.LifeArea, error) {
	return domain.ReconstituteLifeArea(area.Snapshot())
}

func (r *lifeAreaMemoryRepository) Create(
	_ context.Context,
	area *domain.LifeArea,
) error {
	copy, err := cloneLifeArea(area)
	if err != nil {
		return err
	}

	r.items[area.ID()] = copy
	return nil
}

func (r *lifeAreaMemoryRepository) FindByID(
	_ context.Context,
	areaID id.UUID,
) (*domain.LifeArea, error) {
	area, exists := r.items[areaID]
	if !exists {
		return nil, ports.ErrLifeAreaNotFound
	}

	return cloneLifeArea(area)
}

func (r *lifeAreaMemoryRepository) List(
	_ context.Context,
	options ports.ListOptions,
) ([]*domain.LifeArea, error) {
	areas := make([]*domain.LifeArea, 0)

	for _, stored := range r.items {
		if !options.IncludeArchived && stored.IsArchived() {
			continue
		}

		copy, err := cloneLifeArea(stored)
		if err != nil {
			return nil, err
		}

		areas = append(areas, copy)
	}

	if options.Offset >= len(areas) {
		return []*domain.LifeArea{}, nil
	}

	end := options.Offset + options.Limit
	if end > len(areas) {
		end = len(areas)
	}

	return areas[options.Offset:end], nil
}

func (r *lifeAreaMemoryRepository) Save(
	_ context.Context,
	area *domain.LifeArea,
	expectedRevision int64,
) error {
	stored, exists := r.items[area.ID()]
	if !exists {
		return ports.ErrLifeAreaNotFound
	}

	if stored.Revision() != expectedRevision {
		return ports.ErrLifeAreaRevisionConflict
	}

	copy, err := cloneLifeArea(area)
	if err != nil {
		return err
	}

	r.items[area.ID()] = copy
	return nil
}

var _ ports.Repository = (*lifeAreaMemoryRepository)(nil)
var _ sharedclock.Clock = lifeAreaFixedClock{}

func newLifeAreaTestService(
	t *testing.T,
	now time.Time,
) (*Service, *lifeAreaMemoryRepository) {
	t.Helper()

	repository := newLifeAreaMemoryRepository()

	service, err := NewService(
		repository,
		lifeAreaFixedClock{now: now},
	)
	if err != nil {
		t.Fatalf("construct life area service: %v", err)
	}

	return service, repository
}

func TestNewLifeAreaServiceRequiresDependencies(t *testing.T) {
	now := time.Date(
		2026, time.December, 2,
		10, 0, 0, 0, time.UTC,
	)

	if _, err := NewService(
		nil,
		lifeAreaFixedClock{now: now},
	); err == nil {
		t.Fatal("expected repository validation error")
	}

	if _, err := NewService(
		newLifeAreaMemoryRepository(),
		nil,
	); err == nil {
		t.Fatal("expected clock validation error")
	}
}

func TestCreateAndRetrieveLifeArea(t *testing.T) {
	now := time.Date(
		2026, time.December, 2,
		10, 0, 0, 0, time.UTC,
	)

	service, _ := newLifeAreaTestService(t, now)

	created, err := service.CreateLifeArea(
		context.Background(),
		CreateLifeAreaCommand{
			Name:        "Education",
			Description: "Academic development",
			Color:       "#2563EB",
			SortOrder:   10,
		},
	)
	if err != nil {
		t.Fatalf("create life area: %v", err)
	}

	loaded, err := service.GetLifeArea(
		context.Background(),
		created.ID(),
	)
	if err != nil {
		t.Fatalf("retrieve life area: %v", err)
	}

	if loaded.ID() != created.ID() {
		t.Fatal("retrieved life area ID differs")
	}

	if loaded.Name() != "Education" {
		t.Fatalf("name = %q", loaded.Name())
	}

	if loaded.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", loaded.Revision())
	}
}

func TestUpdateLifeArea(t *testing.T) {
	now := time.Date(
		2026, time.December, 2,
		10, 0, 0, 0, time.UTC,
	)

	service, _ := newLifeAreaTestService(t, now)

	created, err := service.CreateLifeArea(
		context.Background(),
		CreateLifeAreaCommand{
			Name: "Education",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	updated, err := service.UpdateLifeArea(
		context.Background(),
		UpdateLifeAreaCommand{
			LifeAreaID:       created.ID(),
			ExpectedRevision: 1,
			Name:             "Career",
			Description:      "Professional growth",
			Color:            "#16A34A",
			SortOrder:        20,
		},
	)
	if err != nil {
		t.Fatalf("update life area: %v", err)
	}

	if updated.Name() != "Career" {
		t.Fatalf("name = %q, want Career", updated.Name())
	}

	if updated.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", updated.Revision())
	}
}

func TestUpdateLifeAreaRejectsStaleRevision(t *testing.T) {
	now := time.Date(
		2026, time.December, 2,
		10, 0, 0, 0, time.UTC,
	)

	service, _ := newLifeAreaTestService(t, now)

	created, err := service.CreateLifeArea(
		context.Background(),
		CreateLifeAreaCommand{Name: "Education"},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.UpdateLifeArea(
		context.Background(),
		UpdateLifeAreaCommand{
			LifeAreaID:       created.ID(),
			ExpectedRevision: 2,
			Name:             "Career",
		},
	)

	if !errors.Is(err, ports.ErrLifeAreaRevisionConflict) {
		t.Fatalf(
			"got %v, want ErrLifeAreaRevisionConflict",
			err,
		)
	}
}

func TestArchiveAndRestoreLifeArea(t *testing.T) {
	now := time.Date(
		2026, time.December, 2,
		10, 0, 0, 0, time.UTC,
	)

	service, _ := newLifeAreaTestService(t, now)

	created, err := service.CreateLifeArea(
		context.Background(),
		CreateLifeAreaCommand{Name: "Education"},
	)
	if err != nil {
		t.Fatal(err)
	}

	archived, err := service.ArchiveLifeArea(
		context.Background(),
		ArchiveLifeAreaCommand{
			LifeAreaID:       created.ID(),
			ExpectedRevision: 1,
		},
	)
	if err != nil {
		t.Fatalf("archive life area: %v", err)
	}

	if !archived.IsArchived() {
		t.Fatal("life area should be archived")
	}

	if archived.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", archived.Revision())
	}

	restored, err := service.RestoreLifeArea(
		context.Background(),
		RestoreLifeAreaCommand{
			LifeAreaID:       created.ID(),
			ExpectedRevision: 2,
		},
	)
	if err != nil {
		t.Fatalf("restore life area: %v", err)
	}

	if restored.IsArchived() {
		t.Fatal("life area should be restored")
	}

	if restored.Revision() != 3 {
		t.Fatalf("revision = %d, want 3", restored.Revision())
	}
}

func TestUpdateArchivedLifeAreaIsRejected(t *testing.T) {
	now := time.Date(
		2026, time.December, 2,
		10, 0, 0, 0, time.UTC,
	)

	service, _ := newLifeAreaTestService(t, now)

	created, err := service.CreateLifeArea(
		context.Background(),
		CreateLifeAreaCommand{Name: "Education"},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.ArchiveLifeArea(
		context.Background(),
		ArchiveLifeAreaCommand{
			LifeAreaID:       created.ID(),
			ExpectedRevision: 1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.UpdateLifeArea(
		context.Background(),
		UpdateLifeAreaCommand{
			LifeAreaID:       created.ID(),
			ExpectedRevision: 2,
			Name:             "Career",
		},
	)

	if !errors.Is(err, domain.ErrLifeAreaArchived) {
		t.Fatalf("got %v, want ErrLifeAreaArchived", err)
	}
}

func TestListLifeAreasValidatesPagination(t *testing.T) {
	now := time.Date(
		2026, time.December, 2,
		10, 0, 0, 0, time.UTC,
	)

	service, _ := newLifeAreaTestService(t, now)

	_, err := service.ListLifeAreas(
		context.Background(),
		ListLifeAreasQuery{
			Limit: 201,
		},
	)

	if err == nil {
		t.Fatal("expected page size validation error")
	}
}

func TestListLifeAreasRejectsNegativeOffset(t *testing.T) {
	now := time.Date(
		2026, time.December, 2,
		10, 0, 0, 0, time.UTC,
	)

	service, _ := newLifeAreaTestService(t, now)

	_, err := service.ListLifeAreas(
		context.Background(),
		ListLifeAreasQuery{
			Offset: -1,
		},
	)

	if err == nil {
		t.Fatal("expected offset validation error")
	}
}
