package dispatcher

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	DefaultPageSize = 50
	MaxPageSize     = 200
	MaxPageOffset   = 1000000
)

var errInvalidArgument = errors.New("invalid bridge argument")

type identityInput struct {
	ID string `json:"id"`
}

type revisionInput struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
}

type pageInput struct {
	Limit           int  `json:"limit"`
	Offset          int  `json:"offset"`
	IncludeArchived bool `json:"include_archived"`
}

func NewApplication(
	application *app.Application,
) (*Dispatcher, error) {
	if application == nil {
		return nil, errors.New("application is required")
	}

	projectService := application.Projects()
	captureService := application.Capture()
	taskService := application.Tasks()

	if projectService == nil ||
		captureService == nil ||
		taskService == nil {
		return nil, errors.New(
			"required application services are unavailable",
		)
	}

	handlers := make(map[string]Handler)

	registerProjects(handlers, projectService)
	registerCapture(handlers, captureService)
	registerTasks(handlers, taskService)

	registerIntelligence(handlers, application)
	registerProjectMap(handlers, application)
	registerCompletion(handlers, application)
	registerExecution(handlers, application)
	registerWorkspace(handlers, application)
	registerPlanningWorkspace(handlers, application)
	registerExecutionWorkspace(handlers, application)
	registerManagement(handlers, application)
	registerPortableBackup(handlers, application)
	registerObjectiveFollowup(handlers, application)

	// Install manual calendar scheduling after the standard
	// execution handlers have been registered.
	registerManualCalendar(handlers, application)

	return newWithComputations(
		handlers,
		[]string{
			"capture.analyze",
			"capture.review",
			"dashboard.get",
			"graph.get",
			"graph.map",
			"project.next_action",
			"schedule.preview",
			"search.query",
			"search.duplicates",
			"planning.calendar",
			"planning.history",
			"planning.version.get",
			"planning.compare",
			"planning.proposal.get",
			"execution.insights",
			"execution.estimate",
			"execution.accountability",
		},
	)
}

func parseID(value string) (id.UUID, error) {
	key, err := id.Parse(value)

	if err != nil || key.IsZero() {
		return id.UUID{}, errInvalidArgument
	}

	return key, nil
}

func optionalID(value *string) (*id.UUID, error) {
	if value == nil {
		return nil, nil
	}

	key, err := parseID(*value)
	if err != nil {
		return nil, err
	}

	return &key, nil
}

func stringID(value *id.UUID) *string {
	if value == nil {
		return nil
	}

	result := value.String()
	return &result
}

func validateRevision(
	input revisionInput,
) (id.UUID, error) {
	if input.Revision < 1 {
		return id.UUID{}, errInvalidArgument
	}

	return parseID(input.ID)
}

func (p pageInput) bounds() (int, int, error) {
	limit := p.Limit

	if limit == 0 {
		limit = DefaultPageSize
	}

	if limit < 1 ||
		limit > MaxPageSize ||
		p.Offset < 0 ||
		p.Offset > MaxPageOffset {
		return 0, 0, errInvalidArgument
	}

	return limit, p.Offset, nil
}

func entityHandler[Entity any, Output any](
	load func(context.Context, id.UUID) (*Entity, error),
	convert func(*Entity) Output,
) Handler {
	return typed(
		func(
			ctx context.Context,
			input identityInput,
		) (Output, error) {
			var zero Output

			key, err := parseID(input.ID)
			if err != nil {
				return zero, err
			}

			entity, err := load(ctx, key)
			if err != nil {
				return zero, err
			}

			if entity == nil {
				return zero, errors.New(
					"missing application result",
				)
			}

			return convert(entity), nil
		},
	)
}

func revisionHandler[Entity any, Output any](
	execute func(
		context.Context,
		id.UUID,
		int64,
	) (*Entity, error),
	convert func(*Entity) Output,
) Handler {
	return typed(
		func(
			ctx context.Context,
			input revisionInput,
		) (Output, error) {
			var zero Output

			key, err := validateRevision(input)
			if err != nil {
				return zero, err
			}

			entity, err := execute(
				ctx,
				key,
				input.Revision,
			)
			if err != nil {
				return zero, err
			}

			if entity == nil {
				return zero, errors.New(
					"missing application result",
				)
			}

			return convert(entity), nil
		},
	)
}

func convertList[Entity any, Output any](
	entities []*Entity,
	convert func(*Entity) Output,
) []Output {
	result := make([]Output, 0, len(entities))

	for _, entity := range entities {
		result = append(result, convert(entity))
	}

	return result
}
