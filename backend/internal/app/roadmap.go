package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	graphengine "github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	graphreadmodel "github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	roadmapengine "github.com/ashklucy5/finishline/backend/internal/intelligence/roadmap"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrGraphIntelligenceUnavailable = errors.New(
		"Project graph intelligence is unavailable",
	)
	ErrInvalidGraphRequest = errors.New(
		"invalid Project graph request",
	)
)

// LoadProjectGraph returns the current revision-consistent Project graph.
func (a *Application) LoadProjectGraph(
	ctx context.Context,
	projectID id.UUID,
) (*graphreadmodel.Snapshot, error) {
	service, err := a.graphReadModelService()
	if err != nil {
		return nil, err
	}

	if ctx == nil {
		return nil, ErrInvalidGraphRequest
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if projectID.IsZero() {
		return nil, graphreadmodel.ErrProjectNotFound
	}

	return service.GetProjectGraph(ctx, projectID)
}

// BuildProjectRoadmap returns the deterministic Project roadmap projection.
func (a *Application) BuildProjectRoadmap(
	ctx context.Context,
	projectID id.UUID,
	options roadmapengine.ProjectionOptions,
) (*roadmapengine.ProjectRoadmap, error) {
	snapshot, err := a.LoadProjectGraph(ctx, projectID)
	if err != nil {
		return nil, err
	}

	result, err := roadmapengine.BuildProjectRoadmap(
		snapshot,
		options,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"build Project roadmap: %w",
			err,
		)
	}

	return result, nil
}

// AnalyzeProjectCriticalPath calculates CPM using exact Task duration
// estimates from the current Project graph.
//
// Missing estimates are returned explicitly rather than invented.
func (a *Application) AnalyzeProjectCriticalPath(
	ctx context.Context,
	projectID id.UUID,
) (*graphengine.CriticalPathResult, error) {
	snapshot, err := a.LoadProjectGraph(ctx, projectID)
	if err != nil {
		return nil, err
	}

	durations := make(map[id.UUID]int64, len(snapshot.Tasks))
	missing := make(
		[]roadmapengine.MissingDurationEstimate,
		0,
	)

	for _, task := range snapshot.Tasks {
		if task.EstimateMinutes == nil {
			missing = append(
				missing,
				roadmapengine.MissingDurationEstimate{
					TaskID: task.ID,
					Title:  task.Title,
				},
			)
			continue
		}

		if *task.EstimateMinutes < 0 {
			return nil, fmt.Errorf(
				"%w: Task %s",
				graphengine.ErrInvalidDurationEstimate,
				task.ID.String(),
			)
		}

		durations[task.ID] = *task.EstimateMinutes
	}

	if len(missing) > 0 {
		sort.Slice(missing, func(i, j int) bool {
			return missing[i].TaskID.String() <
				missing[j].TaskID.String()
		})

		return nil, &roadmapengine.MissingDurationEstimatesError{
			Tasks: missing,
		}
	}

	result, err := snapshot.Graph.AnalyzeCriticalPath(
		graphengine.CriticalPathInput{
			Durations: durations,
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"analyze Project critical path: %w",
			err,
		)
	}

	return &result, nil
}

// AnalyzeProjectRoadmapImpact evaluates a What-If duration scenario.
//
// This operation is read-only and does not change canonical Project,
// Milestone, Task or dependency records.
func (a *Application) AnalyzeProjectRoadmapImpact(
	ctx context.Context,
	projectID id.UUID,
	input roadmapengine.RoadmapImpactInput,
) (*roadmapengine.RoadmapImpactResult, error) {
	snapshot, err := a.LoadProjectGraph(ctx, projectID)
	if err != nil {
		return nil, err
	}

	result, err := roadmapengine.AnalyzeRoadmapImpact(
		snapshot,
		input,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"analyze Project roadmap impact: %w",
			err,
		)
	}

	return result, nil
}

// GetProjectGraphLayout returns the saved positions for a Project graph view.
func (a *Application) GetProjectGraphLayout(
	ctx context.Context,
	projectID id.UUID,
	viewID string,
) ([]graphreadmodel.LayoutPosition, error) {
	service, err := a.graphReadModelService()
	if err != nil {
		return nil, err
	}

	if ctx == nil {
		return nil, ErrInvalidGraphRequest
	}

	return service.GetLayout(
		ctx,
		projectID,
		viewID,
	)
}

// SaveProjectGraphLayout persists approved manual graph positions.
//
// Layout updates are independent of canonical Task records and do not
// increment the Project graph revision.
func (a *Application) SaveProjectGraphLayout(
	ctx context.Context,
	projectID id.UUID,
	viewID string,
	updates []graphreadmodel.LayoutUpdate,
	occurredAt time.Time,
) ([]graphreadmodel.LayoutPosition, error) {
	service, err := a.graphReadModelService()
	if err != nil {
		return nil, err
	}

	if ctx == nil {
		return nil, ErrInvalidGraphRequest
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return service.SaveLayout(
		ctx,
		projectID,
		viewID,
		updates,
		occurredAt,
	)
}

func (a *Application) graphReadModelService() (
	*graphreadmodel.Service,
	error,
) {
	if a == nil {
		return nil, ErrGraphIntelligenceUnavailable
	}

	service := a.GraphReadModel()
	if service == nil {
		return nil, ErrGraphIntelligenceUnavailable
	}

	return service, nil
}
