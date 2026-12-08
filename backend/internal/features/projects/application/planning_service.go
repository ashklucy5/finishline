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

type PlanningService struct {
	projects     ports.Repository
	milestones   ports.MilestoneRepository
	deliverables ports.DeliverableRepository
	clock        sharedclock.Clock
}

func NewPlanningService(
	projects ports.Repository,
	milestones ports.MilestoneRepository,
	deliverables ports.DeliverableRepository,
	clock sharedclock.Clock,
) (*PlanningService, error) {
	if projects == nil {
		return nil, errors.New("project repository is required")
	}
	if milestones == nil {
		return nil, errors.New("milestone repository is required")
	}
	if deliverables == nil {
		return nil, errors.New("deliverable repository is required")
	}
	if clock == nil {
		return nil, errors.New("application clock is required")
	}

	return &PlanningService{
		projects:     projects,
		milestones:   milestones,
		deliverables: deliverables,
		clock:        clock,
	}, nil
}

// ------------------------------------------------------------
// MILESTONES
// ------------------------------------------------------------

func (s *PlanningService) CreateMilestone(
	ctx context.Context,
	command CreateMilestoneCommand,
) (*domain.Milestone, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.loadProject(ctx, command.ProjectID, true); err != nil {
		return nil, err
	}

	milestoneID, err := id.NewUUIDv7()
	if err != nil {
		return nil, fmt.Errorf("generate milestone ID: %w", err)
	}

	milestone, err := domain.NewMilestone(
		milestoneID,
		domain.MilestoneCreateParams{
			ProjectID:   command.ProjectID,
			Title:       command.Title,
			Description: command.Description,
			TargetAt:    command.TargetAt,
			Sequence:    command.Sequence,
		},
		s.clock.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf("construct milestone: %w", err)
	}

	if err := s.milestones.Create(ctx, milestone); err != nil {
		return nil, fmt.Errorf("persist milestone: %w", err)
	}

	return milestone, nil
}

func (s *PlanningService) GetMilestone(
	ctx context.Context,
	milestoneID id.UUID,
) (*domain.Milestone, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	return s.loadMilestone(ctx, milestoneID)
}

func (s *PlanningService) FindMilestone(
	ctx context.Context,
	milestoneID id.UUID,
) (ports.MilestoneReference, error) {
	if err := validateContext(ctx); err != nil {
		return ports.MilestoneReference{}, err
	}

	milestone, err := s.loadMilestone(ctx, milestoneID)
	if err != nil {
		return ports.MilestoneReference{}, err
	}

	return ports.MilestoneReference{
		ID:        milestone.ID(),
		ProjectID: milestone.ProjectID(),
		Archived:  milestone.IsArchived(),
	}, nil
}

func (s *PlanningService) ListMilestones(
	ctx context.Context,
	query ListMilestonesQuery,
) ([]*domain.Milestone, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.loadProject(ctx, query.ProjectID, false); err != nil {
		return nil, err
	}

	options, err := planningListOptions(
		query.IncludeArchived,
		query.Limit,
		query.Offset,
	)
	if err != nil {
		return nil, err
	}

	milestones, err := s.milestones.ListByProjectID(
		ctx,
		query.ProjectID,
		options,
	)
	if err != nil {
		return nil, fmt.Errorf("list milestones: %w", err)
	}

	if milestones == nil {
		return nil, ErrPlanningInvalidRepositoryResult
	}

	for _, milestone := range milestones {
		if milestone == nil ||
			milestone.ProjectID() != query.ProjectID {
			return nil, ErrPlanningInvalidRepositoryResult
		}
	}

	return milestones, nil
}

func (s *PlanningService) UpdateMilestone(
	ctx context.Context,
	command UpdateMilestoneCommand,
) (*domain.Milestone, error) {
	milestone, err := s.loadMilestoneForUpdate(
		ctx,
		command.MilestoneID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	if _, err := s.loadProject(ctx, milestone.ProjectID(), true); err != nil {
		return nil, err
	}

	previousRevision := milestone.Revision()

	if err := milestone.UpdateDetails(
		domain.MilestoneUpdateParams{
			Title:       command.Title,
			Description: command.Description,
			TargetAt:    command.TargetAt,
			Sequence:    command.Sequence,
		},
		s.clock.Now(),
	); err != nil {
		return nil, fmt.Errorf("update milestone: %w", err)
	}

	if milestone.Revision() == previousRevision {
		return milestone, nil
	}

	if err := s.milestones.Save(
		ctx,
		milestone,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist milestone update: %w", err)
	}

	return milestone, nil
}

func (s *PlanningService) ChangeMilestoneStatus(
	ctx context.Context,
	command ChangeMilestoneStatusCommand,
) (*domain.Milestone, error) {
	milestone, err := s.loadMilestoneForUpdate(
		ctx,
		command.MilestoneID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	if _, err := s.loadProject(ctx, milestone.ProjectID(), true); err != nil {
		return nil, err
	}

	previousRevision := milestone.Revision()

	if err := milestone.ChangeStatus(
		command.Status,
		s.clock.Now(),
	); err != nil {
		return nil, fmt.Errorf("change milestone status: %w", err)
	}

	if milestone.Revision() == previousRevision {
		return milestone, nil
	}

	if err := s.milestones.Save(
		ctx,
		milestone,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist milestone status: %w", err)
	}

	return milestone, nil
}

func (s *PlanningService) ArchiveMilestone(
	ctx context.Context,
	command ArchiveMilestoneCommand,
) (*domain.Milestone, error) {
	milestone, err := s.loadMilestoneForUpdate(
		ctx,
		command.MilestoneID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := milestone.Revision()

	if err := milestone.Archive(s.clock.Now()); err != nil {
		return nil, err
	}

	if milestone.Revision() == previousRevision {
		return milestone, nil
	}

	if err := s.milestones.Save(
		ctx,
		milestone,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist milestone archive: %w", err)
	}

	return milestone, nil
}

func (s *PlanningService) RestoreMilestone(
	ctx context.Context,
	command RestoreMilestoneCommand,
) (*domain.Milestone, error) {
	milestone, err := s.loadMilestoneForUpdate(
		ctx,
		command.MilestoneID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	if _, err := s.loadProject(ctx, milestone.ProjectID(), true); err != nil {
		return nil, err
	}

	previousRevision := milestone.Revision()

	if err := milestone.Restore(s.clock.Now()); err != nil {
		return nil, err
	}

	if err := s.milestones.Save(
		ctx,
		milestone,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist milestone restoration: %w", err)
	}

	return milestone, nil
}

// ------------------------------------------------------------
// DELIVERABLES
// ------------------------------------------------------------

func (s *PlanningService) CreateDeliverable(
	ctx context.Context,
	command CreateDeliverableCommand,
) (*domain.Deliverable, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.loadProject(ctx, command.ProjectID, true); err != nil {
		return nil, err
	}

	if command.MilestoneID != nil {
		if _, err := s.validateMilestoneForProject(
			ctx,
			*command.MilestoneID,
			command.ProjectID,
			true,
		); err != nil {
			return nil, err
		}
	}

	deliverableID, err := id.NewUUIDv7()
	if err != nil {
		return nil, fmt.Errorf("generate deliverable ID: %w", err)
	}

	deliverable, err := domain.NewDeliverable(
		deliverableID,
		domain.DeliverableCreateParams{
			ProjectID:          command.ProjectID,
			MilestoneID:        command.MilestoneID,
			Title:              command.Title,
			AcceptanceCriteria: command.AcceptanceCriteria,
		},
		s.clock.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf("construct deliverable: %w", err)
	}

	if err := s.deliverables.Create(ctx, deliverable); err != nil {
		return nil, fmt.Errorf("persist deliverable: %w", err)
	}

	return deliverable, nil
}

func (s *PlanningService) GetDeliverable(
	ctx context.Context,
	deliverableID id.UUID,
) (*domain.Deliverable, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	return s.loadDeliverable(ctx, deliverableID)
}

func (s *PlanningService) ListDeliverablesByProject(
	ctx context.Context,
	query ListDeliverablesByProjectQuery,
) ([]*domain.Deliverable, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.loadProject(ctx, query.ProjectID, false); err != nil {
		return nil, err
	}

	options, err := planningListOptions(
		query.IncludeArchived,
		query.Limit,
		query.Offset,
	)
	if err != nil {
		return nil, err
	}

	deliverables, err := s.deliverables.ListByProjectID(
		ctx,
		query.ProjectID,
		options,
	)
	if err != nil {
		return nil, fmt.Errorf("list project deliverables: %w", err)
	}

	if err := validateDeliverableList(deliverables, query.ProjectID, nil); err != nil {
		return nil, err
	}

	return deliverables, nil
}

func (s *PlanningService) ListDeliverablesByMilestone(
	ctx context.Context,
	query ListDeliverablesByMilestoneQuery,
) ([]*domain.Deliverable, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	milestone, err := s.loadMilestone(ctx, query.MilestoneID)
	if err != nil {
		return nil, err
	}

	options, err := planningListOptions(
		query.IncludeArchived,
		query.Limit,
		query.Offset,
	)
	if err != nil {
		return nil, err
	}

	deliverables, err := s.deliverables.ListByMilestoneID(
		ctx,
		query.MilestoneID,
		options,
	)
	if err != nil {
		return nil, fmt.Errorf("list milestone deliverables: %w", err)
	}

	if err := validateDeliverableList(
		deliverables,
		milestone.ProjectID(),
		&query.MilestoneID,
	); err != nil {
		return nil, err
	}

	return deliverables, nil
}

func (s *PlanningService) UpdateDeliverable(
	ctx context.Context,
	command UpdateDeliverableCommand,
) (*domain.Deliverable, error) {
	deliverable, err := s.loadDeliverableForUpdate(
		ctx,
		command.DeliverableID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	if _, err := s.loadProject(ctx, deliverable.ProjectID(), true); err != nil {
		return nil, err
	}

	if command.MilestoneID != nil {
		if _, err := s.validateMilestoneForProject(
			ctx,
			*command.MilestoneID,
			deliverable.ProjectID(),
			true,
		); err != nil {
			return nil, err
		}
	}

	previousRevision := deliverable.Revision()

	if err := deliverable.UpdateDetails(
		domain.DeliverableUpdateParams{
			MilestoneID:        command.MilestoneID,
			Title:              command.Title,
			AcceptanceCriteria: command.AcceptanceCriteria,
		},
		s.clock.Now(),
	); err != nil {
		return nil, fmt.Errorf("update deliverable: %w", err)
	}

	if deliverable.Revision() == previousRevision {
		return deliverable, nil
	}

	if err := s.deliverables.Save(
		ctx,
		deliverable,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist deliverable update: %w", err)
	}

	return deliverable, nil
}

func (s *PlanningService) ChangeDeliverableStatus(
	ctx context.Context,
	command ChangeDeliverableStatusCommand,
) (*domain.Deliverable, error) {
	deliverable, err := s.loadDeliverableForUpdate(
		ctx,
		command.DeliverableID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	if _, err := s.loadProject(ctx, deliverable.ProjectID(), true); err != nil {
		return nil, err
	}

	previousRevision := deliverable.Revision()

	if err := deliverable.ChangeStatus(
		command.Status,
		s.clock.Now(),
	); err != nil {
		return nil, fmt.Errorf("change deliverable status: %w", err)
	}

	if deliverable.Revision() == previousRevision {
		return deliverable, nil
	}

	if err := s.deliverables.Save(
		ctx,
		deliverable,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist deliverable status: %w", err)
	}

	return deliverable, nil
}

func (s *PlanningService) ArchiveDeliverable(
	ctx context.Context,
	command ArchiveDeliverableCommand,
) (*domain.Deliverable, error) {
	deliverable, err := s.loadDeliverableForUpdate(
		ctx,
		command.DeliverableID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := deliverable.Revision()

	if err := deliverable.Archive(s.clock.Now()); err != nil {
		return nil, err
	}

	if deliverable.Revision() == previousRevision {
		return deliverable, nil
	}

	if err := s.deliverables.Save(
		ctx,
		deliverable,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist deliverable archive: %w", err)
	}

	return deliverable, nil
}

func (s *PlanningService) RestoreDeliverable(
	ctx context.Context,
	command RestoreDeliverableCommand,
) (*domain.Deliverable, error) {
	deliverable, err := s.loadDeliverableForUpdate(
		ctx,
		command.DeliverableID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	if _, err := s.loadProject(ctx, deliverable.ProjectID(), true); err != nil {
		return nil, err
	}

	if milestoneID := deliverable.MilestoneID(); milestoneID != nil {
		if _, err := s.validateMilestoneForProject(
			ctx,
			*milestoneID,
			deliverable.ProjectID(),
			true,
		); err != nil {
			return nil, err
		}
	}

	previousRevision := deliverable.Revision()

	if err := deliverable.Restore(s.clock.Now()); err != nil {
		return nil, err
	}

	if err := s.deliverables.Save(
		ctx,
		deliverable,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist deliverable restoration: %w", err)
	}

	return deliverable, nil
}

// ------------------------------------------------------------
// VALIDATION AND REPOSITORY HELPERS
// ------------------------------------------------------------

func (s *PlanningService) loadProject(
	ctx context.Context,
	projectID id.UUID,
	requireActive bool,
) (*domain.Project, error) {
	if projectID.IsZero() {
		return nil, domain.ErrInvalidProjectID
	}

	project, err := s.projects.FindByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("retrieve parent project: %w", err)
	}

	if project == nil || project.ID() != projectID {
		return nil, ErrPlanningInvalidRepositoryResult
	}

	if requireActive && project.IsArchived() {
		return nil, ErrPlanningProjectArchived
	}

	return project, nil
}

func (s *PlanningService) loadMilestone(
	ctx context.Context,
	milestoneID id.UUID,
) (*domain.Milestone, error) {
	if milestoneID.IsZero() {
		return nil, domain.ErrInvalidMilestoneID
	}

	milestone, err := s.milestones.FindByID(ctx, milestoneID)
	if err != nil {
		return nil, fmt.Errorf("retrieve milestone: %w", err)
	}

	if milestone == nil || milestone.ID() != milestoneID {
		return nil, ErrPlanningInvalidRepositoryResult
	}

	return milestone, nil
}

func (s *PlanningService) loadDeliverable(
	ctx context.Context,
	deliverableID id.UUID,
) (*domain.Deliverable, error) {
	if deliverableID.IsZero() {
		return nil, domain.ErrInvalidDeliverableID
	}

	deliverable, err := s.deliverables.FindByID(ctx, deliverableID)
	if err != nil {
		return nil, fmt.Errorf("retrieve deliverable: %w", err)
	}

	if deliverable == nil || deliverable.ID() != deliverableID {
		return nil, ErrPlanningInvalidRepositoryResult
	}

	return deliverable, nil
}

func (s *PlanningService) validateMilestoneForProject(
	ctx context.Context,
	milestoneID id.UUID,
	projectID id.UUID,
	requireActive bool,
) (*domain.Milestone, error) {
	milestone, err := s.loadMilestone(ctx, milestoneID)
	if err != nil {
		return nil, err
	}

	if milestone.ProjectID() != projectID {
		return nil, ErrPlanningMilestoneProjectMismatch
	}

	if requireActive && milestone.IsArchived() {
		return nil, domain.ErrMilestoneArchived
	}

	return milestone, nil
}

func (s *PlanningService) loadMilestoneForUpdate(
	ctx context.Context,
	milestoneID id.UUID,
	expectedRevision int64,
) (*domain.Milestone, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if expectedRevision < 1 {
		return nil, errors.New("expected milestone revision must be positive")
	}

	milestone, err := s.loadMilestone(ctx, milestoneID)
	if err != nil {
		return nil, err
	}

	if milestone.Revision() != expectedRevision {
		return nil, fmt.Errorf(
			"%w: expected %d, actual %d",
			ports.ErrMilestoneRevisionConflict,
			expectedRevision,
			milestone.Revision(),
		)
	}

	return milestone, nil
}

func (s *PlanningService) loadDeliverableForUpdate(
	ctx context.Context,
	deliverableID id.UUID,
	expectedRevision int64,
) (*domain.Deliverable, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if expectedRevision < 1 {
		return nil, errors.New("expected deliverable revision must be positive")
	}

	deliverable, err := s.loadDeliverable(ctx, deliverableID)
	if err != nil {
		return nil, err
	}

	if deliverable.Revision() != expectedRevision {
		return nil, fmt.Errorf(
			"%w: expected %d, actual %d",
			ports.ErrDeliverableRevisionConflict,
			expectedRevision,
			deliverable.Revision(),
		)
	}

	return deliverable, nil
}

func planningListOptions(
	includeArchived bool,
	limit int,
	offset int,
) (ports.ProjectChildListOptions, error) {
	if limit == 0 {
		limit = defaultPageSize
	}
	if limit < 1 || limit > maximumPageSize {
		return ports.ProjectChildListOptions{}, ErrPlanningPageSize
	}
	if offset < 0 {
		return ports.ProjectChildListOptions{}, ErrPlanningOffset
	}

	return ports.ProjectChildListOptions{
		IncludeArchived: includeArchived,
		Limit:           limit,
		Offset:          offset,
	}, nil
}

func validateDeliverableList(
	deliverables []*domain.Deliverable,
	expectedProjectID id.UUID,
	expectedMilestoneID *id.UUID,
) error {
	if deliverables == nil {
		return ErrPlanningInvalidRepositoryResult
	}

	for _, deliverable := range deliverables {
		if deliverable == nil ||
			deliverable.ProjectID() != expectedProjectID {
			return ErrPlanningInvalidRepositoryResult
		}

		if expectedMilestoneID != nil {
			actualMilestoneID := deliverable.MilestoneID()
			if actualMilestoneID == nil ||
				*actualMilestoneID != *expectedMilestoneID {
				return ErrPlanningInvalidRepositoryResult
			}
		}
	}

	return nil
}

// Compile-time verification that PlanningService implements
// the read-only milestone boundary needed by future Tasks.
var _ ports.MilestoneReader = (*PlanningService)(nil)
