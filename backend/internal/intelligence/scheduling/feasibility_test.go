package scheduling

import (
	"context"
	"strings"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
)

func TestFeasibilityReplaysReservationsAndExplainsFragmentation(t *testing.T) {
	a := priorityTestTask(t, 1, task.TaskPriority1)
	b := priorityTestTask(t, 2, task.TaskPriority2)
	work := []SlotTask{
		{Candidate: PriorityCandidate{Task: a}, Estimate: slotRequest(t, 20).Estimate},
		{Candidate: PriorityCandidate{Task: b}, Estimate: slotRequest(t, 25).Estimate},
	}
	h := slotWindow(9, 0, 10, 10)
	free := []Interval{slotWindow(9, 0, 9, 45), slotWindow(9, 55, 10, 10)}
	policy := FocusPolicy{BufferBeforeMinutes: 5, BreakAfterMinutes: 5}
	rows, err := PlanSlotsWithPolicy(context.Background(), h, free, work, nil, policy)
	if err != nil {
		t.Fatal(err)
	}
	r, err := BuildFeasibilityReport([]Interval{h}, free, work, nil, rows, policy)
	if err != nil {
		t.Fatal(err)
	}
	if r.Working != 70*time.Minute || r.CalendarBusy != 10*time.Minute ||
		r.Available != 60*time.Minute || r.Work != 20*time.Minute ||
		r.Preparation != 5*time.Minute || r.Recovery != 5*time.Minute ||
		r.Remaining != 30*time.Minute || r.Scheduled != 1 || r.Unscheduled != 1 {
		t.Fatalf("unexpected capacity accounting: %+v", r)
	}
	if len(r.Findings) != 1 || r.Findings[0].TaskID != b.ID() ||
		!strings.Contains(r.Findings[0].Detail, "15m0s") ||
		!strings.Contains(r.Findings[0].Suggestion, "Split") {
		t.Fatalf("missing fragmentation explanation: %+v", r.Findings)
	}
}

func TestFeasibilityDistinguishesNoWorkingWindowAndCalendarConflict(t *testing.T) {
	a := priorityTestTask(t, 1, task.TaskPriority2)
	work := []SlotTask{{Candidate: PriorityCandidate{Task: a}, Estimate: slotRequest(t, 20).Estimate}}
	row := SlotDecision{TaskID: a.ID(), Title: a.Title(), Reason: string(PlacementNoCapacity)}
	for _, tc := range []struct {
		working []Interval
		want    string
	}{
		{nil, "No working window"},
		{[]Interval{slotWindow(9, 0, 10, 0)}, "Calendar blocks occupy all"},
	} {
		r, err := BuildFeasibilityReport(tc.working, nil, work, nil, []SlotDecision{row}, FocusPolicy{})
		if err != nil || len(r.Findings) != 1 || !strings.Contains(r.Findings[0].Detail, tc.want) {
			t.Fatalf("report %+v, error %v; want %q", r, err, tc.want)
		}
	}
}

func TestFeasibilityNamesBlockedPredecessor(t *testing.T) {
	pre := priorityTestTask(t, 1, task.TaskPriority1)
	post := priorityTestTask(t, 2, task.TaskPriority2)
	work := []SlotTask{
		{Candidate: PriorityCandidate{Task: pre}},
		{Candidate: PriorityCandidate{Task: post}, Estimate: slotRequest(t, 10).Estimate},
	}
	edge, err := task.NewTaskDependency(pre.ID(), post.ID(), task.DependencyFinishToStart, 0)
	if err != nil {
		t.Fatal(err)
	}
	edges := []task.TaskDependency{*edge}
	h := slotWindow(9, 0, 10, 0)
	rows, err := PlanSlots(context.Background(), h, []Interval{h}, work, edges)
	if err != nil {
		t.Fatal(err)
	}
	r, err := BuildFeasibilityReport([]Interval{h}, []Interval{h}, work, edges, rows, FocusPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	if r.Unscheduled != 2 || len(r.Findings) != 2 ||
		r.Findings[0].Reason != string(PlacementMissingEstimate) ||
		!strings.Contains(r.Findings[1].Detail, pre.ID().String()) {
		t.Fatalf("unexpected dependency evidence: %+v", r.Findings)
	}
}

func TestFeasibilityRejectsDoubleReservation(t *testing.T) {
	a := priorityTestTask(t, 1, task.TaskPriority1)
	b := priorityTestTask(t, 2, task.TaskPriority2)
	work := []SlotTask{{Candidate: PriorityCandidate{Task: a}}, {Candidate: PriorityCandidate{Task: b}}}
	h := slotWindow(9, 0, 10, 0)
	block := slotWindow(9, 0, 9, 20)
	rows := []SlotDecision{
		{TaskID: a.ID(), Reason: string(PlacementScheduled), Block: &block},
		{TaskID: b.ID(), Reason: string(PlacementScheduled), Block: &block},
	}
	if _, err := BuildFeasibilityReport([]Interval{h}, []Interval{h}, work, nil, rows, FocusPolicy{}); err == nil {
		t.Fatal("accepted overlapping reservations")
	}
}
