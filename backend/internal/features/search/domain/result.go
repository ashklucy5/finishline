package domain

import (
	"errors"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type EntityType string

const (
	EntityProject         EntityType = "project"
	EntityTask            EntityType = "task"
	EntityNote            EntityType = "note"
	EntityProjectDecision EntityType = "project_decision"
)

var ErrInvalidSearchResult = errors.New("invalid search result")

type SearchResult struct {
	EntityType EntityType
	EntityID   id.UUID
	OwnerID    *id.UUID
	Title      string
	Preview    string
	Content    string
	Rank       float64
}

func NewSearchResult(
	entityType EntityType,
	entityID id.UUID,
	ownerID *id.UUID,
	title string,
	preview string,
	content string,
	rank float64,
) (SearchResult, error) {
	if entityType != EntityProject &&
		entityType != EntityTask &&
		entityType != EntityNote &&
		entityType != EntityProjectDecision {
		return SearchResult{}, ErrInvalidSearchResult
	}

	if entityID.IsZero() || strings.TrimSpace(title) == "" {
		return SearchResult{}, ErrInvalidSearchResult
	}

	if ownerID != nil && ownerID.IsZero() {
		return SearchResult{}, ErrInvalidSearchResult
	}

	var ownerCopy *id.UUID

	if ownerID != nil {
		value := *ownerID
		ownerCopy = &value
	}

	return SearchResult{
		EntityType: entityType,
		EntityID:   entityID,
		OwnerID:    ownerCopy,
		Title:      title,
		Preview:    preview,
		Content:    content,
		Rank:       rank,
	}, nil
}

type DuplicateSuggestion struct {
	Result     SearchResult
	Similarity float64
}
