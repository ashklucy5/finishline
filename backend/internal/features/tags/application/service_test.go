package application

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tags/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tags/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type tagTestClock struct {
	now time.Time
}

func (c tagTestClock) Now() time.Time {
	return c.now
}

type memoryTagRepository struct {
	values map[id.UUID]*domain.Tag
}

func newMemoryTagRepository() *memoryTagRepository {
	return &memoryTagRepository{
		values: make(map[id.UUID]*domain.Tag),
	}
}

func (r *memoryTagRepository) Create(
	ctx context.Context,
	tag *domain.Tag,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	snapshot := tag.Snapshot()

	for _, existing := range r.values {
		if existing.Name() == snapshot.Name {
			return ports.ErrTagAlreadyExists
		}
	}

	copy, err := domain.ReconstituteTag(snapshot)
	if err != nil {
		return err
	}

	r.values[tag.ID()] = copy
	return nil
}

func (r *memoryTagRepository) FindByID(
	ctx context.Context,
	tagID id.UUID,
) (*domain.Tag, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tag, exists := r.values[tagID]
	if !exists {
		return nil, ports.ErrTagNotFound
	}

	return domain.ReconstituteTag(tag.Snapshot())
}

func (r *memoryTagRepository) List(
	ctx context.Context,
) ([]*domain.Tag, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.Tag, 0, len(r.values))

	for _, tag := range r.values {
		copy, err := domain.ReconstituteTag(tag.Snapshot())
		if err != nil {
			return nil, err
		}
		result = append(result, copy)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Name() < result[j].Name()
	})

	return result, nil
}

type memoryTaskTagKey struct {
	taskID id.UUID
	tagID  id.UUID
}

type memoryTaskTagRepository struct {
	tags  *memoryTagRepository
	links map[memoryTaskTagKey]struct{}
}

func newMemoryTaskTagRepository(
	tags *memoryTagRepository,
) *memoryTaskTagRepository {
	return &memoryTaskTagRepository{
		tags:  tags,
		links: make(map[memoryTaskTagKey]struct{}),
	}
}

func (r *memoryTaskTagRepository) Create(
	ctx context.Context,
	link *domain.TaskTagLink,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	key := memoryTaskTagKey{
		taskID: link.TaskID(),
		tagID:  link.TagID(),
	}

	if _, exists := r.links[key]; exists {
		return ports.ErrTaskTagAlreadyExists
	}

	if _, exists := r.tags.values[link.TagID()]; !exists {
		return ports.ErrTagNotFound
	}

	r.links[key] = struct{}{}
	return nil
}

func (r *memoryTaskTagRepository) Delete(
	ctx context.Context,
	taskID id.UUID,
	tagID id.UUID,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	key := memoryTaskTagKey{taskID: taskID, tagID: tagID}

	if _, exists := r.links[key]; !exists {
		return ports.ErrTaskTagNotFound
	}

	delete(r.links, key)
	return nil
}

func (r *memoryTaskTagRepository) ListTagsByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.Tag, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.Tag, 0)

	for key := range r.links {
		if key.taskID != taskID {
			continue
		}

		tag, err := r.tags.FindByID(ctx, key.tagID)
		if err != nil {
			return nil, err
		}
		result = append(result, tag)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Name() < result[j].Name()
	})

	return result, nil
}

func (r *memoryTaskTagRepository) ListTaskIDsByTagID(
	ctx context.Context,
	tagID id.UUID,
) ([]id.UUID, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]id.UUID, 0)

	for key := range r.links {
		if key.tagID == tagID {
			result = append(result, key.taskID)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].String() < result[j].String()
	})

	return result, nil
}

type memoryTaskReader struct {
	values map[id.UUID]ports.TaskReference
}

func (r *memoryTaskReader) FindTask(
	ctx context.Context,
	taskID id.UUID,
) (ports.TaskReference, error) {
	if err := ctx.Err(); err != nil {
		return ports.TaskReference{}, err
	}

	task, exists := r.values[taskID]
	if !exists {
		return ports.TaskReference{}, ports.ErrTaskNotFound
	}

	return task, nil
}

func newTagServiceFixture(
	t *testing.T,
) (*Service, *memoryTaskReader, time.Time) {
	t.Helper()

	now := time.Date(
		2026, 12, 4, 12, 0, 0, 0, time.UTC,
	)

	tagRepository := newMemoryTagRepository()
	linkRepository := newMemoryTaskTagRepository(tagRepository)
	taskReader := &memoryTaskReader{
		values: make(map[id.UUID]ports.TaskReference),
	}

	service, err := NewService(
		tagRepository,
		linkRepository,
		taskReader,
		tagTestClock{now: now},
	)
	if err != nil {
		t.Fatal(err)
	}

	return service, taskReader, now
}

func TestTagServiceCompleteWorkflow(t *testing.T) {
	ctx := context.Background()

	service, taskReader, now := newTagServiceFixture(t)

	taskID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	taskReader.values[taskID] = ports.TaskReference{
		ID: taskID,
	}

	research, err := service.CreateTag(
		ctx,
		CreateTagCommand{
			Name:  "Research",
			Color: "#2563EB",
		},
	)
	if err != nil {
		t.Fatalf("create Research Tag: %v", err)
	}

	education, err := service.CreateTag(
		ctx,
		CreateTagCommand{
			Name:  "Education",
			Color: "#16A34A",
		},
	)
	if err != nil {
		t.Fatalf("create Education Tag: %v", err)
	}

	if research.ID().IsZero() || education.ID().IsZero() {
		t.Fatal("Tag service generated a zero identifier")
	}

	tags, err := service.ListTags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 {
		t.Fatalf("Tag count = %d, want 2", len(tags))
	}

	if _, err := service.GetTag(ctx, research.ID()); err != nil {
		t.Fatal(err)
	}

	linkCommand := LinkTaskTagCommand{
		TaskID: taskID,
		TagID:  research.ID(),
	}

	if _, err := service.LinkTaskTag(ctx, linkCommand); err != nil {
		t.Fatalf("link Task to Research Tag: %v", err)
	}

	if _, err := service.LinkTaskTag(ctx, linkCommand); !errors.Is(err, ports.ErrTaskTagAlreadyExists) {
		t.Fatalf("duplicate link returned %v", err)
	}

	if _, err := service.LinkTaskTag(ctx, LinkTaskTagCommand{
		TaskID: taskID,
		TagID:  education.ID(),
	}); err != nil {
		t.Fatalf("link Task to Education Tag: %v", err)
	}

	taskTags, err := service.ListTaskTags(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(taskTags) != 2 {
		t.Fatalf("Task Tag count = %d, want 2", len(taskTags))
	}
	if taskTags[0].Name() != "Education" || taskTags[1].Name() != "Research" {
		t.Fatal("Task Tags were not returned in alphabetical order")
	}

	taskIDs, err := service.ListTasksByTag(ctx, research.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(taskIDs) != 1 || taskIDs[0] != taskID {
		t.Fatal("reverse Tag lookup did not return the associated Task")
	}

	if err := service.UnlinkTaskTag(
		ctx,
		UnlinkTaskTagCommand{
			TaskID: taskID,
			TagID:  research.ID(),
		},
	); err != nil {
		t.Fatalf("unlink Research Tag: %v", err)
	}

	taskTags, err = service.ListTaskTags(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(taskTags) != 1 || taskTags[0].ID() != education.ID() {
		t.Fatal("unlink did not preserve the other Task-Tag association")
	}

	if err := service.UnlinkTaskTag(
		ctx,
		UnlinkTaskTagCommand{
			TaskID: taskID,
			TagID:  research.ID(),
		},
	); !errors.Is(err, ports.ErrTaskTagNotFound) {
		t.Fatalf("second unlink returned %v", err)
	}
}

func TestTagServiceRejectsArchivedAndMissingTasks(t *testing.T) {
	ctx := context.Background()
	service, taskReader, now := newTagServiceFixture(t)

	tag, err := service.CreateTag(
		ctx,
		CreateTagCommand{Name: "Important"},
	)
	if err != nil {
		t.Fatal(err)
	}

	archivedTaskID, err := id.NewUUIDv7At(now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	taskReader.values[archivedTaskID] = ports.TaskReference{
		ID:       archivedTaskID,
		Archived: true,
	}

	_, err = service.LinkTaskTag(
		ctx,
		LinkTaskTagCommand{
			TaskID: archivedTaskID,
			TagID:  tag.ID(),
		},
	)
	if !errors.Is(err, ports.ErrTaskArchived) {
		t.Fatalf("archived Task link returned %v", err)
	}

	missingTaskID, err := id.NewUUIDv7At(now.Add(2 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.LinkTaskTag(
		ctx,
		LinkTaskTagCommand{
			TaskID: missingTaskID,
			TagID:  tag.ID(),
		},
	)
	if !errors.Is(err, ports.ErrTaskNotFound) {
		t.Fatalf("missing Task link returned %v", err)
	}

	missingTagID, err := id.NewUUIDv7At(now.Add(3 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	activeTaskID, err := id.NewUUIDv7At(now.Add(4 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	taskReader.values[activeTaskID] = ports.TaskReference{ID: activeTaskID}

	_, err = service.LinkTaskTag(
		ctx,
		LinkTaskTagCommand{
			TaskID: activeTaskID,
			TagID:  missingTagID,
		},
	)
	if !errors.Is(err, ports.ErrTagNotFound) {
		t.Fatalf("missing Tag link returned %v", err)
	}
}

func TestTagServiceRejectsInvalidAndCancelledRequests(t *testing.T) {
	service, _, now := newTagServiceFixture(t)

	if _, err := service.CreateTag(
		context.Background(),
		CreateTagCommand{Name: "   "},
	); !errors.Is(err, domain.ErrTagNameRequired) {
		t.Fatalf("empty Tag name returned %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := service.ListTags(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled list returned %v", err)
	}

	_ = now
}

var (
	_ ports.TagRepository     = (*memoryTagRepository)(nil)
	_ ports.TaskTagRepository = (*memoryTaskTagRepository)(nil)
	_ ports.TaskReader        = (*memoryTaskReader)(nil)
	_ sharedclock.Clock       = tagTestClock{}
)
