package app

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/dashboard"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
)

// Dashboard returns a fresh, compact, local-first read model.
// The graph read-model adapter captures the source in one read transaction.
func (a *Application) Dashboard(
	ctx context.Context,
	query readmodel.DashboardQuery,
) (dashboard.Report, error) {
	service, err := a.graphReadModelService()
	if err != nil {
		return dashboard.Report{}, err
	}

	source, err := service.LoadDashboardSource(ctx, query)
	if err != nil {
		return dashboard.Report{}, err
	}

	return dashboard.Build(ctx, source)
}
