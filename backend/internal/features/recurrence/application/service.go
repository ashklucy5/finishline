package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Service struct {
	repository ports.Repository
	tasks      ports.TaskReader
	taskWriter ports.TaskTransactionalWriter
	clock      sharedclock.Clock
}

func NewService(
	repository ports.Repository,
	taskReader ports.TaskReader,
	taskWriter ports.TaskTransactionalWriter,
	clock sharedclock.Clock,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New("recurrence repository is required")
	}
	if taskReader == nil {
		return nil, errors.New("recurrence Task reader is required")
	}
	if taskWriter == nil {
		return nil, errors.New("transactional Task writer is required")
	}
	if clock == nil {
		return nil, errors.New("recurrence clock is required")
	}

	return &Service{
		repository: repository,
		tasks:      taskReader,
		taskWriter: taskWriter,
		clock:      clock,
	}, nil
}

func (s *Service) CreateSeries(
	ctx context.Context,
	command CreateSeriesCommand,
) (*domain.RecurrenceSeries, error) {
	if err := validateRecurrenceContext(ctx); err != nil {
		return nil, err
	}
	if command.TemplateTaskID.IsZero() {
		return nil, domain.ErrInvalidTemplateTaskID
	}

	template, err := s.tasks.FindTask(ctx, command.TemplateTaskID)
	if err != nil {
		if errors.Is(err, ports.ErrTaskNotFound) {
			return nil, ports.ErrTemplateTaskNotFound
		}
		return nil, fmt.Errorf("validate recurrence template Task: %w", err)
	}
	if template.ID != command.TemplateTaskID {
		return nil, ports.ErrTemplateTaskNotFound
	}
	if template.Archived {
		return nil, ports.ErrTemplateTaskArchived
	}

	seriesID, err := id.NewUUIDv7()
	if err != nil {
		return nil, fmt.Errorf("generate recurrence series ID: %w", err)
	}

	series, err := domain.NewRecurrenceSeries(
		seriesID,
		domain.SeriesCreateParams{
			TemplateTaskID: command.TemplateTaskID,
			Rule:           command.Rule,
			Schedule:       command.Schedule,
		},
		s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}

	if err := s.repository.Create(ctx, series); err != nil {
		return nil, fmt.Errorf("create recurrence series: %w", err)
	}

	return series, nil
}

func (s *Service) GetSeries(
	ctx context.Context,
	seriesID id.UUID,
) (*domain.RecurrenceSeries, error) {
	if err := validateRecurrenceContext(ctx); err != nil {
		return nil, err
	}
	if seriesID.IsZero() {
		return nil, domain.ErrInvalidSeriesID
	}

	return s.repository.FindByID(ctx, seriesID)
}

func (s *Service) ListSeries(
	ctx context.Context,
) ([]*domain.RecurrenceSeries, error) {
	if err := validateRecurrenceContext(ctx); err != nil {
		return nil, err
	}
	return s.repository.List(ctx)
}

func (s *Service) PauseSeries(
	ctx context.Context,
	command SeriesCommand,
) (*domain.RecurrenceSeries, error) {
	return s.changeStatus(ctx, command, func(
		series *domain.RecurrenceSeries,
		now time.Time,
	) error {
		return series.Pause(now)
	})
}

func (s *Service) ResumeSeries(
	ctx context.Context,
	command SeriesCommand,
) (*domain.RecurrenceSeries, error) {
	return s.changeStatus(ctx, command, func(
		series *domain.RecurrenceSeries,
		now time.Time,
	) error {
		return series.Resume(now)
	})
}

func (s *Service) StopSeries(
	ctx context.Context,
	command SeriesCommand,
) (*domain.RecurrenceSeries, error) {
	return s.changeStatus(ctx, command, func(
		series *domain.RecurrenceSeries,
		now time.Time,
	) error {
		return series.Stop(now)
	})
}

func (s *Service) changeStatus(
	ctx context.Context,
	command SeriesCommand,
	mutate func(*domain.RecurrenceSeries, time.Time) error,
) (*domain.RecurrenceSeries, error) {
	if err := validateRecurrenceContext(ctx); err != nil {
		return nil, err
	}
	if command.SeriesID.IsZero() {
		return nil, domain.ErrInvalidSeriesID
	}
	if command.ExpectedRevision < 1 {
		return nil, domain.ErrInvalidSeriesRevision
	}

	series, err := s.repository.FindByID(ctx, command.SeriesID)
	if err != nil {
		return nil, err
	}
	if series.Revision() != command.ExpectedRevision {
		return nil, ports.ErrSeriesRevisionConflict
	}

	if err := mutate(series, s.clock.Now()); err != nil {
		return nil, err
	}

	if err := s.repository.Save(ctx, series, command.ExpectedRevision); err != nil {
		return nil, fmt.Errorf("save recurrence series state: %w", err)
	}

	return series, nil
}

func (s *Service) GenerateOccurrence(
	ctx context.Context,
	command GenerateOccurrenceCommand,
) (*domain.Occurrence, bool, error) {
	if err := validateRecurrenceContext(ctx); err != nil {
		return nil, false, err
	}
	if command.SeriesID.IsZero() {
		return nil, false, domain.ErrInvalidSeriesID
	}
	if command.ExpectedRevision < 1 {
		return nil, false, domain.ErrInvalidSeriesRevision
	}
	if command.OccurrenceKey == "" {
		return nil, false, domain.ErrInvalidOccurrenceKey
	}

	// An existing occurrence takes precedence over stale revision checks.
	existing, err := s.repository.FindOccurrence(
		ctx,
		command.SeriesID,
		command.OccurrenceKey,
	)
	if err == nil {
		return existing, false, nil
	}
	if !errors.Is(err, ports.ErrOccurrenceNotFound) {
		return nil, false, err
	}

	series, err := s.repository.FindByID(ctx, command.SeriesID)
	if err != nil {
		return nil, false, err
	}
	if series.Revision() != command.ExpectedRevision {
		return nil, false, ports.ErrSeriesRevisionConflict
	}

	slot, err := series.NextOccurrence()
	if err != nil {
		return nil, false, err
	}
	if slot.Key != command.OccurrenceKey {
		return nil, false, domain.ErrInvalidOccurrenceKey
	}

	template, err := s.tasks.FindTask(ctx, series.TemplateTaskID())
	if err != nil {
		if errors.Is(err, ports.ErrTaskNotFound) {
			return nil, false, ports.ErrTemplateTaskNotFound
		}
		return nil, false, fmt.Errorf("read recurrence template: %w", err)
	}
	if template.ID != series.TemplateTaskID() {
		return nil, false, ports.ErrTemplateTaskNotFound
	}
	if template.Archived {
		return nil, false, ports.ErrTemplateTaskArchived
	}

	now := s.clock.Now()

	taskID, err := id.NewUUIDv7()
	if err != nil {
		return nil, false, fmt.Errorf("generate occurrence Task ID: %w", err)
	}

	task := ports.OccurrenceTask{
		ID:           taskID,
		ProjectID:    cloneTaskID(template.ProjectID),
		LifeAreaID:   cloneTaskID(template.LifeAreaID),
		MilestoneID:  cloneTaskID(template.MilestoneID),
		ParentTaskID: cloneTaskID(template.ParentTaskID),
		Title:        template.Title,
		Description:  template.Description,
		Type:         template.Type,
		Priority:     template.Priority,
		Estimate:     cloneTaskEstimate(template.Estimate),
		CreatedAt:    now.UTC(),
		UpdatedAt:    now.UTC(),
	}

	occurrence, err := series.RecordOccurrence(taskID, now)
	if err != nil {
		return nil, false, err
	}

	stored, created, err := s.repository.GenerateOccurrence(
		ctx,
		series,
		occurrence,
		task,
		s.taskWriter,
		command.ExpectedRevision,
	)
	if err != nil {
		existing, lookupErr := s.repository.FindOccurrence(
			ctx,
			command.SeriesID,
			command.OccurrenceKey,
		)
		if lookupErr == nil {
			return existing, false, nil
		}
		return nil, false, fmt.Errorf("generate occurrence: %w", err)
	}

	return stored, created, nil
}

func (s *Service) RecordOccurrence(
	ctx context.Context,
	command RecordOccurrenceCommand,
) (*domain.Occurrence, bool, error) {
	if err := validateRecurrenceContext(ctx); err != nil {
		return nil, false, err
	}
	if command.SeriesID.IsZero() {
		return nil, false, domain.ErrInvalidSeriesID
	}
	if command.TaskID.IsZero() {
		return nil, false, domain.ErrInvalidOccurrenceTaskID
	}
	if command.ExpectedRevision < 1 {
		return nil, false, domain.ErrInvalidSeriesRevision
	}

	series, err := s.repository.FindByID(ctx, command.SeriesID)
	if err != nil {
		return nil, false, err
	}

	next, err := series.NextOccurrence()
	if err != nil {
		return nil, false, err
	}

	existing, err := s.repository.FindOccurrence(
		ctx,
		command.SeriesID,
		next.Key,
	)
	if err == nil {
		if existing.TaskID != command.TaskID {
			return nil, false, ports.ErrOccurrenceAlreadyExists
		}
		return existing, false, nil
	}
	if !errors.Is(err, ports.ErrOccurrenceNotFound) {
		return nil, false, err
	}

	if series.Revision() != command.ExpectedRevision {
		return nil, false, ports.ErrSeriesRevisionConflict
	}

	task, err := s.tasks.FindTask(ctx, command.TaskID)
	if err != nil {
		return nil, false, err
	}
	if task.ID != command.TaskID {
		return nil, false, ports.ErrTaskNotFound
	}
	if task.Archived {
		return nil, false, ports.ErrTaskArchived
	}

	occurrence, err := series.RecordOccurrence(
		command.TaskID,
		s.clock.Now(),
	)
	if err != nil {
		return nil, false, err
	}

	stored, created, err := s.repository.RecordOccurrence(
		ctx,
		series,
		occurrence,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, false, fmt.Errorf("record occurrence: %w", err)
	}

	return stored, created, nil
}

func (s *Service) FindOccurrence(
	ctx context.Context,
	seriesID id.UUID,
	key string,
) (*domain.Occurrence, error) {
	if err := validateRecurrenceContext(ctx); err != nil {
		return nil, err
	}
	if seriesID.IsZero() {
		return nil, domain.ErrInvalidSeriesID
	}

	return s.repository.FindOccurrence(ctx, seriesID, key)
}

func (s *Service) ListOccurrences(
	ctx context.Context,
	seriesID id.UUID,
) ([]*domain.Occurrence, error) {
	if err := validateRecurrenceContext(ctx); err != nil {
		return nil, err
	}
	if _, err := s.GetSeries(ctx, seriesID); err != nil {
		return nil, err
	}

	return s.repository.ListOccurrences(ctx, seriesID)
}

func cloneTaskID(value *id.UUID) *id.UUID {
	if value == nil {
		return nil
	}
	result := *value
	return &result
}

func cloneTaskEstimate(value *ports.TaskEstimate) *ports.TaskEstimate {
	if value == nil {
		return nil
	}

	result := &ports.TaskEstimate{}

	if value.MinimumMinutes != nil {
		v := *value.MinimumMinutes
		result.MinimumMinutes = &v
	}
	if value.LikelyMinutes != nil {
		v := *value.LikelyMinutes
		result.LikelyMinutes = &v
	}
	if value.MaximumMinutes != nil {
		v := *value.MaximumMinutes
		result.MaximumMinutes = &v
	}

	return result
}

func validateRecurrenceContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("recurrence context cannot be nil")
	}
	return ctx.Err()
}
