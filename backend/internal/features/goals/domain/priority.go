package domain

type Priority int8

const (
	PriorityP1 Priority = 1
	PriorityP2 Priority = 2
	PriorityP3 Priority = 3
	PriorityP4 Priority = 4
	PriorityP5 Priority = 5

	DefaultPriority Priority = PriorityP3
)

func (p Priority) IsValid() bool {
	return p >= PriorityP1 && p <= PriorityP5
}

func (p Priority) String() string {
	switch p {
	case PriorityP1:
		return "P1"
	case PriorityP2:
		return "P2"
	case PriorityP3:
		return "P3"
	case PriorityP4:
		return "P4"
	case PriorityP5:
		return "P5"
	default:
		return "Unknown"
	}
}
