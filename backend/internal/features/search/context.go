package search

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
)

type ContextQuery = domain.ContextQuery
type ContextSnapshot = domain.ContextSnapshot

// Optional extension preserves compatibility with existing search adapters.
type ContextService interface {
	ReadContext(
		context.Context,
		ContextQuery,
	) (ContextSnapshot, error)
}
