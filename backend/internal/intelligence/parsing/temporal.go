package parsing

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

type TemporalKind string

const (
	TemporalDate      TemporalKind = "date"
	TemporalTimestamp TemporalKind = "timestamp"
)

// TemporalValue is an immutable parsed date or timestamp.
type TemporalValue struct {
	kind  TemporalKind
	value facts.Value
}

func (value TemporalValue) Kind() TemporalKind {
	return value.kind
}

func (value TemporalValue) ValueType() facts.ValueType {
	return value.value.Type()
}

func (value TemporalValue) Value() facts.Value {
	return value.value
}

func (value TemporalValue) CalendarDate() (facts.CalendarDate, bool) {
	if value.kind != TemporalDate {
		return facts.CalendarDate{}, false
	}

	return value.value.DateValue()
}

func (value TemporalValue) Timestamp() (time.Time, bool) {
	if value.kind != TemporalTimestamp {
		return time.Time{}, false
	}

	return value.value.TimestampValue()
}

type calendarDate struct {
	year  int
	month time.Month
	day   int
}

type clockTime struct {
	hour   int
	minute int
}

var (
	isoDatePattern = regexp.MustCompile(
		`^\d{4}-\d{2}-\d{2}$`,
	)

	localDateTimePattern = regexp.MustCompile(
		`^(\d{4}-\d{2}-\d{2})[ T](\d{2}:\d{2})$`,
	)

	relativeDatePattern = regexp.MustCompile(
		`^in ([1-9][0-9]*) (day|days|week|weeks)$`,
	)

	relativeClockPattern = regexp.MustCompile(
		`^in ([1-9][0-9]*) (minute|minutes|hour|hours)$`,
	)

	nextWeekdayPattern = regexp.MustCompile(
		`^next (monday|tuesday|wednesday|thursday|friday|saturday|sunday)$`,
	)

	clock24Pattern = regexp.MustCompile(
		`^([01][0-9]|2[0-3]):([0-5][0-9])$`,
	)

	clock12Pattern = regexp.MustCompile(
		`^([1-9]|1[0-2])(?::([0-5][0-9]))?\s*(am|pm)$`,
	)
)

// ParseDateTime parses the documented deterministic date/time grammar.
//
// Supported:
//   - YYYY-MM-DD
//   - RFC3339 timestamps with explicit timezone
//   - YYYY-MM-DD HH:MM with an explicit Context.Location
//   - today, tomorrow, yesterday
//   - in N days / in N weeks
//   - next Monday through next Sunday
//   - in N hours / in N minutes
//   - relative or absolute date followed by "at HH:MM"
//   - relative or absolute date followed by "at 3pm"
//
// Relative calendar expressions require both ReferenceTime and Location.
// Local timestamps require Location.
// RFC3339 timestamps already contain their timezone.
func ParseDateTime(
	input string,
	context Context,
) (TemporalValue, error) {
	input = strings.TrimSpace(input)

	if input == "" {
		return TemporalValue{}, ErrEmptyInput
	}

	if len(input) > 128 {
		return TemporalValue{}, ErrInputTooLong
	}

	// Absolute calendar date.
	if isoDatePattern.MatchString(input) {
		date, err := parseISODate(input)
		if err != nil {
			return TemporalValue{}, err
		}

		return makeDateValue(date)
	}

	// Absolute timestamp with an explicit timezone.
	timestamp, err := time.Parse(time.RFC3339Nano, input)
	if err == nil {
		return makeTimestampValue(timestamp)
	}

	// A timestamp that looks like RFC3339 but is invalid must not be
	// silently reinterpreted as a different grammar.
	if strings.Contains(input, "T") &&
		(hasExplicitTimezoneSuffix(input)) {
		return TemporalValue{}, ErrInvalidDateTime
	}

	lower := strings.ToLower(input)

	// Relative or absolute local date followed by a clock time.
	if parts := strings.Split(lower, " at "); len(parts) == 2 {
		if strings.TrimSpace(parts[0]) == "" ||
			strings.TrimSpace(parts[1]) == "" {
			return TemporalValue{}, ErrInvalidDateTime
		}

		date, err := parseDatePart(
			strings.TrimSpace(parts[0]),
			context,
		)
		if err != nil {
			return TemporalValue{}, err
		}

		clock, err := parseClockTime(strings.TrimSpace(parts[1]))
		if err != nil {
			return TemporalValue{}, err
		}

		return makeLocalTimestamp(date, clock, context.Location)
	}

	if strings.Contains(lower, " at ") {
		return TemporalValue{}, ErrUnsupportedDateTimeGrammar
	}

	// Local date/time without the word "at".
	if match := localDateTimePattern.FindStringSubmatch(input); match != nil {
		date, err := parseISODate(match[1])
		if err != nil {
			return TemporalValue{}, err
		}

		clock, err := parseClockTime(match[2])
		if err != nil {
			return TemporalValue{}, err
		}

		return makeLocalTimestamp(date, clock, context.Location)
	}

	// "now" uses the explicitly supplied reference time.
	if lower == "now" {
		if err := context.validateReferenceTime(); err != nil {
			return TemporalValue{}, err
		}

		return makeTimestampValue(context.ReferenceTime)
	}

	// Elapsed-time expressions.
	if match := relativeClockPattern.FindStringSubmatch(lower); match != nil {
		if err := context.validateReferenceTime(); err != nil {
			return TemporalValue{}, err
		}

		amount, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil || amount < 1 {
			return TemporalValue{}, ErrInvalidDateTime
		}

		var unit time.Duration

		switch match[2] {
		case "minute", "minutes":
			unit = time.Minute
		case "hour", "hours":
			unit = time.Hour
		default:
			return TemporalValue{}, ErrUnsupportedDateTimeGrammar
		}

		if amount > int64(^uint64(0)>>1)/int64(unit) {
			return TemporalValue{}, ErrInvalidDateTime
		}

		return makeTimestampValue(
			context.ReferenceTime.Add(
				time.Duration(amount) * unit,
			),
		)
	}

	// Calendar date expressions.
	date, err := parseDatePart(lower, context)
	if err != nil {
		return TemporalValue{}, err
	}

	return makeDateValue(date)
}

func parseISODate(input string) (calendarDate, error) {
	parsed, err := time.Parse("2006-01-02", input)

	if err != nil ||
		parsed.Format("2006-01-02") != input ||
		parsed.Year() < 1 {
		return calendarDate{}, ErrInvalidDateTime
	}

	return calendarDate{
		year:  parsed.Year(),
		month: parsed.Month(),
		day:   parsed.Day(),
	}, nil
}

func parseDatePart(
	input string,
	context Context,
) (calendarDate, error) {
	if isoDatePattern.MatchString(input) {
		return parseISODate(input)
	}

	if err := context.validateCalendarContext(); err != nil {
		return calendarDate{}, err
	}

	localReference := context.ReferenceTime.In(context.Location)

	base := time.Date(
		localReference.Year(),
		localReference.Month(),
		localReference.Day(),
		0, 0, 0, 0,
		time.UTC,
	)

	switch input {
	case "today":
		return fromCalendarTime(base), nil

	case "tomorrow":
		return fromCalendarTime(base.AddDate(0, 0, 1)), nil

	case "yesterday":
		return fromCalendarTime(base.AddDate(0, 0, -1)), nil
	}

	if match := relativeDatePattern.FindStringSubmatch(input); match != nil {
		amount, err := strconv.Atoi(match[1])
		if err != nil {
			return calendarDate{}, ErrInvalidDateTime
		}

		days := amount

		if strings.HasPrefix(match[2], "week") {
			if amount > int(^uint(0)>>1)/7 {
				return calendarDate{}, ErrInvalidDateTime
			}

			days = amount * 7
		}

		return fromCalendarTime(base.AddDate(0, 0, days)), nil
	}

	if match := nextWeekdayPattern.FindStringSubmatch(input); match != nil {
		target, ok := weekdayFromName(match[1])
		if !ok {
			return calendarDate{}, ErrInvalidDateTime
		}

		delta := (int(target) - int(base.Weekday()) + 7) % 7

		// "Next Monday" means the next occurrence, not today.
		if delta == 0 {
			delta = 7
		}

		return fromCalendarTime(base.AddDate(0, 0, delta)), nil
	}

	return calendarDate{}, ErrUnsupportedDateTimeGrammar
}

func weekdayFromName(value string) (time.Weekday, bool) {
	switch value {
	case "sunday":
		return time.Sunday, true
	case "monday":
		return time.Monday, true
	case "tuesday":
		return time.Tuesday, true
	case "wednesday":
		return time.Wednesday, true
	case "thursday":
		return time.Thursday, true
	case "friday":
		return time.Friday, true
	case "saturday":
		return time.Saturday, true
	default:
		return 0, false
	}
}

func fromCalendarTime(value time.Time) calendarDate {
	return calendarDate{
		year:  value.Year(),
		month: value.Month(),
		day:   value.Day(),
	}
}

func parseClockTime(input string) (clockTime, error) {
	if match := clock24Pattern.FindStringSubmatch(input); match != nil {
		hour, _ := strconv.Atoi(match[1])
		minute, _ := strconv.Atoi(match[2])

		return clockTime{
			hour:   hour,
			minute: minute,
		}, nil
	}

	if match := clock12Pattern.FindStringSubmatch(input); match != nil {
		hour, _ := strconv.Atoi(match[1])

		minute := 0

		if match[2] != "" {
			minute, _ = strconv.Atoi(match[2])
		}

		if match[3] == "pm" && hour != 12 {
			hour += 12
		}

		if match[3] == "am" && hour == 12 {
			hour = 0
		}

		return clockTime{
			hour:   hour,
			minute: minute,
		}, nil
	}

	return clockTime{}, ErrInvalidLocalTime
}

func makeDateValue(date calendarDate) (TemporalValue, error) {
	value, err := facts.NewDateValue(
		date.year,
		date.month,
		date.day,
	)
	if err != nil {
		return TemporalValue{}, ErrInvalidDateTime
	}

	return TemporalValue{
		kind:  TemporalDate,
		value: value,
	}, nil
}

func makeTimestampValue(timestamp time.Time) (TemporalValue, error) {
	value, err := facts.NewTimestampValue(timestamp)
	if err != nil {
		return TemporalValue{}, ErrInvalidDateTime
	}

	return TemporalValue{
		kind:  TemporalTimestamp,
		value: value,
	}, nil
}

func makeLocalTimestamp(
	date calendarDate,
	clock clockTime,
	location *time.Location,
) (TemporalValue, error) {
	if location == nil {
		return TemporalValue{}, ErrLocationRequired
	}

	candidate := time.Date(
		date.year,
		date.month,
		date.day,
		clock.hour,
		clock.minute,
		0,
		0,
		location,
	)

	local := candidate.In(location)

	// Go may normalize nonexistent local times across a timezone transition.
	// Reject them instead of silently changing the user's requested time.
	if local.Year() != date.year ||
		local.Month() != date.month ||
		local.Day() != date.day ||
		local.Hour() != clock.hour ||
		local.Minute() != clock.minute {
		return TemporalValue{}, ErrInvalidLocalTime
	}

	// Reject ambiguous local times during a repeated daylight-saving hour.
	// RFC3339 with an explicit offset can be used to disambiguate them.
	for offset := -180; offset <= 180; offset++ {
		if offset == 0 {
			continue
		}

		alternative := candidate.Add(
			time.Duration(offset) * time.Minute,
		).In(location)

		if alternative.Year() == date.year &&
			alternative.Month() == date.month &&
			alternative.Day() == date.day &&
			alternative.Hour() == clock.hour &&
			alternative.Minute() == clock.minute &&
			alternative.Second() == 0 {
			return TemporalValue{}, ErrAmbiguousLocalTime
		}
	}

	return makeTimestampValue(candidate)
}

func hasExplicitTimezoneSuffix(input string) bool {
	if strings.HasSuffix(input, "Z") ||
		strings.HasSuffix(input, "z") {
		return true
	}

	if len(input) < 6 {
		return false
	}

	suffix := input[len(input)-6:]

	if suffix[0] != '+' && suffix[0] != '-' {
		return false
	}

	return suffix[3] == ':'
}
