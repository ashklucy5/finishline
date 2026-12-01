package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultPageSize = 50
	maximumPageSize = 200
)

type Service struct {
	repository ports.Repository
	clock      sharedclock.Clock
}

func NewService(
	repository ports.Repository,
	clock sharedclock.Clock,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New(
			"project repository is required",
		)
	}

	if clock == nil {
		return nil, errors.New(
			"application clock is required",
		)
	}

	return &Service{
		repository: repository,
		clock:      clock,
	}, nil
}

// CreateProject creates and persists a new project.
func (s *Service) CreateProject(
	ctx context.Context,
	command CreateProjectCommand,
) (*domain.Project, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	projectID, err := id.NewUUIDv7()
	if err != nil {
		return nil, fmt.Errorf(
			"generate project identifier: %w",
			err,
		)
	}

	project, err := domain.NewProject(
		projectID,
		domain.CreateParams{
			Title:       command.Title,
			Description: command.Description,
			Priority:    command.Priority,
			StartDate:   command.StartDate,
			TargetDate:  command.TargetDate,
			Timezone:    command.Timezone,
		},
		s.clock.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create project: %w",
			err,
		)
	}

	if err := s.repository.Create(ctx, project); err != nil {
		return nil, fmt.Errorf(
			"persist project: %w",
			err,
		)
	}

	return project, nil
}

// GetProject retrieves a project by identifier.
func (s *Service) GetProject(
	ctx context.Context,
	projectID id.UUID,
) (*domain.Project, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if projectID.IsZero() {
		return nil, domain.ErrInvalidProjectID
	}

	project, err := s.repository.FindByID(
		ctx,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieve project: %w",
			err,
		)
	}

	return project, nil
}

// ListProjects returns projects matching the requested filters.
func (s *Service) ListProjects(
	ctx context.Context,
	query ListProjectsQuery,
) ([]*domain.Project, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if query.Limit == 0 {
		query.Limit = defaultPageSize
	}

	if query.Limit < 1 ||
		query.Limit > maximumPageSize {
		return nil, errors.New(
			"project page size must be between 1 and 200",
		)
	}

	if query.Offset < 0 {
		return nil, errors.New(
			"project offset cannot be negative",
		)
	}

	if query.Status != nil && !query.Status.IsValid() {
		return nil, domain.ErrInvalidProjectStatus
	}

	if query.Priority != nil && !query.Priority.IsValid() {
		return nil, domain.ErrInvalidProjectPriority
	}

	projects, err := s.repository.List(
		ctx,
		ports.ListOptions{
			Status:          query.Status,
			Priority:        query.Priority,
			IncludeArchived: query.IncludeArchived,
			Limit:           query.Limit,
			Offset:          query.Offset,
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"list projects: %w",
			err,
		)
	}

	return projects, nil
}

// UpdateProject changes the project's mutable attributes.
func (s *Service) UpdateProject(
	ctx context.Context,
	command UpdateProjectCommand,
) (*domain.Project, error) {
	project, err := s.loadForUpdate(
		ctx,
		command.ProjectID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := project.Revision()

	err = project.UpdateDetails(
		domain.UpdateParams{
			Title:       command.Title,
			Description: command.Description,
			Priority:    command.Priority,
			StartDate:   command.StartDate,
			TargetDate:  command.TargetDate,
			Timezone:    command.Timezone,
		},
		s.clock.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"update project details: %w",
			err,
		)
	}

	if project.Revision() == previousRevision {
		return project, nil
	}

	if err := s.repository.Save(
		ctx,
		project,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist project update: %w",
			err,
		)
	}

	return project, nil
}

// ChangeProjectStatus performs a lifecycle transition.
func (s *Service) ChangeProjectStatus(
	ctx context.Context,
	command ChangeProjectStatusCommand,
) (*domain.Project, error) {
	project, err := s.loadForUpdate(
		ctx,
		command.ProjectID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := project.Revision()

	if err := project.ChangeStatus(
		command.Status,
		s.clock.Now(),
	); err != nil {
		return nil, fmt.Errorf(
			"change project status: %w",
			err,
		)
	}

	if project.Revision() == previousRevision {
		return project, nil
	}

	if err := s.repository.Save(
		ctx,
		project,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist project status: %w",
			err,
		)
	}

	return project, nil
}

// ArchiveProject performs a soft deletion.
func (s *Service) ArchiveProject(
	ctx context.Context,
	command ArchiveProjectCommand,
) (*domain.Project, error) {
	project, err := s.loadForUpdate(
		ctx,
		command.ProjectID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := project.Revision()

	if err := project.Archive(s.clock.Now()); err != nil {
		return nil, err
	}

	if project.Revision() == previousRevision {
		return project, nil
	}

	if err := s.repository.Save(
		ctx,
		project,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist archived project: %w",
			err,
		)
	}

	return project, nil
}

// RestoreProject restores an archived project.
func (s *Service) RestoreProject(
	ctx context.Context,
	command RestoreProjectCommand,
) (*domain.Project, error) {
	project, err := s.loadForUpdate(
		ctx,
		command.ProjectID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := project.Revision()

	if err := project.Restore(s.clock.Now()); err != nil {
		return nil, err
	}

	if project.Revision() == previousRevision {
		return project, nil
	}

	if err := s.repository.Save(
		ctx,
		project,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist restored project: %w",
			err,
		)
	}

	return project, nil
}

func (s *Service) loadForUpdate(
	ctx context.Context,
	projectID id.UUID,
	expectedRevision int64,
) (*domain.Project, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if projectID.IsZero() {
		return nil, domain.ErrInvalidProjectID
	}

	if expectedRevision < 1 {
		return nil, errors.New(
			"expected project revision must be positive",
		)
	}

	project, err := s.repository.FindByID(
		ctx,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieve project for update: %w",
			err,
		)
	}

	if project.Revision() != expectedRevision {
		return nil, fmt.Errorf(
			"%w: expected %d, actual %d",
			ports.ErrRevisionConflict,
			expectedRevision,
			project.Revision(),
		)
	}

	return project, nil
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New(
			"application context cannot be nil",
		)
	}

	return ctx.Err()
}
