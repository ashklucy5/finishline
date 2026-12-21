package sqlite

import (
	"context"

	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var _ cognitive.RouteExecutionRepository = (*Repository)(nil)

// LoadRouteExecution reads the latest approved route, its source journals,
// canonical Task records and dependencies from one database snapshot.
func (r *Repository) LoadRouteExecution(
	ctx context.Context,
	taskID id.UUID,
) (cognitive.RouteExecution, error) {
	var zero cognitive.RouteExecution

	if err := routeContext(ctx, taskID); err != nil {
		return zero, err
	}

	tx, err := r.reader.BeginTx(ctx, nil)
	if err != nil {
		return zero, err
	}
	defer tx.Rollback()

	l, err := readRouteLedger(ctx, tx, taskID)
	if err != nil {
		return zero, err
	}

	if !l.live {
		return zero, ErrTaskUnavailable
	}

	rec, ok := l.state.LatestApproved()
	if !ok {
		return zero, cognitive.ErrNoApprovedRoute
	}

	if rec.Stale {
		return zero, cognitive.ErrStaleRoute
	}

	route, err := rec.Proposal.Route(l.root, l.history)
	if err != nil {
		return zero, err
	}

	ids, err := cognitive.SelectedRouteTaskIDs(
		l.root,
		l.history,
		route,
	)
	if err != nil {
		return zero, err
	}

	component, err := tasksqlite.ReadExecutionComponent(
		ctx,
		tx,
		ids,
	)
	if err != nil {
		return zero, err
	}

	result, err := cognitive.BuildRouteExecution(
		l.root,
		l.history,
		rec,
		component.Tasks,
		component.Dependencies,
		component.HierarchyOverlap,
	)
	if err != nil {
		return zero, err
	}

	if err = tx.Commit(); err != nil {
		return zero, err
	}

	return result, nil
}
