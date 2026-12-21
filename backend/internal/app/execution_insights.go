package app

import (
	"context"

	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/analytics"
)

// ExecutionInsights is the shared read model for CLI and future native clients.
// It has no AI provider dependency and performs no writes.
func (a *Application) ExecutionInsights(
	ctx context.Context,
	query execution.AnalyticsQuery,
) (analytics.ExecutionReport, error) {
	repo, err := a.Execution()
	if err != nil {
		return analytics.ExecutionReport{}, err
	}

	if query.Zone == "" {
		query.Zone = a.execution.zone
	}

	snapshot, err := repo.Analytics(ctx, query)
	if err != nil {
		return analytics.ExecutionReport{}, err
	}

	return analytics.BuildExecutionReport(snapshot), nil
}
