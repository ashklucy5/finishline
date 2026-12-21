package application

import (
	"context"
	"errors"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/calendar/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type calendarTestClock struct {
	now time.Time
}

func (c *calendarTestClock) Now() time.Time {
	return c.now
}

type calendarMemoryRepository struct {
	mu     sync.Mutex
	blocks map[id.UUID]*domain.CalendarBlock
	saves  int
}

func newCalendarMemoryRepository() *calendarMemoryRepository {
	return &calendarMemoryRepository{
		blocks: make(map[id.UUID]*domain.CalendarBlock),
	}
}

func (r *calendarMemoryRepository) Create(
	_ context.Context,
	block *domain.CalendarBlock,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.blocks[block.ID()]; exists {
		return errors.New("duplicate calendar block")
	}

	r.blocks[block.ID()] = block.Clone()
	return nil
}

func (r *calendarMemoryRepository) FindByID(
	_ context.Context,
	blockID id.UUID,
) (*domain.CalendarBlock, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	block, exists := r.blocks[blockID]
	if !exists {
		return nil, ports.ErrCalendarBlockNotFound
	}

	return block.Clone(), nil
}

func (r *calendarMemoryRepository) List(
	_ context.Context,
	options ports.ListOptions,
) ([]*domain.CalendarBlock, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	result := make([]*domain.CalendarBlock, 0)

	for _, block := range r.blocks {
		if block.IsArchived() && !options.IncludeArchived {
			continue
		}

		if options.BlockType != nil &&
			block.BlockType() != *options.BlockType {
			continue
		}

		if options.WindowStart != nil &&
			!block.OverlapsInterval(
				*options.WindowStart,
				*options.WindowEnd,
			) {
			continue
		}

		result = append(result, block.Clone())
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].StartAt().Equal(result[j].StartAt()) {
			return result[i].ID().String() < result[j].ID().String()
		}
		return result[i].StartAt().Before(result[j].StartAt())
	})

	if options.Offset >= len(result) {
		return []*domain.CalendarBlock{}, nil
	}

	result = result[options.Offset:]

	if len(result) > options.Limit {
		result = result[:options.Limit]
	}

	return result, nil
}

func (r *calendarMemoryRepository) Save(
	_ context.Context,
	block *domain.CalendarBlock,
	expectedRevision int64,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	current, exists := r.blocks[block.ID()]
	if !exists {
		return ports.ErrCalendarBlockNotFound
	}

	if current.Revision() != expectedRevision {
		return ports.ErrCalendarBlockRevisionConflict
	}

	r.blocks[block.ID()] = block.Clone()
	r.saves++

	return nil
}

func newCalendarServiceForTest(
	t *testing.T,
) (*Service, *calendarMemoryRepository, *calendarTestClock) {
	t.Helper()

	clock := &calendarTestClock{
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

	repository := newCalendarMemoryRepository()

	service, err := NewService(repository, clock)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	return service, repository, clock
}

func calendarCreateCommand(
	start time.Time,
	end time.Time,
) CreateCalendarBlockCommand {
	return CreateCalendarBlockCommand{
		Title:       "Doctor appointment",
		Description: "Annual checkup",
		BlockType:   domain.CalendarBlockTypeExternalCommitment,
		Source:      domain.CalendarBlockSourceManual,
		StartAt:     start,
		EndAt:       end,
		TimeZone:    "Asia/Tokyo",
	}
}

func TestNewCalendarServiceRequiresDependencies(t *testing.T) {
	clock := &calendarTestClock{now: time.Now().UTC()}
	repository := newCalendarMemoryRepository()

	if _, err := NewService(nil, clock); err == nil {
		t.Fatal("nil repository should be rejected")
	}

	if _, err := NewService(repository, nil); err == nil {
		t.Fatal("nil clock should be rejected")
	}
}

func TestCreateAndGetCalendarBlock(t *testing.T) {
	service, _, clock := newCalendarServiceForTest(t)
	ctx := context.Background()

	start := clock.now.Add(time.Hour)
	end := start.Add(time.Hour)

	block, err := service.CreateCalendarBlock(
		ctx,
		calendarCreateCommand(start, end),
	)
	if err != nil {
		t.Fatalf("CreateCalendarBlock: %v", err)
	}

	if block.ID().IsZero() {
		t.Fatal("created calendar block has zero ID")
	}
	if block.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", block.Revision())
	}

	stored, err := service.GetCalendarBlock(ctx, block.ID())
	if err != nil {
		t.Fatalf("GetCalendarBlock: %v", err)
	}

	if stored.ID() != block.ID() ||
		stored.Title() != block.Title() ||
		stored.BlockType() != block.BlockType() {
		t.Fatal("calendar block persistence round-trip mismatch")
	}
}

func TestUpdateCalendarBlockUsesOptimisticRevision(t *testing.T) {
	service, _, clock := newCalendarServiceForTest(t)
	ctx := context.Background()

	start := clock.now.Add(time.Hour)
	end := start.Add(time.Hour)

	block, err := service.CreateCalendarBlock(
		ctx,
		calendarCreateCommand(start, end),
	)
	if err != nil {
		t.Fatal(err)
	}

	clock.now = clock.now.Add(time.Minute)

	command := UpdateCalendarBlockCommand{
		BlockID:          block.ID(),
		ExpectedRevision: 1,
		Title:            "Rescheduled appointment",
		Description:      "Updated appointment",
		BlockType:        domain.CalendarBlockTypeExternalCommitment,
		Source:           domain.CalendarBlockSourceManual,
		StartAt:          start.Add(time.Hour),
		EndAt:            end.Add(time.Hour),
		TimeZone:         "Asia/Tokyo",
	}

	updated, err := service.UpdateCalendarBlock(ctx, command)
	if err != nil {
		t.Fatalf("UpdateCalendarBlock: %v", err)
	}

	if updated.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", updated.Revision())
	}
	if updated.Title() != "Rescheduled appointment" {
		t.Fatalf("title = %q", updated.Title())
	}

	_, err = service.UpdateCalendarBlock(ctx, command)
	if !errors.Is(err, ports.ErrCalendarBlockRevisionConflict) {
		t.Fatalf("stale update error = %v", err)
	}
}

func TestNoOpCalendarBlockUpdateDoesNotIncrementRevision(t *testing.T) {
	service, repository, clock := newCalendarServiceForTest(t)
	ctx := context.Background()

	start := clock.now.Add(time.Hour)
	end := start.Add(time.Hour)

	block, err := service.CreateCalendarBlock(
		ctx,
		calendarCreateCommand(start, end),
	)
	if err != nil {
		t.Fatal(err)
	}

	command := UpdateCalendarBlockCommand{
		BlockID:          block.ID(),
		ExpectedRevision: 1,
		Title:            block.Title(),
		Description:      block.Description(),
		BlockType:        block.BlockType(),
		Source:           block.Source(),
		StartAt:          block.StartAt(),
		EndAt:            block.EndAt(),
		TimeZone:         block.TimeZone(),
	}

	updated, err := service.UpdateCalendarBlock(ctx, command)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Revision() != 1 {
		t.Fatalf("no-op revision = %d, want 1", updated.Revision())
	}
	if repository.saves != 0 {
		t.Fatalf("repository saves = %d, want 0", repository.saves)
	}
}

func TestArchiveAndRestoreCalendarBlock(t *testing.T) {
	service, _, clock := newCalendarServiceForTest(t)
	ctx := context.Background()

	start := clock.now.Add(time.Hour)
	end := start.Add(time.Hour)

	block, err := service.CreateCalendarBlock(
		ctx,
		calendarCreateCommand(start, end),
	)
	if err != nil {
		t.Fatal(err)
	}

	clock.now = clock.now.Add(time.Minute)

	archived, err := service.ArchiveCalendarBlock(
		ctx,
		ArchiveCalendarBlockCommand{
			BlockID:          block.ID(),
			ExpectedRevision: 1,
		},
	)
	if err != nil {
		t.Fatalf("ArchiveCalendarBlock: %v", err)
	}

	if !archived.IsArchived() || archived.Revision() != 2 {
		t.Fatal("archive state or revision incorrect")
	}

	active, err := service.ListCalendarBlocks(
		ctx,
		ListCalendarBlocksQuery{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatalf("active count = %d, want 0", len(active))
	}

	all, err := service.ListCalendarBlocks(
		ctx,
		ListCalendarBlocksQuery{
			IncludeArchived: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || !all[0].IsArchived() {
		t.Fatal("archived block not returned when requested")
	}

	clock.now = clock.now.Add(time.Minute)

	restored, err := service.RestoreCalendarBlock(
		ctx,
		RestoreCalendarBlockCommand{
			BlockID:          block.ID(),
			ExpectedRevision: 2,
		},
	)
	if err != nil {
		t.Fatalf("RestoreCalendarBlock: %v", err)
	}

	if restored.IsArchived() || restored.Revision() != 3 {
		t.Fatal("restore state or revision incorrect")
	}
}

func TestListCalendarBlocksValidatesWindowAndPagination(t *testing.T) {
	service, _, clock := newCalendarServiceForTest(t)
	ctx := context.Background()

	start := clock.now
	end := start.Add(time.Hour)

	cases := []struct {
		name  string
		query ListCalendarBlocksQuery
		want  error
	}{
		{
			name: "missing window end",
			query: ListCalendarBlocksQuery{
				WindowStart: &start,
			},
			want: ErrInvalidCalendarBlockQueryWindow,
		},
		{
			name: "reversed window",
			query: ListCalendarBlocksQuery{
				WindowStart: &end,
				WindowEnd:   &start,
			},
			want: ErrInvalidCalendarBlockQueryWindow,
		},
		{
			name: "page size too high",
			query: ListCalendarBlocksQuery{
				Limit: 201,
			},
			want: ErrCalendarBlockPageSize,
		},
		{
			name: "negative offset",
			query: ListCalendarBlocksQuery{
				Offset: -1,
			},
			want: ErrCalendarBlockOffset,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			_, err := service.ListCalendarBlocks(ctx, test.query)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestCalendarServiceHonorsCanceledContext(t *testing.T) {
	service, _, clock := newCalendarServiceForTest(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := clock.now.Add(time.Hour)

	if _, err := service.CreateCalendarBlock(
		ctx,
		calendarCreateCommand(start, start.Add(time.Hour)),
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("create error = %v, want context.Canceled", err)
	}
}
