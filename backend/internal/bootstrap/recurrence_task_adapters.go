package bootstrap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	recurrenceports "github.com/ashklucy5/finishline/backend/internal/features/recurrence/ports"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	taskports "github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// recurrenceTaskReaderAdapter exposes the existing Task service through
// the recurrence feature's read-only template contract.
type recurrenceTaskReaderAdapter struct {
	service taskmodule.Service
}

func (a recurrenceTaskReaderAdapter) FindTask(
	ctx context.Context,
	taskID id.UUID,
) (recurrenceports.TaskTemplate, error) {
	if a.service == nil {
		return recurrenceports.TaskTemplate{}, errors.New(
			"Task service is required for recurrence",
		)
	}

	task, err := a.service.GetTask(ctx, taskID)
	if errors.Is(err, taskports.ErrTaskNotFound) {
		return recurrenceports.TaskTemplate{}, recurrenceports.ErrTaskNotFound
	}
	if err != nil {
		return recurrenceports.TaskTemplate{}, fmt.Errorf(
			"read recurrence template Task: %w",
			err,
		)
	}

	if task == nil || task.ID() != taskID {
		return recurrenceports.TaskTemplate{}, recurrenceports.ErrTaskNotFound
	}

	snapshot := task.Snapshot()

	var estimate *recurrenceports.TaskEstimate

	if snapshot.Estimate != nil {
		estimate = &recurrenceports.TaskEstimate{
			MinimumMinutes: cloneRecurrenceInt(snapshot.Estimate.MinimumMinutes),
			LikelyMinutes:  cloneRecurrenceInt(snapshot.Estimate.LikelyMinutes),
			MaximumMinutes: cloneRecurrenceInt(snapshot.Estimate.MaximumMinutes),
		}
	}

	return recurrenceports.TaskTemplate{
		ID:           snapshot.ID,
		ProjectID:    cloneRecurrenceID(snapshot.ProjectID),
		LifeAreaID:   cloneRecurrenceID(snapshot.LifeAreaID),
		MilestoneID:  cloneRecurrenceID(snapshot.MilestoneID),
		ParentTaskID: cloneRecurrenceID(snapshot.ParentTaskID),
		Title:        snapshot.Title,
		Description:  snapshot.Description,
		Type:         string(snapshot.Type),
		Priority:     int(snapshot.Priority),
		Estimate:     estimate,
		Archived:     task.IsArchived(),
	}, nil
}

// recurrenceTaskTransactionalWriterAdapter persists an occurrence Task
// using the transaction owned by the recurrence repository.
//
// It reuses the existing Task domain constructor and SQLite persistence
// mapping. It does not create another Task persistence implementation.
type recurrenceTaskTransactionalWriterAdapter struct{}

func (recurrenceTaskTransactionalWriterAdapter) CreateInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	value recurrenceports.OccurrenceTask,
) error {
	if tx == nil {
		return errors.New("Task transaction is required")
	}

	if value.CreatedAt.IsZero() ||
		value.UpdatedAt.IsZero() ||
		!value.CreatedAt.Equal(value.UpdatedAt) {
		return taskdomain.ErrInvalidTaskTimestamp
	}

	estimate, err := recurrenceDurationEstimate(value.Estimate)
	if err != nil {
		return err
	}

	task, err := taskdomain.NewTask(
		value.ID,
		taskdomain.TaskCreateParams{
			ProjectID:    cloneRecurrenceID(value.ProjectID),
			LifeAreaID:   cloneRecurrenceID(value.LifeAreaID),
			MilestoneID:  cloneRecurrenceID(value.MilestoneID),
			ParentTaskID: cloneRecurrenceID(value.ParentTaskID),
			Title:        value.Title,
			Description:  value.Description,
			Type:         taskdomain.TaskType(value.Type),
			Priority:     taskdomain.TaskPriority(value.Priority),
			Estimate:     estimate,
			Deadline:     nil,
		},
		value.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf(
			"construct recurrence occurrence Task: %w",
			err,
		)
	}

	return tasksqlite.CreateInTransaction(ctx, tx, task)
}

func recurrenceDurationEstimate(
	value *recurrenceports.TaskEstimate,
) (*taskdomain.DurationEstimate, error) {
	if value == nil {
		return nil, nil
	}

	if value.MinimumMinutes != nil || value.MaximumMinutes != nil {
		if value.MinimumMinutes == nil ||
			value.LikelyMinutes == nil ||
			value.MaximumMinutes == nil {
			return nil, taskdomain.ErrInvalidDurationEstimate
		}

		return taskdomain.NewDurationEstimate(
			*value.MinimumMinutes,
			*value.LikelyMinutes,
			*value.MaximumMinutes,
		)
	}

	if value.LikelyMinutes != nil {
		return taskdomain.NewLikelyDurationEstimate(
			*value.LikelyMinutes,
		)
	}

	return nil, taskdomain.ErrInvalidDurationEstimate
}

func cloneRecurrenceID(value *id.UUID) *id.UUID {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}

func cloneRecurrenceInt(value *int) *int {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}

var (
	_ recurrenceports.TaskReader = recurrenceTaskReaderAdapter{}

	_ recurrenceports.TaskTransactionalWriter = recurrenceTaskTransactionalWriterAdapter{}
)
