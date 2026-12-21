package domain

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const AnalyticsMaxDays = 90

// From is inclusive; Until is exclusive.
// Dates use Zone, not elapsed 24h periods.
type AnalyticsQuery struct {
	From, Until, Zone string
	ProjectID         *id.UUID
}

// Zero means no recorded evidence, not proof that no work occurred.
// ConfirmedSessionMillis is attributed to the session's end date.
// It is not additive with ObservedFocusMillis.
type ExecutionMetrics struct {
	ObservedFocusMillis    int64
	ConfirmedSessionMillis int64
	EndedSessions          int64
	InterruptedSessions    int64
	ReviewedSessions       int64
	BlockedSessions        int64
	CommitmentsDue         int64
	Fulfilled              int64
	Missed                 int64
	Postponed              int64
	Cancelled              int64
	OverdueOpen            int64
}

func (m *ExecutionMetrics) Add(v ExecutionMetrics) {
	m.ObservedFocusMillis += v.ObservedFocusMillis
	m.ConfirmedSessionMillis += v.ConfirmedSessionMillis
	m.EndedSessions += v.EndedSessions
	m.InterruptedSessions += v.InterruptedSessions
	m.ReviewedSessions += v.ReviewedSessions
	m.BlockedSessions += v.BlockedSessions
	m.CommitmentsDue += v.CommitmentsDue
	m.Fulfilled += v.Fulfilled
	m.Missed += v.Missed
	m.Postponed += v.Postponed
	m.Cancelled += v.Cancelled
	m.OverdueOpen += v.OverdueOpen
}

type AnalyticsDay struct {
	Date       string
	Start, End time.Time
	Metrics    ExecutionMetrics
}

type TaskExecutionEvidence struct {
	TaskID                  id.UUID
	Title                   string
	Missed                  int64
	Postponed               int64
	SetbacksAfterLastReview int64
	BlockedSessions         int64
}

type AnalyticsSnapshot struct {
	Query AnalyticsQuery
	AsOf  time.Time
	Days  []AnalyticsDay
	Tasks []TaskExecutionEvidence
}

// NewAnalyticsSnapshot validates a bounded civil-date reporting window.
// The current local day may be partial; future local days are not reports.
func NewAnalyticsSnapshot(
	q AnalyticsQuery,
	now time.Time,
) (AnalyticsSnapshot, error) {
	var out AnalyticsSnapshot

	if !ValidTime(now) || (q.ProjectID != nil && q.ProjectID.IsZero()) {
		return out, ErrInvalid
	}

	loc, err := Zone(q.Zone)
	if err != nil {
		return out, err
	}

	const layout = "2006-01-02"

	from, err := time.Parse(layout, q.From)
	if err != nil || from.Format(layout) != q.From {
		return out, ErrInvalid
	}

	until, err := time.Parse(layout, q.Until)
	if err != nil ||
		until.Format(layout) != q.Until ||
		!until.After(from) {
		return out, ErrInvalid
	}

	today, err := time.Parse(layout, now.In(loc).Format(layout))
	if err != nil ||
		from.After(today) ||
		until.After(today.AddDate(0, 0, 1)) ||
		until.After(from.AddDate(0, 0, AnalyticsMaxDays)) {
		return out, ErrInvalid
	}

	if q.ProjectID != nil {
		project := *q.ProjectID
		q.ProjectID = &project
	}

	out = AnalyticsSnapshot{
		Query: q,
		AsOf:  time.UnixMilli(now.UnixMilli()).UTC(),
		Days:  []AnalyticsDay{},
		Tasks: []TaskExecutionEvidence{},
	}

	for date := from; date.Before(until); date = date.AddDate(0, 0, 1) {
		label := date.Format(layout)
		next := date.AddDate(0, 0, 1).Format(layout)

		start, e1 := time.ParseInLocation(layout, label, loc)
		end, e2 := time.ParseInLocation(layout, next, loc)

		// Reject skipped or normalized midnight boundaries rather than
		// silently attributing activity to the wrong civil date.
		if e1 != nil || e2 != nil ||
			start.Format("2006-01-02 15:04:05") != label+" 00:00:00" ||
			end.Format("2006-01-02 15:04:05") != next+" 00:00:00" ||
			!ValidTime(start) ||
			!ValidTime(end) ||
			!end.After(start) {
			return AnalyticsSnapshot{}, ErrInvalid
		}

		out.Days = append(out.Days, AnalyticsDay{
			Date:  label,
			Start: start.UTC(),
			End:   end.UTC(),
		})
	}

	return out, nil
}
