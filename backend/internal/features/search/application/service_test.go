package application

import (
	"context"
	"errors"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type searchRepositoryFake struct {
	searchResults []domain.SearchResult
	candidates    []domain.SearchResult

	searchErr    error
	duplicateErr error

	searchMatch      string
	searchEntityType domain.EntityType
	searchLimit      int
	searchOffset     int

	duplicateMatch string
	duplicateLimit int
}

func (r *searchRepositoryFake) Search(
	_ context.Context,
	match string,
	entityType domain.EntityType,
	limit int,
	offset int,
) ([]domain.SearchResult, error) {
	r.searchMatch = match
	r.searchEntityType = entityType
	r.searchLimit = limit
	r.searchOffset = offset

	return r.searchResults, r.searchErr
}

func (r *searchRepositoryFake) FindDuplicateCandidates(
	_ context.Context,
	match string,
	limit int,
) ([]domain.SearchResult, error) {
	r.duplicateMatch = match
	r.duplicateLimit = limit

	return r.candidates, r.duplicateErr
}

func newSearchServiceForTest(
	t *testing.T,
) (*Service, *searchRepositoryFake) {
	t.Helper()

	repository := &searchRepositoryFake{}

	service, err := NewService(repository)
	if err != nil {
		t.Fatalf("NewService() error: %v", err)
	}

	return service, repository
}

func newSearchTestResult(
	t *testing.T,
	title string,
	content string,
	rank float64,
) domain.SearchResult {
	t.Helper()

	entityID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatalf("generate entity ID: %v", err)
	}

	result, err := domain.NewSearchResult(
		domain.EntityTask,
		entityID,
		nil,
		title,
		title,
		content,
		rank,
	)
	if err != nil {
		t.Fatalf("NewSearchResult() error: %v", err)
	}

	return result
}

func TestNewServiceRequiresRepository(t *testing.T) {
	if _, err := NewService(nil); err == nil {
		t.Fatal("NewService() accepted a nil repository")
	}
}

func TestSearchBuildsPrefixANDExpression(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	expected := newSearchTestResult(
		t,
		"Project planning",
		"Planning work",
		-1.5,
	)

	repository.searchResults = []domain.SearchResult{expected}

	results, err := service.Search(
		context.Background(),
		SearchQuery{
			Text:       "Project project PLAN",
			EntityType: domain.EntityTask,
		},
	)
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("result count = %d, want 1", len(results))
	}

	if results[0].EntityID != expected.EntityID {
		t.Fatal("Search() returned the wrong entity")
	}

	if repository.searchMatch != `"project"* AND "plan"*` {
		t.Fatalf(
			"match expression = %q, want %q",
			repository.searchMatch,
			`"project"* AND "plan"*`,
		)
	}

	if repository.searchEntityType != domain.EntityTask {
		t.Fatalf("entity type = %q, want task", repository.searchEntityType)
	}

	if repository.searchLimit != defaultSearchLimit {
		t.Fatalf(
			"limit = %d, want %d",
			repository.searchLimit,
			defaultSearchLimit,
		)
	}

	if repository.searchOffset != 0 {
		t.Fatalf("offset = %d, want 0", repository.searchOffset)
	}
}

func TestSearchPassesRequestedPagination(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	_, err := service.Search(
		context.Background(),
		SearchQuery{
			Text:   "database encryption",
			Limit:  25,
			Offset: 50,
		},
	)
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}

	if repository.searchLimit != 25 ||
		repository.searchOffset != 50 {
		t.Fatalf(
			"pagination = %d/%d, want 25/50",
			repository.searchLimit,
			repository.searchOffset,
		)
	}
}

func TestSearchRejectsEmptyQuery(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	_, err := service.Search(
		context.Background(),
		SearchQuery{Text: "   !!!   "},
	)

	if !errors.Is(err, ErrEmptySearchQuery) {
		t.Fatalf("error = %v, want ErrEmptySearchQuery", err)
	}

	if repository.searchLimit != 0 {
		t.Fatal("repository should not be called")
	}
}

func TestSearchRejectsUnsupportedEntityType(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	_, err := service.Search(
		context.Background(),
		SearchQuery{
			Text:       "project",
			EntityType: domain.EntityType("unknown"),
		},
	)

	if err == nil {
		t.Fatal("unsupported entity type was accepted")
	}

	if repository.searchLimit != 0 {
		t.Fatal("repository should not be called")
	}
}

func TestSearchRejectsInvalidPagination(t *testing.T) {
	tests := []struct {
		name   string
		limit  int
		offset int
	}{
		{name: "negative limit", limit: -1},
		{name: "limit too large", limit: 101},
		{name: "negative offset", limit: 10, offset: -1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, repository := newSearchServiceForTest(t)

			_, err := service.Search(
				context.Background(),
				SearchQuery{
					Text:   "project",
					Limit:  test.limit,
					Offset: test.offset,
				},
			)

			if err == nil {
				t.Fatal("invalid pagination was accepted")
			}

			if repository.searchLimit != 0 {
				t.Fatal("repository should not be called")
			}
		})
	}
}

func TestSearchPropagatesRepositoryError(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	expected := errors.New("FTS5 query failed")
	repository.searchErr = expected

	_, err := service.Search(
		context.Background(),
		SearchQuery{Text: "project"},
	)

	if !errors.Is(err, expected) {
		t.Fatalf("error = %v, want repository error", err)
	}
}

func TestSuggestDuplicatesUsesORCandidatesAndRanksResults(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	exact := newSearchTestResult(
		t,
		"Project roadmap planning",
		"Prepare the project roadmap and planning document.",
		-2.0,
	)

	partial := newSearchTestResult(
		t,
		"Project roadmap",
		"Planning activities and milestones.",
		-1.0,
	)

	unrelated := newSearchTestResult(
		t,
		"Dentist appointment",
		"Routine dental examination.",
		-0.5,
	)

	repository.candidates = []domain.SearchResult{
		partial,
		unrelated,
		exact,
	}

	suggestions, err := service.SuggestDuplicates(
		context.Background(),
		DuplicateQuery{
			Text:  "Project roadmap planning",
			Limit: 10,
		},
	)
	if err != nil {
		t.Fatalf("SuggestDuplicates() error: %v", err)
	}

	if repository.duplicateMatch !=
		`"project"* OR "roadmap"* OR "planning"*` {
		t.Fatalf(
			"duplicate expression = %q",
			repository.duplicateMatch,
		)
	}

	if repository.duplicateLimit != duplicateCandidateLimit {
		t.Fatalf(
			"candidate limit = %d, want %d",
			repository.duplicateLimit,
			duplicateCandidateLimit,
		)
	}

	if len(suggestions) < 2 {
		t.Fatalf(
			"suggestions = %d, want at least 2 relevant candidates",
			len(suggestions),
		)
	}

	if suggestions[0].Result.EntityID != exact.EntityID {
		t.Fatal("exact duplicate should rank first")
	}

	if suggestions[0].Similarity <= suggestions[1].Similarity {
		t.Fatal("suggestions are not ordered by similarity")
	}

	if suggestions[0].Similarity > 1 ||
		suggestions[0].Similarity < minimumDuplicateSimilarity {
		t.Fatalf(
			"invalid similarity score: %f",
			suggestions[0].Similarity,
		)
	}
}

func TestSuggestDuplicatesAppliesRequestedLimit(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	repository.candidates = []domain.SearchResult{
		newSearchTestResult(
			t,
			"Project roadmap planning",
			"Project roadmap and planning",
			-2,
		),
		newSearchTestResult(
			t,
			"Project roadmap",
			"Planning project work",
			-1,
		),
	}

	suggestions, err := service.SuggestDuplicates(
		context.Background(),
		DuplicateQuery{
			Text:  "Project roadmap planning",
			Limit: 1,
		},
	)
	if err != nil {
		t.Fatalf("SuggestDuplicates() error: %v", err)
	}

	if len(suggestions) != 1 {
		t.Fatalf(
			"suggestion count = %d, want 1",
			len(suggestions),
		)
	}
}

func TestSuggestDuplicatesUsesDefaultLimit(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	_, err := service.SuggestDuplicates(
		context.Background(),
		DuplicateQuery{
			Text: "Project roadmap",
		},
	)
	if err != nil {
		t.Fatalf("SuggestDuplicates() error: %v", err)
	}

	if repository.duplicateLimit != duplicateCandidateLimit {
		t.Fatalf(
			"candidate limit = %d, want %d",
			repository.duplicateLimit,
			duplicateCandidateLimit,
		)
	}
}

func TestSuggestDuplicatesRejectsInvalidLimit(t *testing.T) {
	tests := []struct {
		name  string
		limit int
	}{
		{name: "negative", limit: -1},
		{name: "too large", limit: 51},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, repository := newSearchServiceForTest(t)

			_, err := service.SuggestDuplicates(
				context.Background(),
				DuplicateQuery{
					Text:  "Project roadmap",
					Limit: test.limit,
				},
			)

			if err == nil {
				t.Fatal("invalid duplicate limit was accepted")
			}

			if repository.duplicateLimit != 0 {
				t.Fatal("repository should not be called")
			}
		})
	}
}

func TestSuggestDuplicatesRejectsEmptyQuery(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	_, err := service.SuggestDuplicates(
		context.Background(),
		DuplicateQuery{Text: "   !!! "},
	)

	if !errors.Is(err, ErrEmptySearchQuery) {
		t.Fatalf("error = %v, want ErrEmptySearchQuery", err)
	}

	if repository.duplicateLimit != 0 {
		t.Fatal("repository should not be called")
	}
}

func TestSuggestDuplicatesPropagatesRepositoryError(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	expected := errors.New("duplicate candidate query failed")
	repository.duplicateErr = expected

	_, err := service.SuggestDuplicates(
		context.Background(),
		DuplicateQuery{Text: "Project roadmap"},
	)

	if !errors.Is(err, expected) {
		t.Fatalf("error = %v, want repository error", err)
	}
}

func TestSearchServicesRespectCancelledContext(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := service.Search(
		ctx,
		SearchQuery{Text: "project"},
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("Search() error = %v, want context.Canceled", err)
	}

	if _, err := service.SuggestDuplicates(
		ctx,
		DuplicateQuery{Text: "project"},
	); !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"SuggestDuplicates() error = %v, want context.Canceled",
			err,
		)
	}

	if repository.searchLimit != 0 ||
		repository.duplicateLimit != 0 {
		t.Fatal("repository should not be called with cancelled context")
	}
}
func TestSuggestDuplicatesIncludesProjectsWhenRequested(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	task := newSearchTestResult(
		t,
		"Research Paper Outline",
		"",
		-2.0,
	)

	project := newSearchTestResult(
		t,
		"Research Paper",
		"",
		-1.0,
	)
	project.EntityType = domain.EntityProject

	repository.candidates = []domain.SearchResult{
		task,
	}

	repository.searchResults = []domain.SearchResult{
		project,
	}

	ctx := context.Background()

	defaultResults, err := service.SuggestDuplicates(
		ctx,
		DuplicateQuery{
			Text:  "Research Paper",
			Limit: 5,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(defaultResults) != 1 {
		t.Fatalf(
			"default duplicate count = %d, want 1",
			len(defaultResults),
		)
	}

	if defaultResults[0].Result.EntityID != task.EntityID {
		t.Fatal("default duplicate search returned the wrong entity")
	}

	if repository.searchLimit != 0 {
		t.Fatal("default duplicate search unexpectedly searched projects")
	}

	results, err := service.SuggestDuplicates(
		ctx,
		DuplicateQuery{
			Text:            "Research Paper",
			Limit:           5,
			IncludeProjects: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(results) != 2 {
		t.Fatalf(
			"expanded duplicate count = %d, want 2",
			len(results),
		)
	}

	if results[0].Result.EntityID != project.EntityID {
		t.Fatal("exact project match should rank first")
	}

	if results[0].Similarity != 1 {
		t.Fatalf(
			"exact project similarity = %f, want 1",
			results[0].Similarity,
		)
	}

	if repository.searchEntityType != domain.EntityProject {
		t.Fatal("project lookup used an incorrect entity filter")
	}

	if repository.searchMatch != `"research"* OR "paper"*` {
		t.Fatalf(
			"project match expression = %q",
			repository.searchMatch,
		)
	}

	if repository.searchLimit != duplicateCandidateLimit {
		t.Fatalf(
			"project candidate limit = %d, want %d",
			repository.searchLimit,
			duplicateCandidateLimit,
		)
	}

	if repository.searchOffset != 0 {
		t.Fatal("project candidate lookup used an unexpected offset")
	}
}

func TestSuggestDuplicatesPropagatesProjectSearchError(t *testing.T) {
	service, repository := newSearchServiceForTest(t)

	expectedErr := errors.New("project candidate lookup failed")
	repository.searchErr = expectedErr

	ctx := context.Background()

	_, err := service.SuggestDuplicates(
		ctx,
		DuplicateQuery{
			Text:  "Research Paper",
			Limit: 5,
		},
	)
	if err != nil {
		t.Fatalf(
			"default duplicate search should remain available: %v",
			err,
		)
	}

	_, err = service.SuggestDuplicates(
		ctx,
		DuplicateQuery{
			Text:            "Research Paper",
			Limit:           5,
			IncludeProjects: true,
		},
	)
	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected project lookup error, got %v",
			err,
		)
	}
}
