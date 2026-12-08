package parsing

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
)

var durationTokenPattern = regexp.MustCompile(
	`(?i)([0-9]+)\s*(hours?|hrs?|h|minutes?|mins?|m)`,
)

// ParseDurationMinutes parses a non-negative active-work duration.
//
// Supported examples:
//   - 90m
//   - 90 minutes
//   - 1h
//   - 1 hour
//   - 1h 30m
//   - 1 hour 30 minutes
//   - 1h30m
//
// Days and weeks are deliberately excluded because calendar time is not
// equivalent to active working time.
//
// If both hours and minutes are supplied, minutes must be below 60.
func ParseDurationMinutes(input string) (int, error) {
	input = strings.TrimSpace(input)

	if input == "" {
		return 0, ErrEmptyInput
	}

	if len(input) > 128 {
		return 0, ErrInputTooLong
	}

	lower := strings.ToLower(input)

	matches := durationTokenPattern.FindAllStringSubmatch(lower, -1)

	if len(matches) == 0 {
		return 0, ErrUnsupportedDurationGrammar
	}

	// Remove recognized duration tokens and optional conjunctions.
	// Any remaining text makes the input unsupported.
	residue := durationTokenPattern.ReplaceAllString(lower, "")
	residue = strings.ReplaceAll(residue, "and", "")

	if strings.TrimSpace(residue) != "" {
		return 0, ErrUnsupportedDurationGrammar
	}

	var hours uint64
	var minutes uint64

	hoursSeen := false
	minutesSeen := false

	for _, match := range matches {
		amount, err := strconv.ParseUint(match[1], 10, 64)
		if err != nil {
			return 0, ErrDurationOverflow
		}

		unit := strings.ToLower(match[2])

		isHour := strings.HasPrefix(unit, "h")

		if isHour {
			if hoursSeen || minutesSeen {
				return 0, ErrInvalidDuration
			}

			hours = amount
			hoursSeen = true
			continue
		}

		if minutesSeen {
			return 0, ErrInvalidDuration
		}

		minutes = amount
		minutesSeen = true
	}

	if hoursSeen && minutesSeen && minutes >= 60 {
		return 0, ErrInvalidDuration
	}

	maxInt := uint64(^uint(0) >> 1)

	if hours > maxInt/60 {
		return 0, ErrDurationOverflow
	}

	total := hours*60 + minutes

	if total > maxInt {
		return 0, ErrDurationOverflow
	}

	return int(total), nil
}

// ParseDurationEstimate parses either:
//   - One likely-only duration: "90 minutes"
//   - A three-point estimate: "30m / 45m / 60m"
//
// The three-point order is minimum / likely / maximum.
// No midpoint or likely value is invented from a two-bound range.
func ParseDurationEstimate(
	input string,
) (*taskdomain.DurationEstimate, error) {
	input = strings.TrimSpace(input)

	if input == "" {
		return nil, ErrEmptyInput
	}

	if len(input) > 384 {
		return nil, ErrInputTooLong
	}

	parts := strings.Split(input, "/")

	switch len(parts) {
	case 1:
		likely, err := ParseDurationMinutes(parts[0])
		if err != nil {
			return nil, err
		}

		estimate, err := taskdomain.NewLikelyDurationEstimate(likely)
		if err != nil {
			return nil, fmt.Errorf(
				"%w: %v",
				ErrInvalidDurationEstimate,
				err,
			)
		}

		return estimate, nil

	case 3:
		minimum, err := ParseDurationMinutes(parts[0])
		if err != nil {
			return nil, err
		}

		likely, err := ParseDurationMinutes(parts[1])
		if err != nil {
			return nil, err
		}

		maximum, err := ParseDurationMinutes(parts[2])
		if err != nil {
			return nil, err
		}

		estimate, err := taskdomain.NewDurationEstimate(
			minimum,
			likely,
			maximum,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"%w: %v",
				ErrInvalidDurationEstimate,
				err,
			)
		}

		return estimate, nil

	default:
		return nil, ErrUnsupportedDurationGrammar
	}
}
