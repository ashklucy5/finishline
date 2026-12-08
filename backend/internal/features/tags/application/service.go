package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/tags/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tags/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Service struct {
	tags  ports.TagRepository
	links ports.TaskTagRepository
	tasks ports.TaskReader
	clock sharedclock.Clock
}

func NewService(
	tagRepository ports.TagRepository,
	taskTagRepository ports.TaskTagRepository,
	taskReader ports.TaskReader,
	clock sharedclock.Clock,
) (*Service, error) {
	if tagRepository == nil {
		return nil, errors.New("tag repository is required")
	}
	if taskTagRepository == nil {
		return nil, errors.New("task-tag repository is required")
	}
	if taskReader == nil {
		return nil, errors.New("tag Task reader is required")
	}
	if clock == nil {
		return nil, errors.New("tag clock is required")
	}

	return &Service{
		tags:  tagRepository,
		links: taskTagRepository,
		tasks: taskReader,
		clock: clock,
	}, nil
}

func (s *Service) CreateTag(
	ctx context.Context,
	command CreateTagCommand,
) (*domain.Tag, error) {
	if err := validateTagContext(ctx); err != nil {
		return nil, err
	}

	tagID, err := id.NewUUIDv7()
	if err != nil {
		return nil, fmt.Errorf("generate tag ID: %w", err)
	}

	tag, err := domain.NewTag(
		tagID,
		domain.TagCreateParams{
			Name:  command.Name,
			Color: command.Color,
		},
		s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}

	if err := s.tags.Create(ctx, tag); err != nil {
		return nil, fmt.Errorf("create tag: %w", err)
	}

	return tag, nil
}

func (s *Service) GetTag(
	ctx context.Context,
	tagID id.UUID,
) (*domain.Tag, error) {
	if err := validateTagContext(ctx); err != nil {
		return nil, err
	}
	if tagID.IsZero() {
		return nil, domain.ErrInvalidTagID
	}

	return s.tags.FindByID(ctx, tagID)
}

func (s *Service) ListTags(
	ctx context.Context,
) ([]*domain.Tag, error) {
	if err := validateTagContext(ctx); err != nil {
		return nil, err
	}

	return s.tags.List(ctx)
}

func (s *Service) LinkTaskTag(
	ctx context.Context,
	command LinkTaskTagCommand,
) (*domain.TaskTagLink, error) {
	if err := validateTagContext(ctx); err != nil {
		return nil, err
	}

	if err := s.validateTask(ctx, command.TaskID, false); err != nil {
		return nil, err
	}

	if _, err := s.GetTag(ctx, command.TagID); err != nil {
		return nil, err
	}

	link, err := domain.NewTaskTagLink(
		command.TaskID,
		command.TagID,
	)
	if err != nil {
		return nil, err
	}

	if err := s.links.Create(ctx, link); err != nil {
		return nil, fmt.Errorf("link Task and Tag: %w", err)
	}

	return link, nil
}

func (s *Service) UnlinkTaskTag(
	ctx context.Context,
	command UnlinkTaskTagCommand,
) error {
	if err := validateTagContext(ctx); err != nil {
		return err
	}

	if err := s.validateTask(ctx, command.TaskID, false); err != nil {
		return err
	}

	if _, err := s.GetTag(ctx, command.TagID); err != nil {
		return err
	}

	if err := s.links.Delete(
		ctx,
		command.TaskID,
		command.TagID,
	); err != nil {
		return fmt.Errorf("unlink Task and Tag: %w", err)
	}

	return nil
}

func (s *Service) ListTaskTags(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.Tag, error) {
	if err := validateTagContext(ctx); err != nil {
		return nil, err
	}

	if err := s.validateTask(ctx, taskID, true); err != nil {
		return nil, err
	}

	return s.links.ListTagsByTaskID(ctx, taskID)
}

func (s *Service) ListTasksByTag(
	ctx context.Context,
	tagID id.UUID,
) ([]id.UUID, error) {
	if err := validateTagContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.GetTag(ctx, tagID); err != nil {
		return nil, err
	}

	return s.links.ListTaskIDsByTagID(ctx, tagID)
}

func (s *Service) validateTask(
	ctx context.Context,
	taskID id.UUID,
	allowArchived bool,
) error {
	if taskID.IsZero() {
		return domain.ErrInvalidTaskTagLink
	}

	task, err := s.tasks.FindTask(ctx, taskID)
	if err != nil {
		return err
	}

	if task.ID != taskID {
		return ports.ErrTaskNotFound
	}

	if task.Archived && !allowArchived {
		return ports.ErrTaskArchived
	}

	return nil
}

func validateTagContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("tag context cannot be nil")
	}
	return ctx.Err()
}
