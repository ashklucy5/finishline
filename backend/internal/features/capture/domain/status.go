package domain

// Status represents the processing state of a captured item.
type Status string

const (
	StatusInbox     Status = "inbox"
	StatusProcessed Status = "processed"
	StatusArchived  Status = "archived"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusInbox, StatusProcessed, StatusArchived:
		return true
	default:
		return false
	}
}

// CanTransition reports whether a capture item may move to another state.
func CanTransition(from, to Status) bool {
	if from == to {
		return true
	}

	switch from {
	case StatusInbox:
		return to == StatusProcessed || to == StatusArchived

	case StatusProcessed:
		return to == StatusArchived

	default:
		return false
	}
}
