package application

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type historyRepositoryFake struct {
	taskEvents    []*domain.Event
	projectEvents []*domain.Event
	taskErr       error
	projectErr    error
	taskID        id.UUID
	projectID     id.UUID
	taskLimit     int
	taskOffset    int
	projectLimit  int
	projectOffset int
}

func (r *historyRepositoryFake) ListTaskEvents(
	_ context.Context,
	taskID id.UUID,
	limit, offset int,
) ([]*domain.Event, error) {
	r.taskID = taskID
	r.taskLimit = limit
	r.taskOffset = offset
	return r.taskEvents, r.taskErr
}

func (r *historyRepositoryFake) ListProjectEvents(
	_ context.Context,
	projectID id.UUID,
	limit, offset int,
) ([]*domain.Event, error) {
	r.projectID = projectID
	r.projectLimit = limit
	r.projectOffset = offset
	return r.projectEvents, r.projectErr
}

type historyProjectReaderFake struct {
	err error
	id  id.UUID
}

func (r *historyProjectReaderFake) ValidateProject(
	_ context.Context,
	projectID id.UUID,
) error {
	r.id = projectID
	return r.err
}

type historyTaskReaderFake struct {
	err error
	id  id.UUID
}

func (r *historyTaskReaderFake) ValidateTask(
	_ context.Context,
	taskID id.UUID,
) error {
	r.id = taskID
	return r.err
}

func newHistoryServiceForTest(
	t *testing.T,
) (
	*Service,
	*historyRepositoryFake,
	*historyProjectReaderFake,
	*historyTaskReaderFake,
) {
	t.Helper()

	repository := &historyRepositoryFake{}
	projects := &historyProjectReaderFake{}
	tasks := &historyTaskReaderFake{}

	service, err := NewService(repository, projects, tasks)
	if err != nil {
		t.Fatalf("NewService() error: %v", err)
	}

	return service, repository, projects, tasks
}

func newHistoryTestID(t *testing.T) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7()
	if err != nil {
		t.Fatalf("generate UUID: %v", err)
	}

	return value
}

func newHistoryTestEvent(
	t *testing.T,
	aggregateType domain.AggregateType,
	aggregateID id.UUID,
) *domain.Event {
	t.Helper()

	eventID := newHistoryTestID(t)

	event, err := domain.Reconstitute(domain.Snapshot{
		ID:             eventID,
		AggregateType:  aggregateType,
		AggregateID:    aggregateID,
		EventType:      string(aggregateType) + ".created",
		EventVersion:   1,
		SourceRevision: 1,
		Payload:        json.RawMessage(`{"schema_version":1,"title":"Test event"}`),
		OccurredAt:     time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Reconstitute() error: %v", err)
	}

	return event
}

func TestNewServiceRequiresDependencies(t *testing.T) {
	repository := &historyRepositoryFake{}
	projects := &historyProjectReaderFake{}
	tasks := &historyTaskReaderFake{}

	if _, err := NewService(nil, projects, tasks); err == nil {
		t.Fatal("NewService() accepted a nil repository")
	}

	if _, err := NewService(repository, nil, tasks); err == nil {
		t.Fatal("NewService() accepted a nil Project reader")
	}

	if _, err := NewService(repository, projects, nil); err == nil {
		t.Fatal("NewService() accepted a nil Task reader")
	}
}

func TestListTaskHistoryUsesDefaultPagination(t *testing.T) {
	service, repository, projects, tasks := newHistoryServiceForTest(t)

	taskID := newHistoryTestID(t)
	event := newHistoryTestEvent(t, domain.AggregateTask, taskID)
	repository.taskEvents = []*domain.Event{event}

	result, err := service.ListTaskHistory(
		context.Background(), taskID, 0, 0,
	)
	if err != nil {
		t.Fatalf("ListTaskHistory() error: %v", err)
	}

	if len(result) != 1 || result[0] != event {
		t.Fatal("unexpected Task history events")
	}

	if repository.taskID != taskID {
		t.Fatal("Task ID was not forwarded")
	}

	if repository.taskLimit != defaultHistoryPageSize {
		t.Fatalf("limit = %d, want %d",
			repository.taskLimit, defaultHistoryPageSize)
	}

	if repository.taskOffset != 0 {
		t.Fatalf("offset = %d, want 0", repository.taskOffset)
	}

	if tasks.id != taskID {
		t.Fatal("Task reader received wrong ID")
	}

	if projects.id != (id.UUID{}) {
		t.Fatal("Project reader should not be called")
	}
}

func TestListTaskHistoryUsesRequestedPagination(t *testing.T) {
	service, repository, _, _ := newHistoryServiceForTest(t)

	taskID := newHistoryTestID(t)

	_, err := service.ListTaskHistory(
		context.Background(), taskID, 25, 50,
	)
	if err != nil {
		t.Fatalf("ListTaskHistory() error: %v", err)
	}

	if repository.taskLimit != 25 || repository.taskOffset != 50 {
		t.Fatalf("pagination = %d/%d, want 25/50",
			repository.taskLimit, repository.taskOffset)
	}
}

func TestListTaskHistoryRejectsInvalidTaskID(t *testing.T) {
	service, repository, _, _ := newHistoryServiceForTest(t)

	_, err := service.ListTaskHistory(
		context.Background(), id.UUID{}, 10, 0,
	)
	if err == nil {
		t.Fatal("zero Task ID was accepted")
	}

	if repository.taskLimit != 0 {
		t.Fatal("repository should not be called")
	}
}

func TestListTaskHistoryRejectsInvalidPagination(t *testing.T) {
	tests := []struct {
		name   string
		limit  int
		offset int
	}{
		{name: "negative limit", limit: -1},
		{name: "limit too large", limit: 201},
		{name: "negative offset", limit: 10, offset: -1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, repository, _, _ := newHistoryServiceForTest(t)

			_, err := service.ListTaskHistory(
				context.Background(),
				newHistoryTestID(t),
				test.limit,
				test.offset,
			)
			if err == nil {
				t.Fatal("invalid pagination was accepted")
			}

			if repository.taskLimit != 0 {
				t.Fatal("repository should not be called")
			}
		})
	}
}

func TestListTaskHistoryPropagatesErrors(t *testing.T) {
	service, repository, _, tasks := newHistoryServiceForTest(t)

	readerErr := errors.New("Task validation failed")
	tasks.err = readerErr

	_, err := service.ListTaskHistory(
		context.Background(),
		newHistoryTestID(t),
		10,
		0,
	)
	if !errors.Is(err, readerErr) {
		t.Fatalf("error = %v, want reader error", err)
	}

	repositoryErr := errors.New("history database failed")
	tasks.err = nil
	repository.taskErr = repositoryErr

	_, err = service.ListTaskHistory(
		context.Background(),
		newHistoryTestID(t),
		10,
		0,
	)
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("error = %v, want repository error", err)
	}
}

func TestListProjectHistoryReturnsEvents(t *testing.T) {
	service, repository, projects, tasks := newHistoryServiceForTest(t)

	projectID := newHistoryTestID(t)
	taskID := newHistoryTestID(t)

	projectEvent := newHistoryTestEvent(
		t, domain.AggregateProject, projectID,
	)
	taskEvent := newHistoryTestEvent(
		t, domain.AggregateTask, taskID,
	)

	repository.projectEvents = []*domain.Event{
		projectEvent,
		taskEvent,
	}

	result, err := service.ListProjectHistory(
		context.Background(), projectID, 20, 10,
	)
	if err != nil {
		t.Fatalf("ListProjectHistory() error: %v", err)
	}

	if len(result) != 2 ||
		result[0] != projectEvent ||
		result[1] != taskEvent {
		t.Fatal("unexpected Project history events")
	}

	if repository.projectID != projectID {
		t.Fatal("Project ID was not forwarded")
	}

	if repository.projectLimit != 20 ||
		repository.projectOffset != 10 {
		t.Fatal("requested pagination was not forwarded")
	}

	if projects.id != projectID {
		t.Fatal("Project reader received wrong ID")
	}

	if tasks.id != (id.UUID{}) {
		t.Fatal("Task reader should not be called")
	}
}

func TestListProjectHistoryRejectsInvalidProjectID(t *testing.T) {
	service, repository, _, _ := newHistoryServiceForTest(t)

	_, err := service.ListProjectHistory(
		context.Background(), id.UUID{}, 10, 0,
	)
	if err == nil {
		t.Fatal("zero Project ID was accepted")
	}

	if repository.projectLimit != 0 {
		t.Fatal("repository should not be called")
	}
}

func TestListProjectHistoryPropagatesValidationError(t *testing.T) {
	service, repository, projects, _ := newHistoryServiceForTest(t)

	expected := errors.New("Project does not exist")
	projects.err = expected

	_, err := service.ListProjectHistory(
		context.Background(),
		newHistoryTestID(t),
		10,
		0,
	)
	if !errors.Is(err, expected) {
		t.Fatalf("error = %v, want Project validation error", err)
	}

	if repository.projectLimit != 0 {
		t.Fatal("repository should not be called")
	}
}

func TestHistoryServicesRespectCancelledContext(t *testing.T) {
	service, repository, _, _ := newHistoryServiceForTest(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := service.ListTaskHistory(
		ctx, newHistoryTestID(t), 10, 0,
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("Task history error = %v", err)
	}

	if _, err := service.ListProjectHistory(
		ctx, newHistoryTestID(t), 10, 0,
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("Project history error = %v", err)
	}

	if repository.taskLimit != 0 ||
		repository.projectLimit != 0 {
		t.Fatal("repository should not be called")
	}
}
