package knowledge

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type DocumentIndex = domain.DocumentIndex
type DocumentBatch = domain.DocumentBatch

type DocumentService interface {
	DocumentStatus(
		context.Context,
		id.UUID,
	) (DocumentIndex, error)

	IndexDocument(
		context.Context,
		id.UUID,
		bool,
	) (DocumentIndex, error)

	IndexPendingDocuments(
		context.Context,
		int,
	) (DocumentBatch, error)
}
