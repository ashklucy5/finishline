package domain

type MilestoneStatus string

const (
	MilestoneStatusPlanned    MilestoneStatus = "planned"
	MilestoneStatusInProgress MilestoneStatus = "in_progress"
	MilestoneStatusCompleted  MilestoneStatus = "completed"
	MilestoneStatusMissed     MilestoneStatus = "missed"
	MilestoneStatusCancelled  MilestoneStatus = "cancelled"
)

func (s MilestoneStatus) IsValid() bool {
	switch s {
	case MilestoneStatusPlanned,
		MilestoneStatusInProgress,
		MilestoneStatusCompleted,
		MilestoneStatusMissed,
		MilestoneStatusCancelled:
		return true
	default:
		return false
	}
}

// CanTransitionMilestone determines whether a milestone may move
// from its current status to the requested status.
func CanTransitionMilestone(
	from MilestoneStatus,
	to MilestoneStatus,
) bool {
	if !from.IsValid() || !to.IsValid() {
		return false
	}

	if from == to {
		return true
	}

	switch from {
	case MilestoneStatusPlanned:
		return to == MilestoneStatusInProgress ||
			to == MilestoneStatusCompleted ||
			to == MilestoneStatusMissed ||
			to == MilestoneStatusCancelled

	case MilestoneStatusInProgress:
		return to == MilestoneStatusPlanned ||
			to == MilestoneStatusCompleted ||
			to == MilestoneStatusMissed ||
			to == MilestoneStatusCancelled

	case MilestoneStatusCompleted:
		return to == MilestoneStatusInProgress

	case MilestoneStatusMissed:
		return to == MilestoneStatusPlanned ||
			to == MilestoneStatusInProgress ||
			to == MilestoneStatusCancelled

	case MilestoneStatusCancelled:
		return to == MilestoneStatusPlanned

	default:
		return false
	}
}
