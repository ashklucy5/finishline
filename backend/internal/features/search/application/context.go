package application

import (
	"context"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
)

type contextRepository interface {
	ReadContext(
		context.Context,
		domain.ContextSearch,
	) (domain.ContextSnapshot, error)
}

func (s *Service) ReadContext(
	ctx context.Context,
	query domain.ContextQuery,
) (domain.ContextSnapshot, error) {
	if err := validateContext(ctx); err != nil {
		return domain.ContextSnapshot{}, err
	}

	q, err := query.Normalize()
	if err != nil {
		return domain.ContextSnapshot{}, err
	}

	repo, ok := s.repository.(contextRepository)
	if !ok {
		return domain.ContextSnapshot{}, domain.ErrContextUnavailable
	}

	search := domain.ContextSearch{
		Query: q,
		Terms: []string{},
	}

	if q.Text != "" {
		tokens := tokenize(q.Text)

		stop := map[string]bool{
			"a": true, "an": true, "the": true,
			"and": true, "or": true, "of": true,
			"to": true, "for": true, "in": true,
			"on": true, "is": true, "are": true,
			"what": true, "why": true, "how": true,
			"when": true, "where": true, "did": true,
			"do": true, "does": true, "we": true,
			"i": true, "my": true, "our": true,
			"about": true, "was": true, "were": true,
			"that": true, "this": true,
		}

		for _, token := range tokens {
			if !stop[token] {
				search.Terms = append(search.Terms, token)
			}
		}

		if len(search.Terms) == 0 {
			search.Terms = tokens
		}

		if len(search.Terms) == 0 {
			return domain.ContextSnapshot{}, ErrEmptySearchQuery
		}

		if len(search.Terms) > 12 {
			search.TermsTruncated = true
			search.Terms = search.Terms[:12]
		}

		parts := make([]string, 0, len(search.Terms))

		for _, term := range search.Terms {
			parts = append(
				parts,
				`"`+strings.ReplaceAll(term, `"`, `""`)+`"*`,
			)
		}

		search.MatchExpression = strings.Join(parts, " OR ")
	}

	return repo.ReadContext(ctx, search)
}
