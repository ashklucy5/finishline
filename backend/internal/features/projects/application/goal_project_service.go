package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultAssociationPageSize = 50
	maximumAssociationPageSize = 200
	defaultContributionWeight  = 1.0
)

// GoalProjectService manages the many-to-many relationship between
// Goals and Projects. Projects owns the goal_projects association.
type GoalProjectService struct {
	projects     ports.Repository
	associations ports.GoalProjectRepository
	goals        ports.GoalReader
}

// NewGoalProjectService constructs the association application service.
func NewGoalProjectService(
	projects ports.Repository,
	associations ports.GoalProjectRepository,
	goals ports.GoalReader,
) (*GoalProjectService, error) {
	if projects == nil {
		return nil, errors.New("project repository is required")
	}

	if associations == nil {
		return nil, errors.New("goal-project repository is required")
	}

	if goals == nil {
		return nil, errors.New("goal reader is required")
	}

	return &GoalProjectService{
		projects:     projects,
		associations: associations,
		goals:        goals,
	}, nil
}

// LinkProjectToGoal links an existing, non-archived Project to an
// existing, non-archived Goal.
//
// If ContributionWeight is nil, the default weight is 1.0.
func (s *GoalProjectService) LinkProjectToGoal(
	ctx context.Context,
	command LinkProjectToGoalCommand,
) (*domain.GoalProjectLink, error) {
	if err := validateGoalProjectContext(ctx); err != nil {
		return nil, err
	}

	if err := s.validateGoal(ctx, command.GoalID, true); err != nil {
		return nil, err
	}

	if err := s.validateProject(ctx, command.ProjectID, true); err != nil {
		return nil, err
	}

	weight := defaultContributionWeight
	if command.ContributionWeight != nil {
		weight = *command.ContributionWeight
	}

	link, err := domain.NewGoalProjectLink(
		command.GoalID,
		command.ProjectID,
		weight,
	)
	if err != nil {
		return nil, fmt.Errorf("construct goal-project link: %w", err)
	}

	existing, err := s.associations.Find(
		ctx,
		command.GoalID,
		command.ProjectID,
	)
	if err == nil {
		if existing == nil {
			return nil, ErrInvalidGoalProjectRepositoryResult
		}
		return nil, ports.ErrGoalProjectLinkAlreadyExists
	}

	if !errors.Is(err, ports.ErrGoalProjectLinkNotFound) {
		return nil, fmt.Errorf("check existing goal-project link: %w", err)
	}

	if err := s.associations.Create(ctx, link); err != nil {
		if errors.Is(err, ports.ErrGoalProjectLinkAlreadyExists) {
			return nil, ports.ErrGoalProjectLinkAlreadyExists
		}
		return nil, fmt.Errorf("persist goal-project link: %w", err)
	}

	return link, nil
}

// UnlinkProjectFromGoal removes an existing association.
//
// Unlinking is permitted when a parent has been archived, so that
// historical associations can still be cleaned up.
func (s *GoalProjectService) UnlinkProjectFromGoal(
	ctx context.Context,
	command UnlinkProjectFromGoalCommand,
) error {
	if err := validateGoalProjectContext(ctx); err != nil {
		return err
	}

	if err := s.validateGoal(ctx, command.GoalID, false); err != nil {
		return err
	}

	if err := s.validateProject(ctx, command.ProjectID, false); err != nil {
		return err
	}

	if err := s.associations.Delete(
		ctx,
		command.GoalID,
		command.ProjectID,
	); err != nil {
		return fmt.Errorf("unlink project from goal: %w", err)
	}

	return nil
}

// UpdateContributionWeight changes the weight of an existing association.
//
// The expected stored weight provides compare-and-set protection because
// the existing association schema does not contain its own revision column.
func (s *GoalProjectService) UpdateContributionWeight(
	ctx context.Context,
	command UpdateGoalProjectWeightCommand,
) (*domain.GoalProjectLink, error) {
	if err := validateGoalProjectContext(ctx); err != nil {
		return nil, err
	}

	if err := s.validateGoal(ctx, command.GoalID, true); err != nil {
		return nil, err
	}

	if err := s.validateProject(ctx, command.ProjectID, true); err != nil {
		return nil, err
	}

	// Validate both the expected and new weights through the domain.
	if _, err := domain.NewGoalProjectLink(
		command.GoalID,
		command.ProjectID,
		command.ExpectedContributionWeight,
	); err != nil {
		return nil, fmt.Errorf("validate expected contribution weight: %w", err)
	}

	if _, err := domain.NewGoalProjectLink(
		command.GoalID,
		command.ProjectID,
		command.ContributionWeight,
	); err != nil {
		return nil, fmt.Errorf("validate new contribution weight: %w", err)
	}

	current, err := s.associations.Find(
		ctx,
		command.GoalID,
		command.ProjectID,
	)
	if errors.Is(err, ports.ErrGoalProjectLinkNotFound) {
		return nil, ports.ErrGoalProjectLinkNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("retrieve goal-project link: %w", err)
	}
	if current == nil {
		return nil, ErrInvalidGoalProjectRepositoryResult
	}

	if current.ContributionWeight() != command.ExpectedContributionWeight {
		return nil, ports.ErrGoalProjectWeightConflict
	}

	if command.ExpectedContributionWeight == command.ContributionWeight {
		return current, nil
	}

	if err := s.associations.UpdateContributionWeight(
		ctx,
		command.GoalID,
		command.ProjectID,
		command.ExpectedContributionWeight,
		command.ContributionWeight,
	); err != nil {
		return nil, fmt.Errorf("update contribution weight: %w", err)
	}

	updated, err := s.associations.Find(
		ctx,
		command.GoalID,
		command.ProjectID,
	)
	if err != nil {
		return nil, fmt.Errorf("retrieve updated goal-project link: %w", err)
	}
	if updated == nil {
		return nil, ErrInvalidGoalProjectRepositoryResult
	}

	return updated, nil
}

// ListGoalProjectLinksByGoal returns Projects associated with a Goal.
func (s *GoalProjectService) ListGoalProjectLinksByGoal(
	ctx context.Context,
	query ListGoalProjectLinksByGoalQuery,
) ([]*domain.GoalProjectLink, error) {
	if err := validateGoalProjectContext(ctx); err != nil {
		return nil, err
	}

	if err := s.validateGoal(ctx, query.GoalID, false); err != nil {
		return nil, err
	}

	options, err := validateAssociationPagination(
		query.Limit,
		query.Offset,
	)
	if err != nil {
		return nil, err
	}

	links, err := s.associations.ListByGoalID(
		ctx,
		query.GoalID,
		options,
	)
	if err != nil {
		return nil, fmt.Errorf("list projects linked to goal: %w", err)
	}

	if err := validateGoalProjectLinks(links, query.GoalID, true); err != nil {
		return nil, err
	}

	return links, nil
}

// ListGoalProjectLinksByProject returns Goals associated with a Project.
func (s *GoalProjectService) ListGoalProjectLinksByProject(
	ctx context.Context,
	query ListGoalProjectLinksByProjectQuery,
) ([]*domain.GoalProjectLink, error) {
	if err := validateGoalProjectContext(ctx); err != nil {
		return nil, err
	}

	if err := s.validateProject(ctx, query.ProjectID, false); err != nil {
		return nil, err
	}

	options, err := validateAssociationPagination(
		query.Limit,
		query.Offset,
	)
	if err != nil {
		return nil, err
	}

	links, err := s.associations.ListByProjectID(
		ctx,
		query.ProjectID,
		options,
	)
	if err != nil {
		return nil, fmt.Errorf("list goals linked to project: %w", err)
	}

	if err := validateGoalProjectLinks(links, query.ProjectID, false); err != nil {
		return nil, err
	}

	return links, nil
}

func (s *GoalProjectService) validateGoal(
	ctx context.Context,
	goalID id.UUID,
	requireActive bool,
) error {
	if goalID.IsZero() {
		return domain.ErrInvalidGoalProjectGoalID
	}

	goal, err := s.goals.FindGoal(ctx, goalID)
	if errors.Is(err, ports.ErrGoalNotFound) {
		return fmt.Errorf(
			"%w: %s",
			ErrGoalProjectGoalNotFound,
			goalID.String(),
		)
	}
	if err != nil {
		return fmt.Errorf("validate associated goal: %w", err)
	}

	if goal.ID.IsZero() || goal.ID != goalID {
		return ErrInvalidGoalReaderResult
	}

	if requireActive && goal.Archived {
		return fmt.Errorf(
			"%w: %s",
			ErrGoalProjectGoalArchived,
			goalID.String(),
		)
	}

	return nil
}

func (s *GoalProjectService) validateProject(
	ctx context.Context,
	projectID id.UUID,
	requireActive bool,
) error {
	if projectID.IsZero() {
		return domain.ErrInvalidProjectID
	}

	project, err := s.projects.FindByID(ctx, projectID)
	if errors.Is(err, ports.ErrProjectNotFound) {
		return fmt.Errorf(
			"%w: %s",
			ErrGoalProjectProjectNotFound,
			projectID.String(),
		)
	}
	if err != nil {
		return fmt.Errorf("validate associated project: %w", err)
	}

	if project == nil || project.ID().IsZero() || project.ID() != projectID {
		return ErrInvalidProjectRepositoryResult
	}

	if requireActive && project.IsArchived() {
		return fmt.Errorf(
			"%w: %s",
			ErrGoalProjectProjectArchived,
			projectID.String(),
		)
	}

	return nil
}

func validateAssociationPagination(
	limit int,
	offset int,
) (ports.AssociationListOptions, error) {
	if limit == 0 {
		limit = defaultAssociationPageSize
	}

	if limit < 1 || limit > maximumAssociationPageSize {
		return ports.AssociationListOptions{}, ErrGoalProjectPageSize
	}

	if offset < 0 {
		return ports.AssociationListOptions{}, ErrGoalProjectOffset
	}

	return ports.AssociationListOptions{
		Limit:  limit,
		Offset: offset,
	}, nil
}

func validateGoalProjectLinks(
	links []*domain.GoalProjectLink,
	expectedID id.UUID,
	byGoal bool,
) error {
	for _, link := range links {
		if link == nil ||
			link.GoalID().IsZero() ||
			link.ProjectID().IsZero() {
			return ErrInvalidGoalProjectRepositoryResult
		}

		if byGoal && link.GoalID() != expectedID {
			return ErrInvalidGoalProjectRepositoryResult
		}

		if !byGoal && link.ProjectID() != expectedID {
			return ErrInvalidGoalProjectRepositoryResult
		}
	}

	return nil
}

func validateGoalProjectContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("application context cannot be nil")
	}

	return ctx.Err()
}
