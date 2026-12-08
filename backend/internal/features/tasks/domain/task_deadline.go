package domain

import (
	"fmt"
	"time"
)

type DeadlineKind string

const (
	DeadlineHard     DeadlineKind = "hard"
	DeadlineFlexible DeadlineKind = "flexible"
)

// Deadline represents the temporal boundary for a task.
type Deadline struct {
	Kind          DeadlineKind
	DueAt         *time.Time
	DueDate       *string
	FlexibleUntil *time.Time
}

func (d *Deadline) Validate() error {
	if d == nil {
		return nil
	}

	if d.Kind != DeadlineHard && d.Kind != DeadlineFlexible {
		return ErrInvalidDeadlineKind
	}

	// Exactly one deadline representation must be provided.
	if (d.DueAt == nil) == (d.DueDate == nil) {
		return fmt.Errorf(
			"%w: provide exactly one of due timestamp or due date",
			ErrInvalidDeadline,
		)
	}

	var target time.Time

	if d.DueAt != nil {
		if d.DueAt.IsZero() {
			return ErrInvalidDeadline
		}
		target = d.DueAt.UTC()
	}

	if d.DueDate != nil {
		parsed, err := time.Parse("2006-01-02", *d.DueDate)
		if err != nil || parsed.Format("2006-01-02") != *d.DueDate {
			return fmt.Errorf(
				"%w: date must use YYYY-MM-DD",
				ErrInvalidDeadline,
			)
		}
		target = parsed.UTC()
	}

	if d.Kind == DeadlineHard && d.FlexibleUntil != nil {
		return fmt.Errorf(
			"%w: hard deadlines cannot have a flexible adjustment boundary",
			ErrInvalidDeadline,
		)
	}

	if d.FlexibleUntil != nil {
		if d.FlexibleUntil.IsZero() {
			return ErrInvalidDeadline
		}

		if d.FlexibleUntil.Before(target) {
			return ErrInvalidDeadlineBoundary
		}
	}

	return nil
}

func (d *Deadline) Clone() *Deadline {
	if d == nil {
		return nil
	}

	var dueDate *string

	if d.DueDate != nil {
		value := *d.DueDate
		dueDate = &value
	}

	return &Deadline{
		Kind:          d.Kind,
		DueAt:         cloneTime(d.DueAt),
		DueDate:       dueDate,
		FlexibleUntil: cloneTime(d.FlexibleUntil),
	}
}

func normalizeDeadline(value *Deadline) *Deadline {
	if value == nil {
		return nil
	}

	result := value.Clone()

	// An unspecified deadline classification defaults to flexible.
	// Hard deadlines must be explicitly confirmed.
	if result.Kind == "" {
		result.Kind = DeadlineFlexible
	}

	if result.DueAt != nil {
		value := result.DueAt.UTC()
		result.DueAt = &value
	}

	if result.FlexibleUntil != nil {
		value := result.FlexibleUntil.UTC()
		result.FlexibleUntil = &value
	}

	return result
}
