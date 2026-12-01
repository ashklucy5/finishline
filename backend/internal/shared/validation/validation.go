package validation

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Violation describes a failed validation rule.
// Input values are deliberately not retained.
type Violation struct {
	Field string
	Rule  string
}

// Error contains one or more validation violations.
type Error struct {
	violations []Violation
}

// New creates a validation error.
func New(violations ...Violation) *Error {
	copied := append([]Violation(nil), violations...)

	return &Error{
		violations: copied,
	}
}

func (e *Error) Error() string {
	if e == nil || len(e.violations) == 0 {
		return "validation failed"
	}

	parts := make([]string, 0, len(e.violations))

	for _, violation := range e.violations {
		if violation.Field == "" {
			parts = append(parts, violation.Rule)
			continue
		}

		parts = append(
			parts,
			violation.Field+" "+violation.Rule,
		)
	}

	return "validation failed: " + strings.Join(parts, "; ")
}

// Violations returns an independent copy.
func (e *Error) Violations() []Violation {
	if e == nil {
		return nil
	}

	return append([]Violation(nil), e.violations...)
}

// Required verifies that a string contains non-whitespace content.
func Required(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return New(Violation{
			Field: field,
			Rule:  "is required",
		})
	}

	return nil
}

// MaxRunes validates the Unicode code-point count.
func MaxRunes(
	field string,
	value string,
	maximum int,
) error {
	if maximum < 0 {
		return fmt.Errorf(
			"maximum rune count cannot be negative",
		)
	}

	if utf8.RuneCountInString(value) > maximum {
		return New(Violation{
			Field: field,
			Rule: fmt.Sprintf(
				"must contain at most %d characters",
				maximum,
			),
		})
	}

	return nil
}

// OneOf verifies that a value matches an allowed option exactly.
func OneOf(
	field string,
	value string,
	allowed ...string,
) error {
	for _, candidate := range allowed {
		if value == candidate {
			return nil
		}
	}

	return New(Violation{
		Field: field,
		Rule: "must be one of: " +
			strings.Join(allowed, ", "),
	})
}

// PositiveInt64 verifies that the value is greater than zero.
func PositiveInt64(field string, value int64) error {
	if value <= 0 {
		return New(Violation{
			Field: field,
			Rule:  "must be greater than zero",
		})
	}

	return nil
}

// DateRange verifies that end is not earlier than start.
// A nil endpoint represents an optional date.
func DateRange(
	startField string,
	start *time.Time,
	endField string,
	end *time.Time,
) error {
	if start == nil ||
		end == nil ||
		!end.Before(*start) {
		return nil
	}

	return New(Violation{
		Field: endField,
		Rule:  "must not be earlier than " + startField,
	})
}
