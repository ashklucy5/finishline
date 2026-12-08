package domain

import (
	"fmt"
	"sort"
	"time"
)

const (
	localDateLayout     = "2006-01-02"
	localTimeLayout     = "15:04"
	occurrenceKeyLayout = "2006-01-02T15:04"
)

// RecurrenceSchedule defines the local wall-clock schedule independently
// from UTC instants. TimeZone must be an explicit IANA location.
type RecurrenceSchedule struct {
	StartDate      string  `json:"start_date"`
	LocalTime      string  `json:"local_time"`
	TimeZone       string  `json:"time_zone"`
	EndDate        *string `json:"end_date,omitempty"`
	MaxOccurrences *int    `json:"max_occurrences,omitempty"`
}

func (s RecurrenceSchedule) Clone() RecurrenceSchedule {
	cloned := s

	if s.EndDate != nil {
		value := *s.EndDate
		cloned.EndDate = &value
	}

	if s.MaxOccurrences != nil {
		value := *s.MaxOccurrences
		cloned.MaxOccurrences = &value
	}

	return cloned
}

func (s RecurrenceSchedule) Validate(rule RecurrenceRule) error {
	if err := rule.Validate(); err != nil {
		return err
	}

	if _, err := parseLocalDate(s.StartDate); err != nil {
		return err
	}

	parsedTime, err := time.Parse(localTimeLayout, s.LocalTime)
	if err != nil || parsedTime.Format(localTimeLayout) != s.LocalTime {
		return ErrInvalidRecurrenceTime
	}

	if s.TimeZone == "" || s.TimeZone == "Local" {
		return fmt.Errorf(
			"%w: an explicit IANA time zone is required",
			ErrInvalidRecurrenceTimeZone,
		)
	}

	if _, err := time.LoadLocation(s.TimeZone); err != nil {
		return fmt.Errorf(
			"%w: %s",
			ErrInvalidRecurrenceTimeZone,
			s.TimeZone,
		)
	}

	if s.EndDate != nil {
		end, err := parseLocalDate(*s.EndDate)
		if err != nil {
			return err
		}

		start, _ := parseLocalDate(s.StartDate)

		if end.Before(start) {
			return ErrInvalidRecurrenceEndDate
		}
	}

	if s.MaxOccurrences != nil && *s.MaxOccurrences < 1 {
		return ErrInvalidOccurrenceLimit
	}

	return nil
}

type OccurrenceSlot struct {
	Key         string
	ScheduledAt time.Time
	Sequence    int
}

func (s RecurrenceSchedule) FirstOccurrence(
	rule RecurrenceRule,
) (*OccurrenceSlot, error) {
	if err := s.Validate(rule); err != nil {
		return nil, err
	}

	start, _ := parseLocalDate(s.StartDate)

	if rule.Frequency == RecurrenceDaily {
		return s.slotForDate(start, 1)
	}

	beforeStart := start.AddDate(0, 0, -1)

	return s.nextOccurrence(rule, beforeStart, 1)
}

func (s RecurrenceSchedule) NextOccurrence(
	rule RecurrenceRule,
	afterKey string,
	sequence int,
) (*OccurrenceSlot, error) {
	if err := s.Validate(rule); err != nil {
		return nil, err
	}

	if sequence < 2 {
		return nil, ErrInvalidOccurrenceKey
	}

	afterDate, err := parseOccurrenceKeyDate(afterKey)
	if err != nil {
		return nil, err
	}

	if _, err := s.ValidateOccurrenceKey(rule, afterKey); err != nil {
		return nil, err
	}

	return s.nextOccurrence(rule, afterDate, sequence)
}

func (s RecurrenceSchedule) nextOccurrence(
	rule RecurrenceRule,
	afterDate time.Time,
	sequence int,
) (*OccurrenceSlot, error) {
	start, _ := parseLocalDate(s.StartDate)

	var end *time.Time

	if s.EndDate != nil {
		parsed, _ := parseLocalDate(*s.EndDate)
		end = &parsed
	}

	date, found := findNextDate(
		rule,
		start,
		afterDate,
		end,
	)
	if !found {
		return nil, nil
	}

	return s.slotForDate(date, sequence)
}

func (s RecurrenceSchedule) slotForDate(
	date time.Time,
	sequence int,
) (*OccurrenceSlot, error) {
	location, err := time.LoadLocation(s.TimeZone)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: %s",
			ErrInvalidRecurrenceTimeZone,
			s.TimeZone,
		)
	}

	scheduledAt, err := resolveLocalWallTime(
		date,
		s.LocalTime,
		location,
	)
	if err != nil {
		return nil, err
	}

	return &OccurrenceSlot{
		Key:         date.Format(localDateLayout) + "T" + s.LocalTime,
		ScheduledAt: scheduledAt.UTC(),
		Sequence:    sequence,
	}, nil
}

// ValidateOccurrenceKey verifies that a persisted occurrence key
// belongs to this schedule and resolves to its expected UTC instant.
func (s RecurrenceSchedule) ValidateOccurrenceKey(
	rule RecurrenceRule,
	key string,
) (time.Time, error) {
	if err := s.Validate(rule); err != nil {
		return time.Time{}, err
	}

	date, err := parseOccurrenceKeyDate(key)
	if err != nil {
		return time.Time{}, err
	}

	if key != date.Format(localDateLayout)+"T"+s.LocalTime {
		return time.Time{}, ErrInvalidOccurrenceKey
	}

	start, _ := parseLocalDate(s.StartDate)

	if date.Before(start) {
		return time.Time{}, ErrInvalidOccurrenceKey
	}

	if s.EndDate != nil {
		end, _ := parseLocalDate(*s.EndDate)
		if date.After(end) {
			return time.Time{}, ErrInvalidOccurrenceKey
		}
	}

	if !matchesRuleDate(rule, start, date) {
		return time.Time{}, ErrInvalidOccurrenceKey
	}

	location, err := time.LoadLocation(s.TimeZone)
	if err != nil {
		return time.Time{}, ErrInvalidRecurrenceTimeZone
	}

	scheduledAt, err := resolveLocalWallTime(
		date,
		s.LocalTime,
		location,
	)
	if err != nil {
		return time.Time{}, err
	}

	return scheduledAt.UTC(), nil
}

func matchesRuleDate(
	rule RecurrenceRule,
	start time.Time,
	candidate time.Time,
) bool {
	start = dateOnly(start)
	candidate = dateOnly(candidate)

	if candidate.Before(start) {
		return false
	}

	switch rule.Frequency {
	case RecurrenceDaily:
		days := int(candidate.Sub(start).Hours() / 24)
		return days%rule.Interval == 0

	case RecurrenceWeekly:
		mondayOffset := (int(start.Weekday()) + 6) % 7
		anchorMonday := start.AddDate(0, 0, -mondayOffset)

		days := int(candidate.Sub(anchorMonday).Hours() / 24)
		week := days / 7

		if week < 0 || week%rule.Interval != 0 {
			return false
		}

		for _, weekday := range rule.Weekdays {
			if candidate.Weekday() == weekday {
				return true
			}
		}

		return false

	case RecurrenceMonthly:
		months := monthIndex(candidate) - monthIndex(start)

		return months >= 0 &&
			months%rule.Interval == 0 &&
			candidate.Day() == rule.DayOfMonth

	default:
		return false
	}
}

func findNextDate(
	rule RecurrenceRule,
	start time.Time,
	after time.Time,
	end *time.Time,
) (time.Time, bool) {
	start = dateOnly(start)
	after = dateOnly(after)

	switch rule.Frequency {
	case RecurrenceDaily:
		candidate := after.AddDate(0, 0, rule.Interval)

		if candidate.Before(start) {
			candidate = start
		}

		if end != nil && candidate.After(*end) {
			return time.Time{}, false
		}

		return candidate, true

	case RecurrenceWeekly:
		weekdays := make(map[time.Weekday]struct{}, len(rule.Weekdays))

		for _, weekday := range rule.Weekdays {
			weekdays[weekday] = struct{}{}
		}

		mondayOffset := (int(start.Weekday()) + 6) % 7
		anchorMonday := start.AddDate(0, 0, -mondayOffset)

		candidate := after.AddDate(0, 0, 1)
		maxDays := rule.Interval*7 + 7

		for i := 0; i < maxDays; i++ {
			if !candidate.Before(start) &&
				(end == nil || !candidate.After(*end)) {

				daysFromAnchor := int(
					candidate.Sub(anchorMonday).Hours() / 24,
				)
				weekIndex := daysFromAnchor / 7

				if weekIndex >= 0 && weekIndex%rule.Interval == 0 {
					if _, ok := weekdays[candidate.Weekday()]; ok {
						return candidate, true
					}
				}
			}

			if end != nil && candidate.After(*end) {
				return time.Time{}, false
			}

			candidate = candidate.AddDate(0, 0, 1)
		}

		return time.Time{}, false

	case RecurrenceMonthly:
		startMonth := monthIndex(start)
		afterMonth := monthIndex(after)
		limit := afterMonth + rule.Interval*2 + 2

		for currentMonth := afterMonth; currentMonth <= limit; currentMonth++ {
			if (currentMonth-startMonth)%rule.Interval != 0 {
				continue
			}

			year, month := monthFromIndex(currentMonth)

			first := time.Date(
				year,
				month,
				1,
				0,
				0,
				0,
				0,
				time.UTC,
			)

			lastDay := first.AddDate(0, 1, -1).Day()

			// A day such as 31 is skipped in months that do not
			// contain that calendar day.
			if rule.DayOfMonth > lastDay {
				continue
			}

			candidate := time.Date(
				year,
				month,
				rule.DayOfMonth,
				0,
				0,
				0,
				0,
				time.UTC,
			)

			if candidate.Before(start) || !candidate.After(after) {
				continue
			}

			if end != nil && candidate.After(*end) {
				return time.Time{}, false
			}

			return candidate, true
		}
	}

	return time.Time{}, false
}

// resolveLocalWallTime resolves a wall-clock time into a UTC instant.
//
// DST policy:
//   - A nonexistent spring-forward time moves to the first valid minute.
//   - An ambiguous fall-back time chooses the earlier instant.
func resolveLocalWallTime(
	date time.Time,
	localTime string,
	location *time.Location,
) (time.Time, error) {
	clock, err := time.Parse(localTimeLayout, localTime)
	if err != nil {
		return time.Time{}, ErrInvalidRecurrenceTime
	}

	base := time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		clock.Hour(),
		clock.Minute(),
		0,
		0,
		time.UTC,
	)

	for shift := 0; shift <= 180; shift++ {
		wall := base.Add(time.Duration(shift) * time.Minute)

		candidates := wallTimeCandidates(wall, location)

		if len(candidates) > 0 {
			sort.Slice(candidates, func(i, j int) bool {
				return candidates[i].Before(candidates[j])
			})

			return candidates[0], nil
		}
	}

	return time.Time{}, fmt.Errorf(
		"cannot resolve local recurrence time %sT%s in %s",
		date.Format(localDateLayout),
		localTime,
		location.String(),
	)
}

func wallTimeCandidates(
	wall time.Time,
	location *time.Location,
) []time.Time {
	offsets := make(map[int]struct{}, 4)

	for _, delta := range []time.Duration{
		-48 * time.Hour,
		-24 * time.Hour,
		0,
		24 * time.Hour,
		48 * time.Hour,
	} {
		_, offset := wall.Add(delta).In(location).Zone()
		offsets[offset] = struct{}{}
	}

	candidates := make([]time.Time, 0, len(offsets))

	for offset := range offsets {
		candidate := wall.Add(
			-time.Duration(offset) * time.Second,
		)

		local := candidate.In(location)

		if local.Year() == wall.Year() &&
			local.Month() == wall.Month() &&
			local.Day() == wall.Day() &&
			local.Hour() == wall.Hour() &&
			local.Minute() == wall.Minute() {

			candidates = append(candidates, candidate.UTC())
		}
	}

	return candidates
}

func parseLocalDate(value string) (time.Time, error) {
	parsed, err := time.Parse(localDateLayout, value)

	if err != nil || parsed.Format(localDateLayout) != value {
		return time.Time{}, ErrInvalidRecurrenceDate
	}

	return parsed.UTC(), nil
}

func parseOccurrenceKeyDate(value string) (time.Time, error) {
	parsed, err := time.Parse(occurrenceKeyLayout, value)

	if err != nil || parsed.Format(occurrenceKeyLayout) != value {
		return time.Time{}, ErrInvalidOccurrenceKey
	}

	return dateOnly(parsed), nil
}

func dateOnly(value time.Time) time.Time {
	return time.Date(
		value.Year(),
		value.Month(),
		value.Day(),
		0,
		0,
		0,
		0,
		time.UTC,
	)
}

func monthIndex(value time.Time) int {
	return value.Year()*12 + int(value.Month()) - 1
}

func monthFromIndex(value int) (int, time.Month) {
	year := value / 12
	month := time.Month(value%12 + 1)

	return year, month
}
