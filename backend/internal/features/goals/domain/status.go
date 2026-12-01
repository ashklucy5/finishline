package domain

type Status string

const (
	StatusDraft     Status = "draft"
	StatusActive    Status = "active"
	StatusPaused    Status = "paused"
	StatusCompleted Status = "completed"
	StatusCancelled Status = "cancelled"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusDraft,
		StatusActive,
		StatusPaused,
		StatusCompleted,
		StatusCancelled:
		return true
	default:
		return false
	}
}

// CanTransition defines the approved goal lifecycle.
func CanTransition(from, to Status) bool {
	if from == to {
		return from.IsValid()
	}

	switch from {
	case StatusDraft:
		return to == StatusActive ||
			to == StatusCancelled

	case StatusActive:
		return to == StatusPaused ||
			to == StatusCompleted ||
			to == StatusCancelled

	case StatusPaused:
		return to == StatusActive ||
			to == StatusCancelled

	case StatusCompleted:
		return to == StatusActive

	case StatusCancelled:
		return to == StatusDraft

	default:
		return false
	}
}
