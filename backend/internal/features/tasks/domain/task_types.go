package domain

// TaskType identifies the kind of work represented by a task.
type TaskType string

const (
	TaskTypeTask  TaskType = "task"
	TaskTypeHabit TaskType = "habit"
	TaskTypeEvent TaskType = "event"
)

func (t TaskType) IsValid() bool {
	switch t {
	case TaskTypeTask, TaskTypeHabit, TaskTypeEvent:
		return true
	default:
		return false
	}
}

// TaskStatus represents the current execution state.
type TaskStatus string

const (
	TaskStatusReady      TaskStatus = "ready"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusOnHold     TaskStatus = "on_hold"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusCancelled  TaskStatus = "cancelled"
)

func (s TaskStatus) IsValid() bool {
	switch s {
	case TaskStatusReady,
		TaskStatusInProgress,
		TaskStatusOnHold,
		TaskStatusCompleted,
		TaskStatusCancelled:
		return true
	default:
		return false
	}
}

// CanTransitionTask determines whether a status transition is valid.
func CanTransitionTask(from, to TaskStatus) bool {
	if !from.IsValid() || !to.IsValid() {
		return false
	}

	if from == to {
		return true
	}

	switch from {
	case TaskStatusReady:
		return to == TaskStatusInProgress ||
			to == TaskStatusOnHold ||
			to == TaskStatusCompleted ||
			to == TaskStatusCancelled

	case TaskStatusInProgress:
		return to == TaskStatusReady ||
			to == TaskStatusOnHold ||
			to == TaskStatusCompleted ||
			to == TaskStatusCancelled

	case TaskStatusOnHold:
		return to == TaskStatusReady ||
			to == TaskStatusInProgress ||
			to == TaskStatusCompleted ||
			to == TaskStatusCancelled

	case TaskStatusCompleted:
		return to == TaskStatusReady ||
			to == TaskStatusInProgress

	case TaskStatusCancelled:
		return to == TaskStatusReady ||
			to == TaskStatusInProgress

	default:
		return false
	}
}

// TaskPriority preserves the existing database range of 1–5.
// The meaning and presentation of each level are defined by the
// application configuration rather than assumed by the domain.
type TaskPriority int

const (
	TaskPriority1 TaskPriority = 1
	TaskPriority2 TaskPriority = 2
	TaskPriority3 TaskPriority = 3
	TaskPriority4 TaskPriority = 4
	TaskPriority5 TaskPriority = 5
)

func (p TaskPriority) IsValid() bool {
	return p >= TaskPriority1 && p <= TaskPriority5
}
