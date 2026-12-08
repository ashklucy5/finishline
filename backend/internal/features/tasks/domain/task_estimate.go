package domain

import "fmt"

// DurationEstimate represents estimated active working time.
//
// All values are measured in minutes.
//
// Minimum, likely and maximum are optional individually for
// legacy compatibility. However, if either minimum or maximum
// is supplied, all three values are required.
type DurationEstimate struct {
	MinimumMinutes *int
	LikelyMinutes  *int
	MaximumMinutes *int
}

// NewDurationEstimate constructs a complete three-point estimate.
func NewDurationEstimate(
	minimum int,
	likely int,
	maximum int,
) (*DurationEstimate, error) {
	estimate := &DurationEstimate{
		MinimumMinutes: intPointer(minimum),
		LikelyMinutes:  intPointer(likely),
		MaximumMinutes: intPointer(maximum),
	}

	if err := estimate.Validate(); err != nil {
		return nil, err
	}

	return estimate, nil
}

// NewLikelyDurationEstimate supports existing records that only
// contain estimate_minutes.
func NewLikelyDurationEstimate(
	likely int,
) (*DurationEstimate, error) {
	estimate := &DurationEstimate{
		LikelyMinutes: intPointer(likely),
	}

	if err := estimate.Validate(); err != nil {
		return nil, err
	}

	return estimate, nil
}

// Validate checks estimate completeness and ordering.
func (e *DurationEstimate) Validate() error {
	if e == nil {
		return nil
	}

	if e.MinimumMinutes == nil &&
		e.LikelyMinutes == nil &&
		e.MaximumMinutes == nil {
		return ErrInvalidDurationEstimate
	}

	values := []*int{
		e.MinimumMinutes,
		e.LikelyMinutes,
		e.MaximumMinutes,
	}

	for _, value := range values {
		if value != nil && *value < 0 {
			return fmt.Errorf(
				"%w: durations cannot be negative",
				ErrInvalidDurationEstimate,
			)
		}
	}

	// A likely-only estimate is valid for backward compatibility.
	if e.MinimumMinutes == nil && e.MaximumMinutes == nil {
		return nil
	}

	if e.MinimumMinutes == nil ||
		e.LikelyMinutes == nil ||
		e.MaximumMinutes == nil {
		return fmt.Errorf(
			"%w: minimum, likely and maximum must be provided together",
			ErrInvalidDurationEstimate,
		)
	}

	if *e.MinimumMinutes > *e.LikelyMinutes {
		return fmt.Errorf(
			"%w: minimum exceeds likely duration",
			ErrInvalidDurationEstimate,
		)
	}

	if *e.LikelyMinutes > *e.MaximumMinutes {
		return fmt.Errorf(
			"%w: likely duration exceeds maximum",
			ErrInvalidDurationEstimate,
		)
	}

	return nil
}

func (e *DurationEstimate) Clone() *DurationEstimate {
	if e == nil {
		return nil
	}

	return &DurationEstimate{
		MinimumMinutes: cloneInt(e.MinimumMinutes),
		LikelyMinutes:  cloneInt(e.LikelyMinutes),
		MaximumMinutes: cloneInt(e.MaximumMinutes),
	}
}

func intPointer(value int) *int {
	return &value
}

func cloneInt(value *int) *int {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}
