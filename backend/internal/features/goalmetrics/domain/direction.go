package domain

// Direction defines how a metric's current value relates to its target.
type Direction string

const (
	DirectionIncrease Direction = "increase"
	DirectionDecrease Direction = "decrease"
	DirectionMaintain Direction = "maintain"
)

// IsValid reports whether the direction is supported by the domain.
func (d Direction) IsValid() bool {
	switch d {
	case DirectionIncrease, DirectionDecrease, DirectionMaintain:
		return true
	default:
		return false
	}
}

// MaintainState describes the current measurement relative to its acceptable range.
type MaintainState string

const (
	MaintainStateWithinRange        MaintainState = "within_range"
	MaintainStateBelowRange         MaintainState = "below_range"
	MaintainStateAboveRange         MaintainState = "above_range"
	MaintainStateNeedsConfiguration MaintainState = "needs_configuration"
)

// Progress contains a deterministic assessment of a goal metric.
//
// Percentage is populated only for configured increase and decrease metrics.
// Maintain metrics are classified against their configured acceptable range
// instead of being assigned an artificial percentage. Legacy metrics whose
// required configuration was not stored are explicitly marked as needing
// configuration; they are never assigned invented progress.
type Progress struct {
	Direction          Direction
	Percentage         *float64
	Satisfied          bool
	MaintainState      MaintainState
	NeedsConfiguration bool
}
