package scheduler

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// RunDueOnce performs one bounded scheduling cycle and returns the number
// of newly generated Tasks. It returns an error when any series could not
// be processed, allowing an operating-system worker to request a retry.
func (s *Scheduler) RunDueOnce(ctx context.Context) (int, error) {
	report, err := s.RunOnce(ctx)
	if err != nil {
		s.logger.Error(
			"FINISHLINE recurrence worker cycle failed",
			"error", err,
			"series_examined", report.SeriesExamined,
			"occurrences_generated", report.OccurrencesGenerated,
			"occurrences_already_present", report.OccurrencesAlreadyPresent,
		)

		return report.OccurrencesGenerated, err
	}

	failures := make([]error, 0, len(report.Failures))

	for _, failure := range report.Failures {
		if failure.Err == nil {
			continue
		}

		s.logger.Warn(
			"Recurrence series needs attention",
			"series_id", failure.SeriesID.String(),
			"error", failure.Err,
		)

		failures = append(
			failures,
			fmt.Errorf(
				"recurrence series %s: %w",
				failure.SeriesID.String(),
				failure.Err,
			),
		)
	}

	s.logger.Info(
		"FINISHLINE recurrence worker cycle completed",
		"series_examined", report.SeriesExamined,
		"occurrences_generated", report.OccurrencesGenerated,
		"occurrences_already_present", report.OccurrencesAlreadyPresent,
		"deferred_series", report.DeferredSeries,
		"series_failures", len(report.Failures),
	)

	// When no new or existing occurrence was processed, inspect the
	// persisted series state to explain why the scheduler did no work.
	if report.OccurrencesGenerated == 0 &&
		report.OccurrencesAlreadyPresent == 0 {
		s.logRunDueOnceDiagnostics(ctx)
	}

	return report.OccurrencesGenerated, errors.Join(failures...)
}

// logRunDueOnceDiagnostics reports the actual recurrence series state.
// It does not modify the database or generate any occurrences.
func (s *Scheduler) logRunDueOnceDiagnostics(ctx context.Context) {
	if ctx == nil || ctx.Err() != nil {
		return
	}

	seriesList, err := s.service.ListSeries(ctx)
	if err != nil {
		s.logger.Error(
			"FINISHLINE recurrence diagnostic series query failed",
			"error", err,
		)
		return
	}

	now := s.clock.Now().UTC()

	s.logger.Info(
		"FINISHLINE recurrence diagnostic snapshot",
		"series_count", len(seriesList),
		"now_utc", now.Format(time.RFC3339Nano),
	)

	for _, series := range seriesList {
		if series == nil {
			s.logger.Error(
				"FINISHLINE recurrence diagnostic found nil series",
			)
			continue
		}

		nextAt := series.NextGenerationAt()

		nextAtValue := "<none>"
		due := false

		if nextAt != nil {
			nextAtValue = nextAt.UTC().Format(time.RFC3339Nano)
			due = !nextAt.After(now)
		}

		s.logger.Info(
			"FINISHLINE recurrence diagnostic series",
			"series_id", series.ID().String(),
			"status", series.Status(),
			"generated_count", series.GeneratedCount(),
			"revision", series.Revision(),
			"next_occurrence_key", series.NextOccurrenceKey(),
			"next_generation_at", nextAtValue,
			"due", due,
		)
	}
}
