package scheduler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/application"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultPollInterval                 = 30 * time.Second
	defaultMaxOccurrencesPerSeriesCycle = 10
	maxRevisionConflictRetries          = 5
)

type Service interface {
	ListSeries(context.Context) ([]*domain.RecurrenceSeries, error)

	GetSeries(
		context.Context,
		id.UUID,
	) (*domain.RecurrenceSeries, error)

	GenerateOccurrence(
		context.Context,
		application.GenerateOccurrenceCommand,
	) (*domain.Occurrence, bool, error)
}

type Config struct {
	PollInterval                  time.Duration
	MaxOccurrencesPerSeriesPerRun int
}

type SeriesFailure struct {
	SeriesID id.UUID
	Err      error
}

type RunReport struct {
	SeriesExamined            int
	OccurrencesGenerated      int
	OccurrencesAlreadyPresent int
	DeferredSeries            int
	Failures                  []SeriesFailure
}

type Scheduler struct {
	service Service
	clock   sharedclock.Clock
	logger  *slog.Logger
	config  Config
}

func New(
	service Service,
	clock sharedclock.Clock,
	logger *slog.Logger,
	config Config,
) (*Scheduler, error) {
	if service == nil {
		return nil, errors.New("recurrence scheduler service is required")
	}

	if clock == nil {
		return nil, errors.New("recurrence scheduler clock is required")
	}

	if logger == nil {
		logger = slog.Default()
	}

	if config.PollInterval <= 0 {
		config.PollInterval = defaultPollInterval
	}

	if config.MaxOccurrencesPerSeriesPerRun <= 0 {
		config.MaxOccurrencesPerSeriesPerRun =
			defaultMaxOccurrencesPerSeriesCycle
	}

	return &Scheduler{
		service: service,
		clock:   clock,
		logger:  logger,
		config:  config,
	}, nil
}

// Run performs an immediate startup recovery pass and then
// periodically checks for due recurrence occurrences.
func (s *Scheduler) Run(ctx context.Context) error {
	if ctx == nil {
		return errors.New("recurrence scheduler context cannot be nil")
	}

	if ctx.Err() != nil {
		return nil
	}

	s.logger.InfoContext(
		ctx,
		"FINISHLINE recurrence scheduler started",
		"poll_interval", s.config.PollInterval.String(),
		"max_occurrences_per_series_per_cycle",
		s.config.MaxOccurrencesPerSeriesPerRun,
		"catch_up_policy", "generate_all_due_in_order",
	)

	// Recover overdue occurrences immediately after startup.
	s.runAndLog(ctx)

	ticker := time.NewTicker(s.config.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info(
				"FINISHLINE recurrence scheduler stopped",
			)
			return nil

		case <-ticker.C:
			if ctx.Err() != nil {
				return nil
			}

			s.runAndLog(ctx)
		}
	}
}

// RunOnce performs one bounded scheduling cycle.
//
// All occurrences due at the captured current time are considered
// in chronological order. No overdue occurrence is silently skipped.
func (s *Scheduler) RunOnce(
	ctx context.Context,
) (RunReport, error) {
	var report RunReport

	if ctx == nil {
		return report, errors.New(
			"recurrence scheduler context cannot be nil",
		)
	}

	if err := ctx.Err(); err != nil {
		return report, err
	}

	now := s.clock.Now().UTC()
	if now.IsZero() {
		return report, errors.New(
			"recurrence scheduler clock returned zero time",
		)
	}

	seriesList, err := s.service.ListSeries(ctx)
	if err != nil {
		return report, fmt.Errorf(
			"list recurrence series for scheduling: %w",
			err,
		)
	}

	for _, series := range seriesList {
		if err := ctx.Err(); err != nil {
			return report, err
		}

		report.SeriesExamined++

		if series == nil {
			report.Failures = append(
				report.Failures,
				SeriesFailure{
					Err: errors.New(
						"recurrence service returned a nil series",
					),
				},
			)
			continue
		}

		s.processSeries(
			ctx,
			series,
			now,
			&report,
		)
	}

	return report, nil
}

func (s *Scheduler) processSeries(
	ctx context.Context,
	series *domain.RecurrenceSeries,
	now time.Time,
	report *RunReport,
) {
	if series.Status() != domain.SeriesActive {
		return
	}

	processed := 0
	conflictRetries := 0

	for processed < s.config.MaxOccurrencesPerSeriesPerRun {
		if ctx.Err() != nil {
			return
		}

		if series.Status() != domain.SeriesActive {
			return
		}

		nextAt := series.NextGenerationAt()

		if nextAt == nil || nextAt.After(now) {
			return
		}

		key := series.NextOccurrenceKey()
		if key == "" {
			report.Failures = append(
				report.Failures,
				SeriesFailure{
					SeriesID: series.ID(),
					Err:      domain.ErrInvalidOccurrenceKey,
				},
			)
			return
		}

		expectedRevision := series.Revision()

		occurrence, created, err := s.service.GenerateOccurrence(
			ctx,
			application.GenerateOccurrenceCommand{
				SeriesID:         series.ID(),
				OccurrenceKey:    key,
				ExpectedRevision: expectedRevision,
			},
		)

		if err != nil {
			if ctx.Err() != nil {
				return
			}

			// Another scheduler or user may have changed the
			// series while this worker was processing it.
			if errors.Is(err, ports.ErrSeriesRevisionConflict) &&
				conflictRetries < maxRevisionConflictRetries {

				fresh, reloadErr := s.service.GetSeries(
					ctx,
					series.ID(),
				)
				if reloadErr != nil {
					report.Failures = append(
						report.Failures,
						SeriesFailure{
							SeriesID: series.ID(),
							Err: fmt.Errorf(
								"reload series after revision conflict: %w",
								reloadErr,
							),
						},
					)
					return
				}

				if fresh == nil ||
					fresh.Revision() <= expectedRevision {
					report.Failures = append(
						report.Failures,
						SeriesFailure{
							SeriesID: series.ID(),
							Err:      err,
						},
					)
					return
				}

				series = fresh
				conflictRetries++
				continue
			}

			report.Failures = append(
				report.Failures,
				SeriesFailure{
					SeriesID: series.ID(),
					Err:      err,
				},
			)

			return
		}

		if occurrence == nil {
			report.Failures = append(
				report.Failures,
				SeriesFailure{
					SeriesID: series.ID(),
					Err: errors.New(
						"recurrence service returned a nil occurrence",
					),
				},
			)
			return
		}

		if occurrence.Key != key ||
			occurrence.SeriesID != series.ID() {
			report.Failures = append(
				report.Failures,
				SeriesFailure{
					SeriesID: series.ID(),
					Err: errors.New(
						"generated occurrence does not match requested series and key",
					),
				},
			)
			return
		}

		conflictRetries = 0
		processed++

		if created {
			report.OccurrencesGenerated++
		} else {
			report.OccurrencesAlreadyPresent++
		}

		// Always reload the durable aggregate before processing
		// another occurrence. The database is the source of truth.
		fresh, err := s.service.GetSeries(
			ctx,
			series.ID(),
		)
		if err != nil {
			report.Failures = append(
				report.Failures,
				SeriesFailure{
					SeriesID: series.ID(),
					Err: fmt.Errorf(
						"reload series after generation: %w",
						err,
					),
				},
			)
			return
		}

		if fresh == nil {
			report.Failures = append(
				report.Failures,
				SeriesFailure{
					SeriesID: series.ID(),
					Err: errors.New(
						"recurrence series disappeared after generation",
					),
				},
			)
			return
		}

		// A successful or idempotent generation must have
		// advanced the durable series revision.
		if fresh.Revision() <= expectedRevision {
			report.Failures = append(
				report.Failures,
				SeriesFailure{
					SeriesID: series.ID(),
					Err: errors.New(
						"occurrence generation made no durable cursor progress",
					),
				},
			)
			return
		}

		series = fresh
	}

	// The cycle limit prevents an old series with a large backlog
	// from monopolizing the scheduler. Remaining due occurrences
	// are preserved for the next cycle.
	if series.Status() == domain.SeriesActive {
		nextAt := series.NextGenerationAt()

		if nextAt != nil && !nextAt.After(now) {
			report.DeferredSeries++
		}
	}
}

func (s *Scheduler) runAndLog(ctx context.Context) {
	report, err := s.RunOnce(ctx)
	if err != nil {
		if ctx.Err() == nil {
			s.logger.ErrorContext(
				ctx,
				"FINISHLINE recurrence scheduling cycle failed",
				"error", err,
			)
		}
		return
	}

	for _, failure := range report.Failures {
		s.logger.WarnContext(
			ctx,
			"Recurrence series needs attention",
			"series_id", failure.SeriesID.String(),
			"error", failure.Err,
		)
	}

	if report.OccurrencesGenerated > 0 ||
		report.OccurrencesAlreadyPresent > 0 ||
		report.DeferredSeries > 0 ||
		len(report.Failures) > 0 {

		s.logger.InfoContext(
			ctx,
			"FINISHLINE recurrence scheduling cycle completed",
			"series_examined", report.SeriesExamined,
			"occurrences_generated", report.OccurrencesGenerated,
			"occurrences_already_present",
			report.OccurrencesAlreadyPresent,
			"deferred_series", report.DeferredSeries,
			"series_failures", len(report.Failures),
		)
	}
}
