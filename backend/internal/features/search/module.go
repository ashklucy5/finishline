package search

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/search/application"
	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/search/ports"
)

type EntityType = domain.EntityType
type SearchResult = domain.SearchResult
type DuplicateSuggestion = domain.DuplicateSuggestion

type SearchQuery = application.SearchQuery
type DuplicateQuery = application.DuplicateQuery

const (
	EntityProject         = domain.EntityProject
	EntityTask            = domain.EntityTask
	EntityNote            = domain.EntityNote
	EntityProjectDecision = domain.EntityProjectDecision
)

type Service interface {
	Search(
		context.Context,
		SearchQuery,
	) ([]SearchResult, error)

	SuggestDuplicates(
		context.Context,
		DuplicateQuery,
	) ([]DuplicateSuggestion, error)
}

type Module struct {
	service Service
}

var _ Service = (*application.Service)(nil)

func NewModule(repository ports.Repository) (*Module, error) {
	service, err := application.NewService(repository)
	if err != nil {
		return nil, err
	}

	return &Module{service: service}, nil
}

func (m *Module) Service() Service {
	if m == nil {
		return nil
	}
	return m.service
}
