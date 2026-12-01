package domain

type Status string

const (
	StatusPlanning  Status = "planning"
	StatusActive    Status = "active"
	StatusOnHold    Status = "on_hold"
	StatusCompleted Status = "completed"
	StatusCancelled Status = "cancelled"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusPlanning,
		StatusActive,
		StatusOnHold,
		StatusCompleted,
		StatusCancelled:
		return true
	default:
		return false
	}
}

// CanTransition determines whether a project can move
// from its current status to the requested status.
func CanTransition(from, to Status) bool {
	if from == to {
		return true
	}

	switch from {
	case StatusPlanning:
		return to == StatusActive ||
			to == StatusCancelled

	case StatusActive:
		return to == StatusOnHold ||
			to == StatusCompleted ||
			to == StatusCancelled

	case StatusOnHold:
		return to == StatusActive ||
			to == StatusCancelled

	case StatusCompleted:
		return to == StatusActive

	case StatusCancelled:
		return to == StatusPlanning

	default:
		return false
	}
}
