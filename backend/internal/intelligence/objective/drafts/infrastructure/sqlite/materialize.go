package sqlite

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	goaldomain "github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	historydomain "github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	historysqlite "github.com/ashklucy5/finishline/backend/internal/features/history/infrastructure/sqlite"
	projectdomain "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	projectsqlite "github.com/ashklucy5/finishline/backend/internal/features/projects/infrastructure/sqlite"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type MaterializationInput struct {
	Evaluation semantic.EvaluationInputV2
	LifeAreaID string
	Deadline   *taskdomain.Deadline
}

func MaterializeObjective(ctx context.Context, tx *sql.Tx, r drafts.Revision, i MaterializationInput,
	request semantic.EvaluationRequestV2, proposal semantic.EvaluationResponseV2,
	routeID, zone string, at time.Time) (id.UUID, error) {
	var route *semantic.EvaluationRouteV2
	for n := range proposal.Plan.Routes {
		if proposal.Plan.Routes[n].ID == routeID {
			route = &proposal.Plan.Routes[n]
			break
		}
	}
	if route == nil {
		return id.UUID{}, errors.New("explicit valid route selection required")
	}
	actions := map[string]semantic.EvaluationActionV2{}
	for _, v := range proposal.Plan.Actions {
		actions[v.ID] = v
	}
	var areaID *id.UUID
	if i.LifeAreaID != "" {
		area, err := id.Parse(i.LifeAreaID)
		if err != nil {
			return id.UUID{}, err
		}
		var found int
		if err := tx.QueryRowContext(ctx, "SELECT 1 FROM life_areas WHERE id=? AND archived_at_ms IS NULL", area.Bytes()).Scan(&found); err != nil {
			return id.UUID{}, err
		}
		areaID = &area
	}
	projectID, err := id.NewUUIDv7At(at)
	if err != nil {
		return id.UUID{}, err
	}
	project, err := projectdomain.NewProject(projectID, projectdomain.CreateParams{
		Title: i.Evaluation.TaskTitle, Description: i.Evaluation.Context.Text, Timezone: zone,
	}, at)
	if err != nil {
		return id.UUID{}, err
	}
	if err := projectsqlite.CreateProjectInTransaction(ctx, tx, project); err != nil {
		return id.UUID{}, err
	}

	// The draft ID is also the new canonical root Task ID, in a different
	// table namespace. This stable mapping shares one budget with its children.
	rootID := r.DraftID
	root, err := taskdomain.NewTask(rootID, taskdomain.TaskCreateParams{
		ProjectID: &projectID, LifeAreaID: areaID, Title: i.Evaluation.TaskTitle,
		Description: i.Evaluation.Context.Text, Deadline: i.Deadline,
	}, at)
	if err != nil {
		return id.UUID{}, err
	}
	if err := tasksqlite.CreateInTransaction(ctx, tx, root); err != nil {
		return id.UUID{}, err
	}

	goalIDs := make([]id.UUID, len(i.Evaluation.Goals))
	for n, g := range i.Evaluation.Goals {
		if areaID == nil {
			return id.UUID{}, drafts.ErrInvalid
		}
		goalID, err := id.NewUUIDv7At(at)
		if err != nil {
			return id.UUID{}, err
		}
		goal, err := goaldomain.NewGoal(goalID, goaldomain.CreateParams{
			AreaID: *areaID, Title: g.Title, Outcome: g.Outcome, SuccessCriteria: strings.Join(g.SuccessCriteria, "\n"),
		}, at)
		if err != nil {
			return id.UUID{}, err
		}
		v := goal.Snapshot()
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO goals(id,area_id,title,outcome,success_criteria,status,priority,created_at_ms,updated_at_ms,revision)
			VALUES(?,?,?,?,?,?,?,?,?,?)`,
			v.ID.Bytes(), v.AreaID.Bytes(), v.Title, v.Outcome, v.SuccessCriteria, string(v.Status), int(v.Priority),
			v.CreatedAt.UnixMilli(), v.UpdatedAt.UnixMilli(), v.Revision); err != nil {
			return id.UUID{}, err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO goal_projects(goal_id,project_id,contribution_weight) VALUES(?,?,1)", goalID.Bytes(), projectID.Bytes()); err != nil {
			return id.UUID{}, err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO task_goal_links(task_id,goal_id) VALUES(?,?)", rootID.Bytes(), goalID.Bytes()); err != nil {
			return id.UUID{}, err
		}
		goalIDs[n] = goalID
	}

	canonical := map[string]id.UUID{}
	for _, alias := range route.ActionIDs {
		action, ok := actions[alias]
		if !ok {
			return id.UUID{}, drafts.ErrInvalid
		}
		taskID, err := id.NewUUIDv7At(at)
		if err != nil {
			return id.UUID{}, err
		}
		var estimate *taskdomain.DurationEstimate
		if action.Effort.LikelyMinutes != 0 || action.Effort.PessimisticMinutes != 0 || action.Effort.OptimisticMinutes != 0 {
			estimate, err = taskdomain.NewDurationEstimate(action.Effort.OptimisticMinutes, action.Effort.LikelyMinutes, action.Effort.PessimisticMinutes)
			if err != nil {
				return id.UUID{}, err
			}
		}
		task, err := taskdomain.NewTask(taskID, taskdomain.TaskCreateParams{
			ProjectID: &projectID, LifeAreaID: areaID, ParentTaskID: &rootID,
			Title: action.Title, Estimate: estimate,
		}, at)
		if err != nil {
			return id.UUID{}, err
		}
		if err := tasksqlite.CreateInTransaction(ctx, tx, task); err != nil {
			return id.UUID{}, err
		}
		canonical[alias] = taskID
		for _, goalRef := range action.GoalRefs {
			index, ok := request.GoalIndex(goalRef)
			if !ok || index < 0 || index >= len(goalIDs) {
				return id.UUID{}, semantic.ErrEvaluationEvidence
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO task_goal_links(task_id,goal_id) VALUES(?,?)", taskID.Bytes(), goalIDs[index].Bytes()); err != nil {
				return id.UUID{}, err
			}
		}
		if err := createCompletionEvidence(ctx, tx, taskID, action.CompletionEvidence, at); err != nil {
			return id.UUID{}, err
		}
	}
	for _, alias := range route.ActionIDs {
		for _, predecessor := range actions[alias].After {
			before, ok := canonical[predecessor]
			if !ok {
				return id.UUID{}, drafts.ErrInvalid
			}
			after := canonical[alias]
			if _, err := taskdomain.NewTaskDependency(before, after, taskdomain.DependencyFinishToStart, 0); err != nil {
				return id.UUID{}, err
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO task_dependencies(predecessor_task_id,successor_task_id,dependency_type,lag_minutes)
				VALUES(?,?,'finish_to_start',0)`, before.Bytes(), after.Bytes()); err != nil {
				return id.UUID{}, err
			}
		}
	}
	if err := createCompletionEvidence(ctx, tx, rootID, proposal.Plan.Evidence, at); err != nil {
		return id.UUID{}, err
	}
	baseline, err := ApprovalBaseline(ctx, tx, projectID, rootID)
	if err != nil {
		return id.UUID{}, err
	}
	mapping := map[string]string{}
	for key, value := range canonical {
		mapping[key] = value.String()
	}
	payload, err := json.Marshal(map[string]any{
		"draft_id": r.DraftID.String(), "approved_revision": r.Number,
		"proposal_digest": hex.EncodeToString(r.ProposalDigest[:]), "route_id": routeID,
		"root_task_id": rootID.String(), "actions": mapping, "baseline": hex.EncodeToString(baseline[:]),
	})
	if err != nil {
		return id.UUID{}, err
	}
	eventID, err := id.NewUUIDv7At(at)
	if err != nil {
		return id.UUID{}, err
	}
	event, err := historydomain.Reconstitute(historydomain.Snapshot{
		ID: eventID, AggregateType: historydomain.AggregateProject, AggregateID: projectID,
		EventType: "objective_draft_approved", EventVersion: 1, SourceRevision: 1, Payload: payload, OccurredAt: at,
	})
	if err != nil {
		return id.UUID{}, err
	}
	if err := historysqlite.AppendInTransaction(ctx, tx, event); err != nil {
		return id.UUID{}, err
	}
	return projectID, nil
}

func createCompletionEvidence(ctx context.Context, tx *sql.Tx, taskID id.UUID, evidence string, at time.Time) error {
	if strings.TrimSpace(evidence) == "" {
		return nil
	}
	itemID, err := id.NewUUIDv7At(at)
	if err != nil {
		return err
	}
	item, err := taskdomain.NewDefinitionOfDoneItem(itemID, taskdomain.DefinitionItemCreateParams{
		TaskID: taskID, Title: evidence, Required: true, Position: 0,
	}, at)
	if err != nil {
		return err
	}
	v := item.Snapshot()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO task_definition_items(id,task_id,title,description,required,position,status,created_at_ms,updated_at_ms,revision)
		VALUES(?,?,?,?,?,?,?,?,?,?)`,
		v.ID.Bytes(), v.TaskID.Bytes(), v.Title, v.Description, v.Required, v.Position, string(v.Status),
		v.CreatedAt.UnixMilli(), v.UpdatedAt.UnixMilli(), v.Revision)
	return err
}
