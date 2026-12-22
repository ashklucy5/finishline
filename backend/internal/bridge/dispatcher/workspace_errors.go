package dispatcher

import (
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	metric "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/domain"
	metricports "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/ports"
	goal "github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	goalports "github.com/ashklucy5/finishline/backend/internal/features/goals/ports"
	area "github.com/ashklucy5/finishline/backend/internal/features/lifeareas/domain"
	areaports "github.com/ashklucy5/finishline/backend/internal/features/lifeareas/ports"
	project "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	projectports "github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	recurrence "github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	recurrenceports "github.com/ashklucy5/finishline/backend/internal/features/recurrence/ports"
	tag "github.com/ashklucy5/finishline/backend/internal/features/tags/domain"
	tagports "github.com/ashklucy5/finishline/backend/internal/features/tags/ports"
	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	taskports "github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
)

func workspaceErrorCode(err error) string {
	switch {
	case matchesAny(
		err,
		areaports.ErrLifeAreaRevisionConflict,
		goalports.ErrGoalRevisionConflict,
		metricports.ErrGoalMetricRevisionConflict,
		projectports.ErrMilestoneRevisionConflict,
		projectports.ErrMilestoneSequenceConflict,
		projectports.ErrDeliverableRevisionConflict,
		recurrenceports.ErrSeriesRevisionConflict,
		recurrenceports.ErrSeriesAlreadyExists,
		tagports.ErrTagAlreadyExists,
		tagports.ErrTaskTagAlreadyExists,
		taskports.ErrTaskDependencyConflict,
		task.ErrTaskDependencyAlreadyExists,
		task.ErrTaskDependencyCycle,
	):
		return protocol.CodeConflict

	case matchesAny(
		err,
		areaports.ErrLifeAreaNotFound,
		goalports.ErrGoalNotFound,
		metricports.ErrGoalMetricNotFound,
		projectports.ErrMilestoneNotFound,
		projectports.ErrDeliverableNotFound,
		recurrenceports.ErrSeriesNotFound,
		recurrenceports.ErrTemplateTaskNotFound,
		tagports.ErrTagNotFound,
		tagports.ErrTaskTagNotFound,
		tagports.ErrTaskNotFound,
		taskports.ErrTaskDependencyNotFound,
	):
		return protocol.CodeNotFound

	case matchesAny(
		err,
		area.ErrLifeAreaNameRequired,
		goal.ErrGoalTitleRequired,
		goal.ErrInvalidGoalPriority,
		goal.ErrInvalidGoalStatus,
		goal.ErrInvalidGoalTargetDate,
		metric.ErrGoalMetricNameRequired,
		metric.ErrInvalidGoalMetricDirection,
		metric.ErrInvalidGoalMetricValue,
		metric.ErrInvalidGoalMetricBaseline,
		metric.ErrInvalidGoalMetricMaintainRange,
		metric.ErrGoalMetricCurrentValueRequired,
		project.ErrMilestoneTitleRequired,
		project.ErrInvalidMilestoneStatus,
		project.ErrDeliverableTitleRequired,
		project.ErrInvalidDeliverableStatus,
		recurrence.ErrInvalidRecurrenceRule,
		recurrence.ErrInvalidRecurrenceTimeZone,
		recurrence.ErrInvalidRecurrenceDate,
		recurrence.ErrInvalidRecurrenceTime,
		recurrence.ErrInvalidRecurrenceEndDate,
		recurrence.ErrInvalidOccurrenceLimit,
		tag.ErrTagNameRequired,
		task.ErrInvalidTaskDependencyID,
		task.ErrInvalidTaskDependencyType,
		task.ErrInvalidTaskDependencyLag,
		task.ErrTaskDependencySelfReference,
	):
		return protocol.CodeInvalidArgument

	case matchesAny(
		err,
		area.ErrLifeAreaArchived,
		area.ErrLifeAreaNotArchived,
		goal.ErrInvalidGoalTransition,
		goal.ErrGoalArchived,
		goal.ErrGoalNotArchived,
		project.ErrInvalidMilestoneTransition,
		project.ErrMilestoneArchived,
		project.ErrMilestoneNotArchived,
		project.ErrInvalidDeliverableTransition,
		project.ErrDeliverableArchived,
		project.ErrDeliverableNotArchived,
		projectports.ErrDeliverableMilestoneProjectMismatch,
		recurrence.ErrSeriesNotActive,
		recurrence.ErrSeriesNotPaused,
		recurrence.ErrSeriesExhausted,
		recurrenceports.ErrTemplateTaskArchived,
		tagports.ErrTaskArchived,
	):
		return protocol.CodeFailedPrecondition

	default:
		return ""
	}
}
