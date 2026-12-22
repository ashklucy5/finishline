package scheduling

import (
	"fmt"

	availability "github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	calendar "github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/workingtime"
)

// FreeIntervals projects recurring working hours into absolute time,
// then subtracts active calendar blocks.
func FreeIntervals(
	horizon Interval,
	rules []*availability.AvailabilityRule,
	blocks []*calendar.CalendarBlock,
) ([]Interval, error) {
	if horizon.Start.IsZero() ||
		horizon.End.IsZero() ||
		!horizon.Start.Before(horizon.End) {
		return nil, fmt.Errorf(
			"planning horizon must have a start before its end",
		)
	}

	workingRules := make([]workingtime.Rule, 0, len(rules))

	for _, rule := range rules {
		if err := rule.Validate(); err != nil {
			return nil, err
		}

		if rule.IsArchived() {
			continue
		}

		workingRules = append(workingRules, workingtime.Rule{
			Weekday:        rule.Weekday(),
			StartTime:      rule.StartTime(),
			EndTime:        rule.EndTime(),
			TimeZone:       rule.TimeZone(),
			EffectiveFrom:  rule.EffectiveFrom(),
			EffectiveUntil: rule.EffectiveUntil(),
		})
	}

	busy := make([]workingtime.Interval, 0, len(blocks))

	for _, block := range blocks {
		if err := block.Validate(); err != nil {
			return nil, err
		}

		if block.IsArchived() {
			continue
		}

		busy = append(busy, workingtime.Interval{
			Start: block.StartAt(),
			End:   block.EndAt(),
		})
	}

	windows, err := workingtime.FreeIntervals(
		workingtime.Interval{
			Start: horizon.Start,
			End:   horizon.End,
		},
		workingRules,
		busy,
	)
	if err != nil {
		return nil, err
	}

	var result []Interval

	for _, window := range windows {
		result = append(result, Interval{
			Start: window.Start,
			End:   window.End,
		})
	}

	return result, nil
}
