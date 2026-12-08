package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func (r *taskServiceMemoryRepository) List(
	ctx context.Context,
	options ports.TaskListOptions,
) ([]*domain.Task, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.Task, 0)

	for _, stored := range r.tasks {
		task, err := domain.ReconstituteTask(stored.Snapshot())
		if err != nil {
			return nil, err
		}

		if task.IsArchived() && !options.IncludeArchived {
			continue
		}
		if options.ProjectID != nil && !equalTaskListUUID(task.ProjectID(), options.ProjectID) {
			continue
		}
		if options.LifeAreaID != nil && !equalTaskListUUID(task.LifeAreaID(), options.LifeAreaID) {
			continue
		}
		if options.ParentTaskID != nil && !equalTaskListUUID(task.ParentTaskID(), options.ParentTaskID) {
			continue
		}
		if options.Status != nil && task.Status() != *options.Status {
			continue
		}
		if options.Type != nil && task.Type() != *options.Type {
			continue
		}

		result = append(result, task)
	}

	if options.Offset >= len(result) {
		return []*domain.Task{}, nil
	}

	result = result[options.Offset:]

	if len(result) > options.Limit {
		result = result[:options.Limit]
	}

	return result, nil
}

func equalTaskListUUID(left, right *id.UUID) bool {
	return left != nil && right != nil && *left == *right
}

func TestTaskServiceListTasksFiltersAndDefaultsPagination(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

	repository := newTaskServiceMemoryRepository()

	service, err := NewTaskService(
		repository,
		nil,
		nil,
		nil,
		taskServiceTestClock{now: now},
	)
	if err != nil {
		t.Fatal(err)
	}

	projectID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	firstID, err := id.NewUUIDv7At(now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	first, err := domain.NewTask(
		firstID,
		domain.TaskCreateParams{
			ProjectID: &projectID,
			Title:     "Filtered Task",
		},
		now.Add(time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := repository.Create(context.Background(), first); err != nil {
		t.Fatal(err)
	}

	secondID, err := id.NewUUIDv7At(now.Add(2 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	second, err := domain.NewTask(
		secondID,
		domain.TaskCreateParams{
			Title: "Unfiltered Task",
		},
		now.Add(2*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := repository.Create(context.Background(), second); err != nil {
		t.Fatal(err)
	}

	status := domain.TaskStatusReady

	items, err := service.ListTasks(
		context.Background(),
		ListTasksQuery{
			ProjectID: &projectID,
			Status:    &status,
		},
	)
	if err != nil {
		t.Fatalf("list Tasks: %v", err)
	}

	if len(items) != 1 || items[0].ID() != first.ID() {
		t.Fatalf("filtered Task list = %#v", items)
	}
}

func TestTaskServiceListTasksRejectsInvalidQueryAndCancellation(t *testing.T) {
	repository := newTaskServiceMemoryRepository()

	service, err := NewTaskService(
		repository,
		nil,
		nil,
		nil,
		taskServiceTestClock{
			now: time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := service.ListTasks(
		context.Background(),
		ListTasksQuery{Limit: 201},
	); err == nil {
		t.Fatal("expected oversized page to be rejected")
	}

	if _, err := service.ListTasks(
		context.Background(),
		ListTasksQuery{Offset: -1},
	); err == nil {
		t.Fatal("expected negative offset to be rejected")
	}

	invalidStatus := domain.TaskStatus("invalid")

	if _, err := service.ListTasks(
		context.Background(),
		ListTasksQuery{Status: &invalidStatus},
	); !errors.Is(err, domain.ErrInvalidTaskStatus) {
		t.Fatalf("got %v, want invalid Task status", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := service.ListTasks(ctx, ListTasksQuery{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context cancellation", err)
	}
}
