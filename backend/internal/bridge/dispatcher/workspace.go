package dispatcher

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics"
	"github.com/ashklucy5/finishline/backend/internal/features/goals"
	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	"github.com/ashklucy5/finishline/backend/internal/features/projects"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence"
	"github.com/ashklucy5/finishline/backend/internal/features/tags"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskapp "github.com/ashklucy5/finishline/backend/internal/features/tasks/application"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type workspaceField struct {
	wire     string
	command  string
	uuid     bool
	required bool
}

func field(wire, command string) workspaceField {
	return workspaceField{
		wire:    wire,
		command: command,
	}
}

func uuidField(
	wire string,
	command string,
	required bool,
) workspaceField {
	return workspaceField{
		wire:     wire,
		command:  command,
		uuid:     true,
		required: required,
	}
}

func revisionFields(key string) []workspaceField {
	return []workspaceField{
		uuidField("id", key, true),
		{
			wire:     "revision",
			command:  "ExpectedRevision",
			required: true,
		},
	}
}

func combineFields(
	first []workspaceField,
	second ...workspaceField,
) []workspaceField {
	result := append([]workspaceField{}, first...)

	return append(result, second...)
}

// workspaceCommand maps explicitly allowed native request fields
// to typed application commands.
func workspaceCommand[I, E, O any](
	run func(context.Context, I) (E, error),
	output func(E) O,
	fields ...workspaceField,
) Handler {
	return typed(func(
		ctx context.Context,
		input map[string]json.RawMessage,
	) (O, error) {
		var zero O
		var command I

		mapped := make(
			map[string]json.RawMessage,
			len(input),
		)

		allowed := make(
			map[string]workspaceField,
			len(fields),
		)

		for _, f := range fields {
			allowed[f.wire] = f

			if f.required {
				value, exists := input[f.wire]

				if !exists ||
					bytes.Equal(
						bytes.TrimSpace(value),
						[]byte("null"),
					) {
					return zero, errInvalidArgument
				}
			}
		}

		for key, value := range input {
			f, exists := allowed[key]

			if !exists {
				return zero, errInvalidArgument
			}

			if key == "revision" {
				var revision int64

				if err := json.Unmarshal(
					value,
					&revision,
				); err != nil || revision < 1 {
					return zero, errInvalidArgument
				}
			}

			if f.uuid &&
				!bytes.Equal(
					bytes.TrimSpace(value),
					[]byte("null"),
				) {
				var text string

				if err := json.Unmarshal(
					value,
					&text,
				); err != nil {
					return zero, errInvalidArgument
				}

				key, err := parseID(text)
				if err != nil {
					return zero, err
				}

				value, err = json.Marshal(key)
				if err != nil {
					return zero, err
				}
			}

			mapped[f.command] = value
		}

		raw, err := json.Marshal(mapped)
		if err != nil {
			return zero, err
		}

		decoder := json.NewDecoder(
			bytes.NewReader(raw),
		)

		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&command); err != nil {
			return zero, errInvalidArgument
		}

		result, err := run(ctx, command)
		if err != nil {
			return zero, err
		}

		return output(result), nil
	})
}

func workspaceRemoval[I any](
	run func(context.Context, I) error,
	fields ...workspaceField,
) Handler {
	return workspaceCommand(
		func(
			ctx context.Context,
			input I,
		) (bool, error) {
			err := run(ctx, input)

			return err == nil, err
		},
		func(removed bool) object {
			return object{
				"removed": removed,
			}
		},
		fields...,
	)
}

type workspacePageInput struct {
	pageInput

	ParentID string `json:"parent_id"`
}

func workspaceList[E any](
	load func(
		context.Context,
		workspacePageInput,
	) ([]*E, error),
	output func(*E) object,
) Handler {
	return typed(func(
		ctx context.Context,
		input workspacePageInput,
	) ([]object, error) {
		limit, offset, err := input.bounds()
		if err != nil {
			return nil, err
		}

		input.Limit = limit
		input.Offset = offset

		items, err := load(ctx, input)
		if err != nil {
			return nil, err
		}

		return convertList(items, output), nil
	})
}

func sliceWorkspacePage[E any](
	items []*E,
	input workspacePageInput,
) []*E {
	start := min(
		input.Offset,
		len(items),
	)

	end := min(
		start+input.Limit,
		len(items),
	)

	return items[start:end]
}

func registerWorkspaceLifecycle[
	E, Archive, Restore, Change any,
](
	handlers map[string]Handler,
	prefix string,
	key string,
	archive func(context.Context, Archive) (*E, error),
	restore func(context.Context, Restore) (*E, error),
	change func(context.Context, Change) (*E, error),
	output func(*E) object,
) {
	handlers[prefix+".archive"] = workspaceCommand(
		archive,
		output,
		revisionFields(key)...,
	)

	handlers[prefix+".restore"] = workspaceCommand(
		restore,
		output,
		revisionFields(key)...,
	)

	handlers[prefix+".change_status"] = workspaceCommand(
		change,
		output,
		combineFields(
			revisionFields(key),
			field("status", "Status"),
		)...,
	)
}

func registerWorkspace(
	handlers map[string]Handler,
	a *app.Application,
) {
	registerLifeAreas(
		handlers,
		a.LifeAreas(),
	)

	registerGoals(
		handlers,
		a.Goals(),
	)

	registerGoalMetrics(
		handlers,
		a.GoalMetrics(),
	)

	registerProjectPlanning(
		handlers,
		a.Planning(),
	)

	registerWorkspaceDependencies(
		handlers,
		a.TaskRelationships(),
	)

	registerWorkspaceTags(
		handlers,
		a.Tags(),
	)

	registerWorkspaceRecurrence(
		handlers,
		a.Recurrence(),
	)
}

func lifeAreaOutput(value *lifeareas.LifeArea) object {
	s := value.Snapshot()

	return object{
		"id":          s.ID.String(),
		"name":        s.Name,
		"description": s.Description,
		"color":       s.Color,
		"sort_order":  s.SortOrder,
		"archived_at": s.ArchivedAt,
		"created_at":  s.CreatedAt,
		"updated_at":  s.UpdatedAt,
		"revision":    s.Revision,
	}
}

func registerLifeAreas(
	h map[string]Handler,
	s lifeareas.Service,
) {
	if s == nil {
		return
	}

	fields := []workspaceField{
		field("name", "Name"),
		field("description", "Description"),
		field("color", "Color"),
		field("sort_order", "SortOrder"),
	}

	h["life_area.create"] = workspaceCommand(
		s.CreateLifeArea,
		lifeAreaOutput,
		fields...,
	)

	h["life_area.update"] = workspaceCommand(
		s.UpdateLifeArea,
		lifeAreaOutput,
		combineFields(
			revisionFields("LifeAreaID"),
			fields...,
		)...,
	)

	h["life_area.get"] = entityHandler(
		s.GetLifeArea,
		lifeAreaOutput,
	)

	h["life_area.list"] = workspaceList(
		func(
			ctx context.Context,
			p workspacePageInput,
		) ([]*lifeareas.LifeArea, error) {
			return s.ListLifeAreas(
				ctx,
				lifeareas.ListLifeAreasQuery{
					IncludeArchived: p.IncludeArchived,
					Limit:           p.Limit,
					Offset:          p.Offset,
				},
			)
		},
		lifeAreaOutput,
	)

	h["life_area.archive"] = workspaceCommand(
		s.ArchiveLifeArea,
		lifeAreaOutput,
		revisionFields("LifeAreaID")...,
	)

	h["life_area.restore"] = workspaceCommand(
		s.RestoreLifeArea,
		lifeAreaOutput,
		revisionFields("LifeAreaID")...,
	)
}

func goalOutput(value *goals.Goal) object {
	s := value.Snapshot()

	return object{
		"id":               s.ID.String(),
		"area_id":          s.AreaID.String(),
		"title":            s.Title,
		"outcome":          s.Outcome,
		"success_criteria": s.SuccessCriteria,
		"target_date":      s.TargetDate,
		"priority":         s.Priority,
		"status":           s.Status,
		"created_at":       s.CreatedAt,
		"updated_at":       s.UpdatedAt,
		"revision":         s.Revision,
		"deleted_at":       s.DeletedAt,
	}
}

func registerGoals(
	h map[string]Handler,
	s goals.Service,
) {
	if s == nil {
		return
	}

	fields := []workspaceField{
		uuidField("area_id", "AreaID", true),
		field("title", "Title"),
		field("outcome", "Outcome"),
		field("success_criteria", "SuccessCriteria"),
		field("target_date", "TargetDate"),
		field("priority", "Priority"),
	}

	h["goal.create"] = workspaceCommand(
		s.CreateGoal,
		goalOutput,
		fields...,
	)

	h["goal.update"] = workspaceCommand(
		s.UpdateGoal,
		goalOutput,
		combineFields(
			revisionFields("GoalID"),
			fields...,
		)...,
	)

	h["goal.get"] = entityHandler(
		s.GetGoal,
		goalOutput,
	)

	h["goal.list"] = workspaceList(
		func(
			ctx context.Context,
			p workspacePageInput,
		) ([]*goals.Goal, error) {
			var areaID *id.UUID

			if p.ParentID != "" {
				key, err := parseID(p.ParentID)
				if err != nil {
					return nil, err
				}

				areaID = &key
			}

			return s.ListGoals(
				ctx,
				goals.ListGoalsQuery{
					AreaID:          areaID,
					IncludeArchived: p.IncludeArchived,
					Limit:           p.Limit,
					Offset:          p.Offset,
				},
			)
		},
		goalOutput,
	)

	registerWorkspaceLifecycle(
		h,
		"goal",
		"GoalID",
		s.ArchiveGoal,
		s.RestoreGoal,
		s.ChangeGoalStatus,
		goalOutput,
	)
}

func goalMetricOutput(
	value *goalmetrics.GoalMetric,
) object {
	s := value.Snapshot()

	progress := value.Progress()

	return object{
		"id":                  s.ID.String(),
		"goal_id":             s.GoalID.String(),
		"name":                s.Name,
		"target_value":        s.TargetValue,
		"current_value":       s.CurrentValue,
		"baseline_value":      s.BaselineValue,
		"unit":                s.Unit,
		"direction":           s.Direction,
		"maintain_min_value":  s.MaintainMinValue,
		"maintain_max_value":  s.MaintainMaxValue,
		"created_at":          s.CreatedAt,
		"updated_at":          s.UpdatedAt,
		"revision":            s.Revision,
		"progress_percentage": progress.Percentage,
		"satisfied":           progress.Satisfied,
		"maintain_state":      progress.MaintainState,
		"needs_configuration": progress.NeedsConfiguration,
	}
}

func registerGoalMetrics(
	h map[string]Handler,
	s goalmetrics.Service,
) {
	if s == nil {
		return
	}

	fields := []workspaceField{
		field("name", "Name"),
		field("target_value", "TargetValue"),
		field("baseline_value", "BaselineValue"),
		field("unit", "Unit"),
		field("direction", "Direction"),
		field(
			"maintain_min_value",
			"MaintainMinValue",
		),
		field(
			"maintain_max_value",
			"MaintainMaxValue",
		),
	}

	h["goal_metric.create"] = workspaceCommand(
		s.CreateGoalMetric,
		goalMetricOutput,
		combineFields(
			fields,
			uuidField("goal_id", "GoalID", true),
			field("current_value", "CurrentValue"),
		)...,
	)

	h["goal_metric.update"] = workspaceCommand(
		s.UpdateGoalMetric,
		goalMetricOutput,
		combineFields(
			revisionFields("MetricID"),
			fields...,
		)...,
	)

	h["goal_metric.measure"] = workspaceCommand(
		s.RecordGoalMetricMeasurement,
		goalMetricOutput,
		combineFields(
			revisionFields("MetricID"),
			workspaceField{
				wire:     "value",
				command:  "Value",
				required: true,
			},
		)...,
	)

	h["goal_metric.get"] = entityHandler(
		s.GetGoalMetric,
		goalMetricOutput,
	)

	h["goal_metric.list"] = workspaceList(
		func(
			ctx context.Context,
			p workspacePageInput,
		) ([]*goalmetrics.GoalMetric, error) {
			key, err := parseID(p.ParentID)
			if err != nil {
				return nil, err
			}

			return s.ListGoalMetrics(
				ctx,
				goalmetrics.ListGoalMetricsQuery{
					GoalID: key,
					Limit:  p.Limit,
					Offset: p.Offset,
				},
			)
		},
		goalMetricOutput,
	)
}

func milestoneOutput(
	value *projects.Milestone,
) object {
	s := value.Snapshot()

	return object{
		"id":          s.ID.String(),
		"project_id":  s.ProjectID.String(),
		"title":       s.Title,
		"description": s.Description,
		"target_at":   s.TargetAt,
		"sequence":    s.Sequence,
		"status":      s.Status,
		"revision":    s.Revision,
		"created_at":  s.CreatedAt,
		"updated_at":  s.UpdatedAt,
		"deleted_at":  s.DeletedAt,
	}
}

func deliverableOutput(
	value *projects.Deliverable,
) object {
	s := value.Snapshot()

	return object{
		"id":                  s.ID.String(),
		"project_id":          s.ProjectID.String(),
		"milestone_id":        stringID(s.MilestoneID),
		"title":               s.Title,
		"acceptance_criteria": s.AcceptanceCriteria,
		"status":              s.Status,
		"revision":            s.Revision,
		"created_at":          s.CreatedAt,
		"updated_at":          s.UpdatedAt,
		"deleted_at":          s.DeletedAt,
	}
}

func registerProjectPlanning(
	h map[string]Handler,
	s projects.PlanningService,
) {
	if s == nil {
		return
	}

	milestoneFields := []workspaceField{
		field("title", "Title"),
		field("description", "Description"),
		field("target_at", "TargetAt"),
		field("sequence", "Sequence"),
	}

	h["milestone.create"] = workspaceCommand(
		s.CreateMilestone,
		milestoneOutput,
		combineFields(
			milestoneFields,
			uuidField(
				"project_id",
				"ProjectID",
				true,
			),
		)...,
	)

	h["milestone.update"] = workspaceCommand(
		s.UpdateMilestone,
		milestoneOutput,
		combineFields(
			revisionFields("MilestoneID"),
			milestoneFields...,
		)...,
	)

	h["milestone.get"] = entityHandler(
		s.GetMilestone,
		milestoneOutput,
	)

	h["milestone.list"] = workspaceList(
		func(
			ctx context.Context,
			p workspacePageInput,
		) ([]*projects.Milestone, error) {
			key, err := parseID(p.ParentID)
			if err != nil {
				return nil, err
			}

			return s.ListMilestones(
				ctx,
				projects.ListMilestonesQuery{
					ProjectID:       key,
					IncludeArchived: p.IncludeArchived,
					Limit:           p.Limit,
					Offset:          p.Offset,
				},
			)
		},
		milestoneOutput,
	)

	registerWorkspaceLifecycle(
		h,
		"milestone",
		"MilestoneID",
		s.ArchiveMilestone,
		s.RestoreMilestone,
		s.ChangeMilestoneStatus,
		milestoneOutput,
	)

	deliverableFields := []workspaceField{
		field("title", "Title"),
		field(
			"acceptance_criteria",
			"AcceptanceCriteria",
		),
		uuidField(
			"milestone_id",
			"MilestoneID",
			false,
		),
	}

	h["deliverable.create"] = workspaceCommand(
		s.CreateDeliverable,
		deliverableOutput,
		combineFields(
			deliverableFields,
			uuidField(
				"project_id",
				"ProjectID",
				true,
			),
		)...,
	)

	h["deliverable.update"] = workspaceCommand(
		s.UpdateDeliverable,
		deliverableOutput,
		combineFields(
			revisionFields("DeliverableID"),
			deliverableFields...,
		)...,
	)

	h["deliverable.get"] = entityHandler(
		s.GetDeliverable,
		deliverableOutput,
	)

	h["deliverable.list"] = workspaceList(
		func(
			ctx context.Context,
			p workspacePageInput,
		) ([]*projects.Deliverable, error) {
			key, err := parseID(p.ParentID)
			if err != nil {
				return nil, err
			}

			return s.ListDeliverablesByProject(
				ctx,
				projects.ListDeliverablesByProjectQuery{
					ProjectID:       key,
					IncludeArchived: p.IncludeArchived,
					Limit:           p.Limit,
					Offset:          p.Offset,
				},
			)
		},
		deliverableOutput,
	)

	registerWorkspaceLifecycle(
		h,
		"deliverable",
		"DeliverableID",
		s.ArchiveDeliverable,
		s.RestoreDeliverable,
		s.ChangeDeliverableStatus,
		deliverableOutput,
	)
}

func dependencyOutput(
	value *tasks.TaskDependency,
) object {
	s := value.Snapshot()

	return object{
		"predecessor_task_id": s.PredecessorTaskID.String(),
		"successor_task_id":   s.SuccessorTaskID.String(),
		"type":                s.Type,
		"lag_minutes":         s.LagMinutes,
	}
}

func registerWorkspaceDependencies(
	h map[string]Handler,
	s tasks.RelationshipService,
) {
	if s == nil {
		return
	}

	identity := []workspaceField{
		uuidField(
			"predecessor_task_id",
			"PredecessorTaskID",
			true,
		),
		uuidField(
			"successor_task_id",
			"SuccessorTaskID",
			true,
		),
	}

	fields := combineFields(
		identity,
		field("type", "Type"),
		field("lag_minutes", "LagMinutes"),
	)

	h["dependency.add"] = workspaceCommand(
		s.AddTaskDependency,
		dependencyOutput,
		fields...,
	)

	h["dependency.remove"] = workspaceRemoval(
		s.RemoveTaskDependency,
		identity...,
	)

	h["dependency.list"] = typed(
		func(
			ctx context.Context,
			input identityInput,
		) ([]object, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			items, err := s.ListTaskDependencies(
				ctx,
				key,
			)
			if err != nil {
				return nil, err
			}

			return convertList(
				items,
				dependencyOutput,
			), nil
		},
	)

	if updater, ok := s.(interface {
		UpdateTaskDependency(
			context.Context,
			taskapp.UpdateTaskDependencyCommand,
		) (*tasks.TaskDependency, error)
	}); ok {
		h["dependency.update"] = workspaceCommand(
			updater.UpdateTaskDependency,
			dependencyOutput,
			fields...,
		)
	}
}

func tagOutput(value *tags.Tag) object {
	s := value.Snapshot()

	return object{
		"id":         s.ID.String(),
		"name":       s.Name,
		"color":      s.Color,
		"created_at": s.CreatedAt,
	}
}

func registerWorkspaceTags(
	h map[string]Handler,
	s tags.Service,
) {
	if s == nil {
		return
	}

	h["tag.create"] = workspaceCommand(
		s.CreateTag,
		tagOutput,
		field("name", "Name"),
		field("color", "Color"),
	)

	h["tag.get"] = entityHandler(
		s.GetTag,
		tagOutput,
	)

	h["tag.list"] = workspaceList(
		func(
			ctx context.Context,
			p workspacePageInput,
		) ([]*tags.Tag, error) {
			items, err := s.ListTags(ctx)
			if err != nil {
				return nil, err
			}

			return sliceWorkspacePage(
				items,
				p,
			), nil
		},
		tagOutput,
	)

	h["tag.task_list"] = typed(
		func(
			ctx context.Context,
			input identityInput,
		) ([]object, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			items, err := s.ListTaskTags(
				ctx,
				key,
			)
			if err != nil {
				return nil, err
			}

			return convertList(
				items,
				tagOutput,
			), nil
		},
	)

	fields := []workspaceField{
		uuidField("task_id", "TaskID", true),
		uuidField("tag_id", "TagID", true),
	}

	h["tag.link"] = workspaceCommand(
		s.LinkTaskTag,
		func(_ *tags.TaskTagLink) object {
			return object{
				"linked": true,
			}
		},
		fields...,
	)

	h["tag.unlink"] = workspaceRemoval(
		s.UnlinkTaskTag,
		fields...,
	)
}

func recurrenceOutput(
	value *recurrence.Series,
) object {
	s := value.Snapshot()

	return object{
		"id":                  s.ID.String(),
		"template_task_id":    s.TemplateTaskID.String(),
		"rule":                s.Rule,
		"schedule":            s.Schedule,
		"last_occurrence_key": s.LastOccurrenceKey,
		"next_occurrence_key": s.NextOccurrenceKey,
		"next_generation_at":  s.NextGenerationAt,
		"generated_count":     s.GeneratedCount,
		"status":              s.Status,
		"revision":            s.Revision,
		"created_at":          s.CreatedAt,
		"updated_at":          s.UpdatedAt,
		"stopped_at":          s.StoppedAt,
	}
}

func registerWorkspaceRecurrence(
	h map[string]Handler,
	s recurrence.Service,
) {
	if s == nil {
		return
	}

	h["recurrence.create"] = workspaceCommand(
		s.CreateSeries,
		recurrenceOutput,
		uuidField(
			"template_task_id",
			"TemplateTaskID",
			true,
		),
		field("rule", "Rule"),
		field("schedule", "Schedule"),
	)

	h["recurrence.get"] = entityHandler(
		s.GetSeries,
		recurrenceOutput,
	)

	h["recurrence.list"] = workspaceList(
		func(
			ctx context.Context,
			p workspacePageInput,
		) ([]*recurrence.Series, error) {
			items, err := s.ListSeries(ctx)
			if err != nil {
				return nil, err
			}

			if p.ParentID != "" {
				taskID, err := parseID(p.ParentID)
				if err != nil {
					return nil, err
				}

				filtered := make(
					[]*recurrence.Series,
					0,
				)

				for _, item := range items {
					if item.Snapshot().
						TemplateTaskID == taskID {
						filtered = append(
							filtered,
							item,
						)
					}
				}

				items = filtered
			}

			return sliceWorkspacePage(
				items,
				p,
			), nil
		},
		recurrenceOutput,
	)

	h["recurrence.pause"] = workspaceCommand(
		s.PauseSeries,
		recurrenceOutput,
		revisionFields("SeriesID")...,
	)

	h["recurrence.resume"] = workspaceCommand(
		s.ResumeSeries,
		recurrenceOutput,
		revisionFields("SeriesID")...,
	)

	h["recurrence.stop"] = workspaceCommand(
		s.StopSeries,
		recurrenceOutput,
		revisionFields("SeriesID")...,
	)
}
