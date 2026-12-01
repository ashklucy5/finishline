package application

import (
	"github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CreateCaptureItemCommand struct {
	RawText string
	Source  domain.Source
}

type ListCaptureItemsQuery struct {
	Status          *domain.Status
	Source          *domain.Source
	IncludeArchived bool
	Limit           int
	Offset          int
}

type CaptureItemIDQuery struct {
	CaptureItemID id.UUID
}
