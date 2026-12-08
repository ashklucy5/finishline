package parsing

import (
	"strconv"
	"strings"

	projectdomain "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
)

type Priority int

const (
	MinimumPriority Priority = 1
	MaximumPriority Priority = 5
)

// IsValid reports whether the priority is within the existing 1-5 range.
func (priority Priority) IsValid() bool {
	return priority >= MinimumPriority &&
		priority <= MaximumPriority
}

// ParsePriority accepts:
//   - "1" through "5"
//   - "P1" through "P5"
//   - "priority 1" through "priority 5"
//
// Words such as high, medium and low are intentionally not interpreted.
// The application owns the meaning of individual priority levels.
func ParsePriority(input string) (Priority, error) {
	normalized := strings.ToLower(strings.TrimSpace(input))

	if normalized == "" {
		return 0, ErrEmptyInput
	}

	if len(normalized) > 32 {
		return 0, ErrInputTooLong
	}

	if strings.HasPrefix(normalized, "priority ") {
		normalized = strings.TrimSpace(
			strings.TrimPrefix(normalized, "priority "),
		)
	}

	normalized = strings.TrimPrefix(normalized, "p")

	if len(normalized) != 1 ||
		normalized[0] < '1' ||
		normalized[0] > '5' {
		return 0, ErrInvalidPriority
	}

	value, err := strconv.Atoi(normalized)
	if err != nil {
		return 0, ErrInvalidPriority
	}

	priority := Priority(value)

	if !priority.IsValid() {
		return 0, ErrInvalidPriority
	}

	return priority, nil
}

// ParseTaskPriority returns the existing Task domain priority type.
func ParseTaskPriority(
	input string,
) (taskdomain.TaskPriority, error) {
	priority, err := ParsePriority(input)
	if err != nil {
		return 0, err
	}

	return taskdomain.TaskPriority(priority), nil
}

// ParseProjectPriority returns the existing Project domain priority type.
func ParseProjectPriority(
	input string,
) (projectdomain.Priority, error) {
	priority, err := ParsePriority(input)
	if err != nil {
		return 0, err
	}

	return projectdomain.Priority(priority), nil
}

// ParseDeadlineKind accepts only an explicit "hard" or "flexible" value.
// It never infers deadline classification from surrounding prose.
func ParseDeadlineKind(
	input string,
) (taskdomain.DeadlineKind, error) {
	switch strings.ToLower(strings.TrimSpace(input)) {
	case "hard":
		return taskdomain.DeadlineHard, nil

	case "flexible":
		return taskdomain.DeadlineFlexible, nil

	default:
		return "", ErrInvalidDeadlineKind
	}
}
