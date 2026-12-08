package bootstrap

import (
	"context"
	"errors"
	"fmt"

	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	goalsports "github.com/ashklucy5/finishline/backend/internal/features/goals/ports"
	lifeareasmodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	lifeareasports "github.com/ashklucy5/finishline/backend/internal/features/lifeareas/ports"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	projectports "github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	taskports "github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type taskProjectReaderAdapter struct {
	service projectmodule.Service
}

func (a taskProjectReaderAdapter) FindProject(
	ctx context.Context,
	projectID id.UUID,
) (taskports.ProjectReference, error) {
	if a.service == nil {
		return taskports.ProjectReference{}, taskdomain.ErrTaskReaderUnavailable
	}

	project, err := a.service.GetProject(ctx, projectID)
	if errors.Is(err, projectports.ErrProjectNotFound) {
		return taskports.ProjectReference{}, taskdomain.ErrTaskProjectNotFound
	}
	if err != nil {
		return taskports.ProjectReference{}, fmt.Errorf("read Task Project reference: %w", err)
	}
	if project == nil || project.ID() != projectID {
		return taskports.ProjectReference{}, taskdomain.ErrTaskProjectNotFound
	}

	return taskports.ProjectReference{
		ID:       project.ID(),
		Archived: project.IsArchived(),
	}, nil
}

type taskLifeAreaReaderAdapter struct {
	service lifeareasmodule.Service
}

func (a taskLifeAreaReaderAdapter) FindLifeArea(
	ctx context.Context,
	lifeAreaID id.UUID,
) (taskports.LifeAreaReference, error) {
	if a.service == nil {
		return taskports.LifeAreaReference{}, taskdomain.ErrTaskReaderUnavailable
	}

	area, err := a.service.GetLifeArea(ctx, lifeAreaID)
	if errors.Is(err, lifeareasports.ErrLifeAreaNotFound) {
		return taskports.LifeAreaReference{}, taskdomain.ErrTaskLifeAreaNotFound
	}
	if err != nil {
		return taskports.LifeAreaReference{}, fmt.Errorf("read Task Life Area reference: %w", err)
	}
	if area == nil || area.ID() != lifeAreaID {
		return taskports.LifeAreaReference{}, taskdomain.ErrTaskLifeAreaNotFound
	}

	return taskports.LifeAreaReference{
		ID:       area.ID(),
		Archived: area.IsArchived(),
	}, nil
}

type taskGoalReaderAdapter struct {
	service goalsmodule.Service
}

func (a taskGoalReaderAdapter) FindGoal(
	ctx context.Context,
	goalID id.UUID,
) (taskports.GoalReference, error) {
	if a.service == nil {
		return taskports.GoalReference{}, taskdomain.ErrTaskReaderUnavailable
	}

	goal, err := a.service.GetGoal(ctx, goalID)
	if errors.Is(err, goalsports.ErrGoalNotFound) {
		return taskports.GoalReference{}, taskdomain.ErrTaskGoalNotFound
	}
	if err != nil {
		return taskports.GoalReference{}, fmt.Errorf("read Task Goal reference: %w", err)
	}
	if goal == nil || goal.ID() != goalID {
		return taskports.GoalReference{}, taskdomain.ErrTaskGoalNotFound
	}

	return taskports.GoalReference{
		ID:       goal.ID(),
		Archived: goal.IsArchived(),
	}, nil
}

type taskMilestoneReaderAdapter struct {
	service projectmodule.PlanningService
}

func (a taskMilestoneReaderAdapter) FindMilestone(
	ctx context.Context,
	milestoneID id.UUID,
) (taskports.MilestoneReference, error) {
	if a.service == nil {
		return taskports.MilestoneReference{}, taskdomain.ErrTaskReaderUnavailable
	}

	milestone, err := a.service.FindMilestone(ctx, milestoneID)
	if errors.Is(err, projectports.ErrMilestoneNotFound) {
		return taskports.MilestoneReference{}, taskdomain.ErrTaskMilestoneNotFound
	}
	if err != nil {
		return taskports.MilestoneReference{}, fmt.Errorf("read Task Milestone reference: %w", err)
	}
	if milestone.ID != milestoneID {
		return taskports.MilestoneReference{}, taskdomain.ErrTaskMilestoneNotFound
	}

	return taskports.MilestoneReference{
		ID:        milestone.ID,
		ProjectID: milestone.ProjectID,
		Archived:  milestone.Archived,
	}, nil
}

type taskDeliverableReaderAdapter struct {
	service projectmodule.PlanningService
}

func (a taskDeliverableReaderAdapter) FindDeliverable(
	ctx context.Context,
	deliverableID id.UUID,
) (taskports.DeliverableReference, error) {
	if a.service == nil {
		return taskports.DeliverableReference{}, taskdomain.ErrTaskReaderUnavailable
	}

	deliverable, err := a.service.GetDeliverable(ctx, deliverableID)
	if errors.Is(err, projectports.ErrDeliverableNotFound) {
		return taskports.DeliverableReference{}, taskdomain.ErrTaskDeliverableNotFound
	}
	if err != nil {
		return taskports.DeliverableReference{}, fmt.Errorf("read Task Deliverable reference: %w", err)
	}
	if deliverable == nil || deliverable.ID() != deliverableID {
		return taskports.DeliverableReference{}, taskdomain.ErrTaskDeliverableNotFound
	}

	return taskports.DeliverableReference{
		ID:          deliverable.ID(),
		ProjectID:   deliverable.ProjectID(),
		MilestoneID: deliverable.MilestoneID(),
		Archived:    deliverable.IsArchived(),
	}, nil
}

var (
	_ taskports.ProjectReader     = taskProjectReaderAdapter{}
	_ taskports.LifeAreaReader    = taskLifeAreaReaderAdapter{}
	_ taskports.GoalReader        = taskGoalReaderAdapter{}
	_ taskports.MilestoneReader   = taskMilestoneReaderAdapter{}
	_ taskports.DeliverableReader = taskDeliverableReaderAdapter{}
)
