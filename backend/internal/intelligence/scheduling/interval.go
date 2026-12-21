package scheduling

import "time"

// Interval represents [Start, End). Adjacent intervals share no elapsed time.
type Interval struct {
	Start time.Time
	End   time.Time
}
