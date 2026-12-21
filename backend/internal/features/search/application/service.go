package application

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/search/ports"
)

const (
	defaultSearchLimit         = 50
	maximumSearchLimit         = 100
	duplicateCandidateLimit    = 100
	minimumDuplicateSimilarity = 0.20
)

var ErrEmptySearchQuery = errors.New(
	"search query must contain at least one searchable word",
)

type Service struct {
	repository ports.Repository
}

type SearchQuery struct {
	Text       string
	EntityType domain.EntityType
	Limit      int
	Offset     int
}

type DuplicateQuery struct {
	Text            string
	Limit           int
	IncludeProjects bool
}

func NewService(repository ports.Repository) (*Service, error) {
	if repository == nil {
		return nil, errors.New("search repository is required")
	}

	return &Service{repository: repository}, nil
}

func (s *Service) Search(
	ctx context.Context,
	query SearchQuery,
) ([]domain.SearchResult, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	limit, offset, err := normalizePagination(
		query.Limit,
		query.Offset,
	)
	if err != nil {
		return nil, err
	}

	if query.EntityType != "" && !validEntityType(query.EntityType) {
		return nil, fmt.Errorf(
			"unsupported search entity type %q",
			query.EntityType,
		)
	}

	match, _, err := buildMatchExpressions(query.Text)
	if err != nil {
		return nil, err
	}

	results, err := s.repository.Search(
		ctx,
		match,
		query.EntityType,
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"search canonical records: %w",
			err,
		)
	}

	return results, nil
}

func (s *Service) SuggestDuplicates(
	ctx context.Context,
	query DuplicateQuery,
) ([]domain.DuplicateSuggestion, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	limit := query.Limit
	if limit == 0 {
		limit = 10
	}

	if limit < 1 || limit > 50 {
		return nil, errors.New(
			"duplicate suggestion limit must be between 1 and 50",
		)
	}

	_, match, err := buildMatchExpressions(query.Text)
	if err != nil {
		return nil, err
	}

	candidates, err := s.repository.FindDuplicateCandidates(
		ctx,
		match,
		duplicateCandidateLimit,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"find duplicate candidates: %w",
			err,
		)
	}

	if query.IncludeProjects {
		projects, err := s.repository.Search(
			ctx,
			match,
			domain.EntityProject,
			duplicateCandidateLimit,
			0,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"find duplicate project candidates: %w",
				err,
			)
		}

		candidates = append(candidates, projects...)
	}
	suggestions := make(
		[]domain.DuplicateSuggestion,
		0,
		len(candidates),
	)

	for _, candidate := range candidates {
		similarity := trigramSimilarity(
			query.Text,
			candidate.Title,
		)

		contentSimilarity := trigramSimilarity(
			query.Text,
			candidate.Title+" "+candidate.Content,
		)

		if contentSimilarity > similarity {
			similarity = contentSimilarity
		}

		if similarity < minimumDuplicateSimilarity {
			continue
		}

		suggestions = append(
			suggestions,
			domain.DuplicateSuggestion{
				Result:     candidate,
				Similarity: similarity,
			},
		)
	}

	sort.SliceStable(suggestions, func(i, j int) bool {
		if suggestions[i].Similarity == suggestions[j].Similarity {
			return suggestions[i].Result.Rank <
				suggestions[j].Result.Rank
		}

		return suggestions[i].Similarity >
			suggestions[j].Similarity
	})

	if len(suggestions) > limit {
		suggestions = suggestions[:limit]
	}

	return suggestions, nil
}

func buildMatchExpressions(
	value string,
) (string, string, error) {
	tokens := tokenize(value)

	if len(tokens) == 0 {
		return "", "", ErrEmptySearchQuery
	}

	andTerms := make([]string, 0, len(tokens))
	orTerms := make([]string, 0, len(tokens))

	for _, token := range tokens {
		term := `"` +
			strings.ReplaceAll(token, `"`, `""`) +
			`"*`

		andTerms = append(andTerms, term)
		orTerms = append(orTerms, term)
	}

	return strings.Join(andTerms, " AND "),
		strings.Join(orTerms, " OR "),
		nil
}

func tokenize(value string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0)

	var builder strings.Builder

	flush := func() {
		if builder.Len() == 0 {
			return
		}

		token := builder.String()
		builder.Reset()

		if _, exists := seen[token]; exists {
			return
		}

		seen[token] = struct{}{}
		result = append(result, token)
	}

	for _, character := range value {
		if unicode.IsLetter(character) ||
			unicode.IsNumber(character) {
			builder.WriteRune(unicode.ToLower(character))
		} else {
			flush()
		}
	}

	flush()

	return result
}

func trigramSimilarity(left, right string) float64 {
	leftTrigrams := trigrams(normalizeForSimilarity(left))
	rightTrigrams := trigrams(normalizeForSimilarity(right))

	if len(leftTrigrams) == 0 || len(rightTrigrams) == 0 {
		return 0
	}

	intersection := 0

	for value := range leftTrigrams {
		if _, exists := rightTrigrams[value]; exists {
			intersection++
		}
	}

	return (2 * float64(intersection)) /
		float64(len(leftTrigrams)+len(rightTrigrams))
}

func normalizeForSimilarity(value string) string {
	var builder strings.Builder
	space := false

	for _, character := range strings.ToLower(value) {
		if unicode.IsLetter(character) ||
			unicode.IsNumber(character) {
			builder.WriteRune(character)
			space = false
		} else if !space && builder.Len() > 0 {
			builder.WriteByte(' ')
			space = true
		}
	}

	return strings.TrimSpace(builder.String())
}

func trigrams(value string) map[string]struct{} {
	runes := []rune("  " + value + "  ")
	result := make(map[string]struct{})

	if len(runes) < 3 {
		return result
	}

	for index := 0; index <= len(runes)-3; index++ {
		result[string(runes[index:index+3])] = struct{}{}
	}

	return result
}

func normalizePagination(
	limit, offset int,
) (int, int, error) {
	if limit == 0 {
		limit = defaultSearchLimit
	}

	if limit < 1 || limit > maximumSearchLimit {
		return 0, 0, errors.New(
			"search page size must be between 1 and 100",
		)
	}

	if offset < 0 {
		return 0, 0, errors.New(
			"search offset cannot be negative",
		)
	}

	return limit, offset, nil
}

func validEntityType(value domain.EntityType) bool {
	return value == domain.EntityProject ||
		value == domain.EntityTask ||
		value == domain.EntityNote ||
		value == domain.EntityProjectDecision
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("search context cannot be nil")
	}

	return ctx.Err()
}
