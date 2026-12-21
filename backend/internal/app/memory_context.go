package app

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/search"
	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/memory"
)

// MemoryContext combines scoped memory with deterministic local guidance.
func (a *Application) MemoryContext(
	ctx context.Context,
	q search.ContextQuery,
) (memory.Report, error) {
	if a == nil {
		return memory.Report{}, domain.ErrContextUnavailable
	}

	source, ok := a.Search().(search.ContextService)
	if !ok {
		return memory.Report{}, domain.ErrContextUnavailable
	}

	snapshot, err := source.ReadContext(ctx, q)
	if err != nil {
		return memory.Report{}, err
	}

	return memory.Build(ctx, snapshot)
}
