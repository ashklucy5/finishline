package domain

type DeliverableStatus string

const (
	DeliverableStatusPlanned    DeliverableStatus = "planned"
	DeliverableStatusInProgress DeliverableStatus = "in_progress"
	DeliverableStatusAccepted   DeliverableStatus = "accepted"
	DeliverableStatusRejected   DeliverableStatus = "rejected"
)

func (s DeliverableStatus) IsValid() bool {
	switch s {
	case DeliverableStatusPlanned,
		DeliverableStatusInProgress,
		DeliverableStatusAccepted,
		DeliverableStatusRejected:
		return true
	default:
		return false
	}
}

// CanTransitionDeliverable determines whether a deliverable
// may move to another status.
func CanTransitionDeliverable(
	from DeliverableStatus,
	to DeliverableStatus,
) bool {
	if !from.IsValid() || !to.IsValid() {
		return false
	}

	if from == to {
		return true
	}

	switch from {
	case DeliverableStatusPlanned:
		return to == DeliverableStatusInProgress ||
			to == DeliverableStatusAccepted ||
			to == DeliverableStatusRejected

	case DeliverableStatusInProgress:
		return to == DeliverableStatusPlanned ||
			to == DeliverableStatusAccepted ||
			to == DeliverableStatusRejected

	case DeliverableStatusAccepted:
		return to == DeliverableStatusInProgress

	case DeliverableStatusRejected:
		return to == DeliverableStatusPlanned ||
			to == DeliverableStatusInProgress

	default:
		return false
	}
}
