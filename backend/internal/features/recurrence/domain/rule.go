package domain

import (
	"fmt"
	"sort"
	"time"
)

type RecurrenceFrequency string

const (
	RecurrenceDaily   RecurrenceFrequency = "daily"
	RecurrenceWeekly  RecurrenceFrequency = "weekly"
	RecurrenceMonthly RecurrenceFrequency = "monthly"
)

// RecurrenceRule is a deterministic recurrence grammar.
// Weekly rules use Weekdays.
// Monthly rules use DayOfMonth.
type RecurrenceRule struct {
	Frequency  RecurrenceFrequency `json:"frequency"`
	Interval   int                 `json:"interval"`
	Weekdays   []time.Weekday      `json:"weekdays,omitempty"`
	DayOfMonth int                 `json:"day_of_month,omitempty"`
}

func (r RecurrenceRule) Clone() RecurrenceRule {
	cloned := r
	cloned.Weekdays = append([]time.Weekday(nil), r.Weekdays...)

	sort.Slice(cloned.Weekdays, func(i, j int) bool {
		return cloned.Weekdays[i] < cloned.Weekdays[j]
	})

	return cloned
}

func (r RecurrenceRule) Validate() error {
	if r.Interval < 1 || r.Interval > 366 {
		return fmt.Errorf(
			"%w: interval must be between 1 and 366",
			ErrInvalidRecurrenceRule,
		)
	}

	switch r.Frequency {
	case RecurrenceDaily:
		if len(r.Weekdays) != 0 || r.DayOfMonth != 0 {
			return fmt.Errorf(
				"%w: daily rules cannot specify weekdays or day_of_month",
				ErrInvalidRecurrenceRule,
			)
		}

	case RecurrenceWeekly:
		if len(r.Weekdays) == 0 || r.DayOfMonth != 0 {
			return fmt.Errorf(
				"%w: weekly rules require weekdays and cannot specify day_of_month",
				ErrInvalidRecurrenceRule,
			)
		}

		seen := make(map[time.Weekday]struct{}, len(r.Weekdays))

		for _, weekday := range r.Weekdays {
			if weekday < time.Sunday || weekday > time.Saturday {
				return fmt.Errorf(
					"%w: invalid weekday %d",
					ErrInvalidRecurrenceRule,
					weekday,
				)
			}

			if _, exists := seen[weekday]; exists {
				return fmt.Errorf(
					"%w: duplicate weekday %d",
					ErrInvalidRecurrenceRule,
					weekday,
				)
			}

			seen[weekday] = struct{}{}
		}

	case RecurrenceMonthly:
		if len(r.Weekdays) != 0 ||
			r.DayOfMonth < 1 ||
			r.DayOfMonth > 31 {
			return fmt.Errorf(
				"%w: monthly rules require day_of_month from 1 to 31",
				ErrInvalidRecurrenceRule,
			)
		}

	default:
		return fmt.Errorf(
			"%w: unsupported frequency %q",
			ErrInvalidRecurrenceRule,
			r.Frequency,
		)
	}

	return nil
}
