package ports

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
)

type Repository interface {
	Search(
		context.Context,
		string,
		domain.EntityType,
		int,
		int,
	) ([]domain.SearchResult, error)

	FindDuplicateCandidates(
		context.Context,
		string,
		int,
	) ([]domain.SearchResult, error)
}
