package scheduling

import (
	"errors"
	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	"strings"
	"testing"
	"time"
)

func versionFixture(t *testing.T) (SchedulePlanKey, ScheduleSnapshot) {
	t.Helper()
	key := SchedulePlanKey{ProjectID: id.UUID{1}, PlanDate: "2026-12-09", TimeZone: "Asia/Tokyo"}
	start := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	at := func(n int) time.Time { return start.Add(time.Duration(n) * time.Minute) }
	window := func(a, b int) Interval { return Interval{Start: at(a), End: at(b)} }
	work, prep, rest := window(5, 35), window(0, 5), window(35, 45)
	deadline := at(60)
	estimate, err := task.NewLikelyDurationEstimate(30)
	if err != nil {
		t.Fatal(err)
	}
	return key, ScheduleSnapshot{
		ProjectID: key.ProjectID, GraphRevision: 3, AlgorithmVersion: ScheduleAlgorithmVersion, PriorityVersion: PriorityPolicyVersion,
		Horizon: window(0, 120), Focus: FocusPolicy{MaxFocusMinutes: 60, BufferBeforeMinutes: 5, BreakAfterMinutes: 10}, Working: []Interval{window(0, 120)}, Free: []Interval{window(0, 90)},
		Tasks:       []ScheduleTaskInput{{TaskID: id.UUID{2}, Revision: 1, Title: "Draft", Estimate: estimate, Deadline: &task.Deadline{Kind: task.DeadlineHard, DueAt: &deadline}, EffectiveDeadline: &deadline}, {TaskID: id.UUID{3}, Revision: 2, Title: "Review"}},
		Decisions:   []SlotDecision{{TaskID: id.UUID{2}, Title: "Draft", Reason: string(PlacementScheduled), Block: &work, Preparation: &prep, Recovery: &rest}, {TaskID: id.UUID{3}, Title: "Review", Reason: string(PlacementMissingEstimate)}},
		Feasibility: FeasibilityReport{Working: 120 * time.Minute, Available: 90 * time.Minute, CalendarBusy: 30 * time.Minute, Work: 30 * time.Minute, Preparation: 5 * time.Minute, Recovery: 10 * time.Minute, Remaining: 45 * time.Minute, Scheduled: 1, Unscheduled: 1, Findings: []FeasibilityFinding{{TaskID: id.UUID{3}, Title: "Review", Reason: string(PlacementMissingEstimate), Detail: "Missing estimate", Suggestion: "Enter duration"}}},
	}
}

func TestScheduleVersionRoundTripAndIsolation(t *testing.T) {
	key, input := versionFixture(t)
	created := time.Date(2026, 12, 9, 1, 0, 0, 123456789, time.UTC)
	v, err := NewSchedulePlanVersion(key, 1, created, input)
	if err != nil {
		t.Fatal(err)
	}
	if v.Key() != key || v.Version() != 1 || v.SnapshotFormat() != 1 || !v.CreatedAt().Equal(created.Truncate(time.Millisecond)) {
		t.Fatal("wrong metadata")
	}
	input.Decisions[0].Block.Start = time.Time{}
	*input.Tasks[0].Estimate.LikelyMinutes = 99
	input.Feasibility.Findings[0].Title = "changed"
	s, err := v.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if s.Decisions[0].Block.Start.IsZero() || *s.Tasks[0].Estimate.LikelyMinutes != 30 || s.Feasibility.Findings[0].Title != "Review" {
		t.Fatal("input mutation leaked")
	}
	s.Decisions[0].Block.Start = time.Time{}
	other, err := v.Snapshot()
	if err != nil || other.Decisions[0].Block.Start.IsZero() {
		t.Fatal("output mutation leaked", err)
	}
	restored, err := RestoreSchedulePlanVersion(key, 1, v.CreatedAt(), v.SnapshotFormat(), v.SnapshotJSON())
	if err != nil || restored.SnapshotJSON() != v.SnapshotJSON() {
		t.Fatal("restore failed", err)
	}
}

func TestScheduleVersionRejectsInvalidMetadata(t *testing.T) {
	key, s := versionFixture(t)
	for _, bad := range []SchedulePlanKey{{PlanDate: key.PlanDate, TimeZone: key.TimeZone}, {ProjectID: key.ProjectID, PlanDate: "2026-02-30", TimeZone: key.TimeZone}, {ProjectID: key.ProjectID, PlanDate: key.PlanDate, TimeZone: "Local"}, {ProjectID: key.ProjectID, PlanDate: key.PlanDate, TimeZone: "No/Such_Zone"}} {
		if err := bad.Validate(); !errors.Is(err, ErrInvalidSchedulePlanKey) {
			t.Fatalf("accepted bad key %+v: %v", bad, err)
		}
	}
	if _, err := NewSchedulePlanVersion(key, 0, time.Now(), s); !errors.Is(err, ErrInvalidScheduleVersion) {
		t.Fatal(err)
	}
	if _, err := NewSchedulePlanVersion(key, 1, time.Time{}, s); !errors.Is(err, ErrInvalidScheduleVersion) {
		t.Fatal(err)
	}
	v, err := NewSchedulePlanVersion(key, 1, time.Now(), s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreSchedulePlanVersion(key, 1, time.Now(), 2, v.SnapshotJSON()); !errors.Is(err, ErrUnsupportedScheduleFormat) {
		t.Fatal(err)
	}
	for _, raw := range []string{"", "null", "{}", v.SnapshotJSON() + "{}", strings.Replace(v.SnapshotJSON(), "\"graph_revision\"", "\"unknown_field\"", 1)} {
		if _, err := RestoreSchedulePlanVersion(key, 1, time.Now(), 1, raw); !errors.Is(err, ErrInvalidScheduleSnapshot) {
			t.Fatalf("accepted invalid snapshot: %v", err)
		}
	}
}

func TestScheduleSnapshotRejectsInconsistentInputs(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*ScheduleSnapshot)
	}{
		{"wrong project", func(s *ScheduleSnapshot) { s.ProjectID = id.UUID{9} }},
		{"zero graph revision", func(s *ScheduleSnapshot) { s.GraphRevision = 0 }},
		{"missing task", func(s *ScheduleSnapshot) { s.Tasks = s.Tasks[:1] }},
		{"duplicate task", func(s *ScheduleSnapshot) { s.Tasks[1] = s.Tasks[0] }},
		{"duplicate decision", func(s *ScheduleSnapshot) { s.Decisions[1] = s.Decisions[0] }},
		{"title mismatch", func(s *ScheduleSnapshot) { s.Decisions[0].Title = "other" }},
		{"missing reason", func(s *ScheduleSnapshot) { s.Decisions[1].Reason = "" }},
		{"invalid focus", func(s *ScheduleSnapshot) { s.Focus.MaxFocusMinutes = -1 }},
		{"missing preparation", func(s *ScheduleSnapshot) { s.Decisions[0].Preparation = nil }},
		{"wrong estimate", func(s *ScheduleSnapshot) { *s.Tasks[0].Estimate.LikelyMinutes = 5 }},
		{"late placement", func(s *ScheduleSnapshot) {
			d := s.Decisions[0].Block.Start
			s.Tasks[0].Deadline.DueAt = &d
			s.Tasks[0].EffectiveDeadline = &d
		}},
		{"outside free capacity", func(s *ScheduleSnapshot) { s.Free[0].End = s.Free[0].Start.Add(40 * time.Minute) }},
		{"free outside working", func(s *ScheduleSnapshot) { s.Free[0].End = s.Horizon.End.Add(time.Hour) }},
		{"wrong totals", func(s *ScheduleSnapshot) { s.Feasibility.Remaining++ }},
		{"missing finding", func(s *ScheduleSnapshot) { s.Feasibility.Findings = nil }},
		{"wrong finding", func(s *ScheduleSnapshot) { s.Feasibility.Findings[0].TaskID = id.UUID{9} }},
		{"cross local date", func(s *ScheduleSnapshot) { s.Horizon.End = s.Horizon.Start.Add(24 * time.Hour) }},
		{"overlap", func(s *ScheduleSnapshot) {
			s.Tasks[1] = s.Tasks[0]
			s.Tasks[1].TaskID = id.UUID{3}
			s.Decisions[1] = s.Decisions[0]
			s.Decisions[1].TaskID = id.UUID{3}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			key, s := versionFixture(t)
			c.change(&s)
			if err := s.Validate(key); !errors.Is(err, ErrInvalidScheduleSnapshot) {
				t.Fatalf("expected invalid snapshot, got %v", err)
			}
		})
	}
}

func TestScheduleSnapshotDailyDSTAndEmptyPlan(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		month      time.Month
		day, hours int
	}{{time.March, 8, 23}, {time.November, 1, 25}} {
		start := time.Date(2026, c.month, c.day, 0, 0, 0, 0, loc)
		end := start.AddDate(0, 0, 1)
		if end.Sub(start) != time.Duration(c.hours)*time.Hour {
			t.Fatal("wrong fixture duration")
		}
		key := SchedulePlanKey{ProjectID: id.UUID{1}, PlanDate: start.Format("2006-01-02"), TimeZone: loc.String()}
		s := ScheduleSnapshot{ProjectID: key.ProjectID, GraphRevision: 1, AlgorithmVersion: ScheduleAlgorithmVersion, PriorityVersion: PriorityPolicyVersion, Horizon: Interval{Start: start, End: end}}
		if _, err := NewSchedulePlanVersion(key, 1, start, s); err != nil {
			t.Fatal(err)
		}
		s.Horizon.End = end.Add(time.Nanosecond)
		if err := s.Validate(key); !errors.Is(err, ErrInvalidScheduleSnapshot) {
			t.Fatal("accepted next day", err)
		}
	}
}
