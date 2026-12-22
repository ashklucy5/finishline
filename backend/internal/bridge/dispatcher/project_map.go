package dispatcher

import (
	"context"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const projectMapView = "dependency-map"

type mapLayoutInput struct {
	ProjectID string  `json:"project_id"`
	NodeID    string  `json:"node_id"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Pinned    bool    `json:"pinned"`
	Revision  int64   `json:"revision"`
}

type mapEdgeKey struct {
	From id.UUID
	To   id.UUID
}

func registerProjectMap(
	handlers map[string]Handler,
	application *app.Application,
) {
	handlers["graph.map"] = typed(
		func(
			ctx context.Context,
			input projectIntelligenceInput,
		) (object, error) {
			projectID, err := parseID(input.ProjectID)
			if err != nil {
				return nil, err
			}

			service := application.GraphReadModel()

			if service == nil {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			snapshot, err := service.GetProjectGraph(
				ctx,
				projectID,
			)
			if err != nil {
				return nil, err
			}

			positions, err := service.GetLayout(
				ctx,
				projectID,
				projectMapView,
			)

			layoutAvailable := true

			if errors.Is(
				err,
				readmodel.ErrLayoutRepositoryUnavailable,
			) {
				layoutAvailable = false
			} else if err != nil {
				return nil, err
			}

			result, err := projectMapPresentation(
				snapshot,
				positions,
				layoutAvailable,
			)
			if err != nil {
				return nil, err
			}

			if err := ctx.Err(); err != nil {
				return nil, err
			}

			return result, nil
		},
	)

	handlers["graph.layout.save"] = typed(
		func(
			ctx context.Context,
			input mapLayoutInput,
		) (object, error) {
			projectID, err := parseID(input.ProjectID)
			if err != nil {
				return nil, err
			}

			nodeID, err := parseID(input.NodeID)
			if err != nil {
				return nil, err
			}

			updates := []readmodel.LayoutUpdate{
				{
					NodeID:           nodeID,
					X:                input.X,
					Y:                input.Y,
					Pinned:           input.Pinned,
					ExpectedRevision: input.Revision,
				},
			}

			if err := readmodel.ValidateLayoutUpdates(
				projectMapView,
				updates,
			); err != nil {
				return nil, errInvalidArgument
			}

			service := application.GraphReadModel()

			if service == nil {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			_, err = service.SaveLayout(
				ctx,
				projectID,
				projectMapView,
				updates,
				time.Now().UTC(),
			)

			switch {
			case errors.Is(err, readmodel.ErrLayoutConflict):
				return nil, bridgeFailure(
					protocol.CodeConflict,
				)

			case err != nil:
				return nil, err
			}

			return object{
				"saved": true,
			}, nil
		},
	)
}

func projectMapPresentation(
	snapshot *readmodel.Snapshot,
	positions []readmodel.LayoutPosition,
	layoutAvailable bool,
) (object, error) {
	if snapshot == nil || snapshot.Graph == nil {
		return nil, readmodel.ErrInvalidReadModel
	}

	analysis, err := snapshot.Graph.Analyze(
		graph.AnalysisInput{},
	)
	if err != nil {
		return nil, err
	}

	layers := make(map[id.UUID]int, len(snapshot.Tasks))

	for layer, tasks := range analysis.TopologicalLayers {
		for _, taskID := range tasks {
			layers[taskID] = layer
		}
	}

	evaluations := make(
		map[id.UUID]graph.NodeEvaluation,
		len(analysis.Nodes),
	)

	blockingEdges := make(map[mapEdgeKey]string)
	timingUnverified := make(map[id.UUID]bool)

	for _, evaluation := range analysis.Nodes {
		evaluations[evaluation.TaskID] = evaluation

		for _, dependency := range evaluation.BlockingStartDependencies {
			blockingEdges[mapEdgeKey{
				From: dependency.PredecessorTaskID,
				To:   dependency.SuccessorTaskID,
			}] = dependency.ReasonCode
		}

		for _, dependency := range evaluation.BlockingFinishDependencies {
			blockingEdges[mapEdgeKey{
				From: dependency.PredecessorTaskID,
				To:   dependency.SuccessorTaskID,
			}] = dependency.ReasonCode
		}
	}

	for _, dependency := range snapshot.Dependencies {
		if dependency.LagMinutes > 0 {
			timingUnverified[dependency.SuccessorTaskID] = true
		}
	}

	saved := make(
		map[id.UUID]readmodel.LayoutPosition,
		len(positions),
	)

	for _, position := range positions {
		saved[position.NodeID] = position
	}

	criticality, criticalEdges, duration, reason, truncated :=
		projectMapCriticalPath(snapshot)

	nodes := make([]object, 0, len(snapshot.Tasks))

	for _, task := range snapshot.Tasks {
		evaluation, exists := evaluations[task.ID]
		if !exists {
			return nil, readmodel.ErrInvalidReadModel
		}

		var position any
		var floatMinutes any
		var layoutRevision int64

		critical := false

		if value, exists := criticality[task.ID]; exists {
			critical = value.Critical
			floatMinutes = value.TotalFloatMinutes
		}

		if value, exists := saved[task.ID]; exists {
			layoutRevision = value.Revision

			if value.Pinned {
				position = object{
					"x": value.X,
					"y": value.Y,
				}
			}
		}

		nodes = append(nodes, object{
			"id":                task.ID.String(),
			"title":             task.Title,
			"status":            task.Status,
			"graph_state":       task.GraphState,
			"task_type":         task.TaskType,
			"layer":             layers[task.ID],
			"priority":          task.Priority,
			"revision":          task.Revision,
			"estimate_minutes":  task.EstimateMinutes,
			"parent_task_id":    stringID(task.ParentTaskID),
			"milestone_id":      stringID(task.MilestoneID),
			"start_blocked":     !evaluation.DependencyStartPermitted,
			"finish_blocked":    !evaluation.FinishPermitted,
			"timing_unverified": timingUnverified[task.ID],
			"critical":          critical,
			"float_minutes":     floatMinutes,
			"position":          position,
			"layout_revision":   layoutRevision,
		})
	}

	edges := make([]object, 0, len(snapshot.Dependencies))

	for _, dependency := range snapshot.Dependencies {
		key := mapEdgeKey{
			From: dependency.PredecessorTaskID,
			To:   dependency.SuccessorTaskID,
		}

		edges = append(edges, object{
			"from":        key.From.String(),
			"to":          key.To.String(),
			"type":        dependency.Type,
			"lag_minutes": dependency.LagMinutes,
			"reason_code": blockingEdges[key],
			"critical":    criticalEdges[key],
		})
	}

	milestones := make([]object, 0, len(snapshot.Milestones))

	for _, milestone := range snapshot.Milestones {
		milestones = append(milestones, object{
			"id":           milestone.ID.String(),
			"title":        milestone.Title,
			"status":       milestone.Status,
			"target_at_ms": milestone.TargetAtMS,
		})
	}

	return object{
		"version":                  1,
		"project_id":               snapshot.ProjectID.String(),
		"title":                    snapshot.Project.Title,
		"graph_revision":           snapshot.GraphRevision,
		"scope":                    "local_project_dependencies",
		"loaded_at":                snapshot.LoadedAt,
		"nodes":                    nodes,
		"edges":                    edges,
		"milestones":               milestones,
		"layout_available":         layoutAvailable,
		"critical_path_minutes":    duration,
		"critical_path_reason":     reason,
		"critical_paths_truncated": truncated,
	}, nil
}

func projectMapCriticalPath(
	snapshot *readmodel.Snapshot,
) (
	map[id.UUID]graph.TaskCriticality,
	map[mapEdgeKey]bool,
	*int64,
	string,
	bool,
) {
	criticality := make(map[id.UUID]graph.TaskCriticality)
	edges := make(map[mapEdgeKey]bool)

	if len(snapshot.Tasks) == 0 {
		return criticality, edges, nil, "no_tasks", false
	}

	durations := make(map[id.UUID]int64, len(snapshot.Tasks))
	parents := make(map[id.UUID]bool)

	for _, task := range snapshot.Tasks {
		if task.ParentTaskID != nil {
			parents[*task.ParentTaskID] = true
		}
	}

	for _, task := range snapshot.Tasks {
		if parents[task.ID] {
			return criticality, edges, nil,
				"container_effort_unverified", false
		}

		if task.GraphState == graph.NodeUnavailable ||
			task.GraphState == graph.NodeSkipped {
			return criticality, edges, nil,
				"inactive_task_duration_unverified", false
		}

		if task.EstimateMinutes == nil ||
			*task.EstimateMinutes < 0 {
			return criticality, edges, nil,
				"missing_estimates", false
		}

		durations[task.ID] = *task.EstimateMinutes
	}

	result, err := snapshot.Graph.AnalyzeCriticalPath(
		graph.CriticalPathInput{
			Durations: durations,
		},
	)

	if err != nil {
		return criticality, edges, nil,
			"calculation_unavailable", false
	}

	for _, task := range result.Tasks {
		criticality[task.TaskID] = task
	}

	for _, path := range result.CriticalPaths {
		for i := 1; i < len(path); i++ {
			edges[mapEdgeKey{
				From: path[i-1],
				To:   path[i],
			}] = true
		}
	}

	duration := result.ProjectDurationMinutes

	return criticality,
		edges,
		&duration,
		"",
		result.CriticalPathsTruncated
}
