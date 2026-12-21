// Package analytics implements deterministic, read-only execution guidance.
package analytics

import (
	"fmt"
	"sort"
	"time"

	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const RulesVersion = 1
const GuidanceLimit = 20

type ExecutionWeek struct {
	Monday, From, Until string
	Days                int
	Metrics             execution.ExecutionMetrics
}

type Evidence struct {
	Metric string
	Count  int64
}

type Guidance struct {
	RuleID      string
	Priority    int
	TaskID      *id.UUID
	TaskTitle   string
	Evidence    []Evidence
	Explanation string
	NextAction  string
}

type ExecutionReport struct {
	RulesVersion    int
	Query           execution.AnalyticsQuery
	AsOf            time.Time
	Daily           []execution.AnalyticsDay
	Weekly          []ExecutionWeek
	Total           execution.ExecutionMetrics
	TaskEvidence    []execution.TaskExecutionEvidence
	Guidance        []Guidance
	OmittedGuidance int
	Interpretation  []string
}

func BuildExecutionReport(
	snapshot execution.AnalyticsSnapshot,
) ExecutionReport {
	out := ExecutionReport{
		RulesVersion: RulesVersion,
		Query:        snapshot.Query,
		AsOf:         snapshot.AsOf,
		Daily:        snapshot.Days,
		Weekly:       []ExecutionWeek{},
		TaskEvidence: snapshot.Tasks,
		Guidance:     []Guidance{},
		Interpretation: []string{
			"Observed focus excludes pauses and time after the last confirmed heartbeat.",
			"Confirmed effort uses the latest explicit review and is attributed to session end date; do not add it to observed focus.",
			"Commitments are grouped by their promised end date and current recorded outcome, not resolution date.",
			"Zero recorded activity is not proof of inactivity. A day or week may be partial.",
			"Project filtering uses current task membership, not historical membership.",
			"Guidance is advisory, uses recorded evidence only, and never changes records.",
		},
	}

	const layout = "2006-01-02"

	for _, day := range snapshot.Days {
		out.Total.Add(day.Metrics)

		// Dates were validated by the repository.
		date, _ := time.Parse(layout, day.Date)
		offset := (int(date.Weekday()) + 6) % 7
		monday := date.AddDate(0, 0, -offset).Format(layout)

		n := len(out.Weekly)

		if n == 0 || out.Weekly[n-1].Monday != monday {
			out.Weekly = append(out.Weekly, ExecutionWeek{
				Monday: monday,
				From:   day.Date,
			})
			n++
		}

		week := &out.Weekly[n-1]
		week.Days++
		week.Until = date.AddDate(0, 0, 1).Format(layout)
		week.Metrics.Add(day.Metrics)
	}

	// Rule 1: unresolved commitment evidence.
	if n := out.Total.OverdueOpen; n > 0 {
		out.Guidance = append(out.Guidance, Guidance{
			RuleID:   "execution.overdue_unresolved",
			Priority: 10,
			Evidence: []Evidence{
				{"overdue_open_commitments", n},
			},
			Explanation: fmt.Sprintf(
				"%d due commitment(s) remain unresolved; their outcome is not yet recorded.",
				n,
			),
			NextAction: "Finish or review any linked active focus session; run execution tick to reconcile eligible expired commitments.",
		})
	}

	// Rule 2: missing focus-session evidence.
	if n := out.Total.EndedSessions - out.Total.ReviewedSessions; n > 0 {
		out.Guidance = append(out.Guidance, Guidance{
			RuleID:   "execution.review_gap",
			Priority: 20,
			Evidence: []Evidence{
				{"unreviewed_ended_sessions", n},
			},
			Explanation: fmt.Sprintf(
				"%d ended session(s) have no explicit review; confirmed effort and outcome are unknown.",
				n,
			),
			NextAction: "Review the ended sessions and record actual effort, obstacles, and a concrete next action when known.",
		})
	}

	for _, task := range snapshot.Tasks {
		key := task.TaskID

		// Rule 3: repeated setbacks after the last accountability review.
		if task.SetbacksAfterLastReview >= 2 {
			out.Guidance = append(out.Guidance, Guidance{
				RuleID:    "execution.repeated_setbacks",
				Priority:  30,
				TaskID:    &key,
				TaskTitle: task.Title,
				Evidence: []Evidence{
					{"missed_commitments", task.Missed},
					{"postponed_commitments", task.Postponed},
					{
						"setbacks_after_last_accountability_review",
						task.SetbacksAfterLastReview,
					},
				},
				Explanation: "This task has repeatedly missed or moved commitments since its last accountability review. The cause is not established.",
				NextAction:  "Review remaining work, capacity and constraints; consider reducing scope or renegotiating the plan.",
			})
		}

		// Rule 4: recurring reported obstacles.
		if task.BlockedSessions >= 2 {
			out.Guidance = append(out.Guidance, Guidance{
				RuleID:    "execution.repeated_obstacles",
				Priority:  40,
				TaskID:    &key,
				TaskTitle: task.Title,
				Evidence: []Evidence{
					{"sessions_reviewed_as_blocked", task.BlockedSessions},
				},
				Explanation: "Multiple session reviews reported blocked work on this task. That does not establish that the task is still blocked.",
				NextAction:  "Read the recorded obstacles. If they persist, identify a dependency or a small executable next action.",
			})
		}
	}

	// Lower priority values are shown first.
	// This is action ordering, not a productivity score.
	sort.SliceStable(out.Guidance, func(i, j int) bool {
		a, b := out.Guidance[i], out.Guidance[j]

		if a.Priority != b.Priority {
			return a.Priority < b.Priority
		}

		if a.TaskID != nil && b.TaskID != nil {
			return a.TaskID.String() < b.TaskID.String()
		}

		return a.RuleID < b.RuleID
	})

	if len(out.Guidance) > GuidanceLimit {
		out.OmittedGuidance = len(out.Guidance) - GuidanceLimit
		out.Guidance = out.Guidance[:GuidanceLimit]
	}

	return out
}
