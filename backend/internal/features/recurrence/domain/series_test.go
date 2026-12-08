package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func recurrenceTestID(t *testing.T, at time.Time) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(at)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func recurrenceTestNow() time.Time {
	return time.Date(
		2026, 12, 4, 12, 0, 0, 0, time.UTC,
	)
}

func TestDailySeriesAdvancesAndCompletesAtOccurrenceLimit(t *testing.T) {
	now := recurrenceTestNow()
	seriesID := recurrenceTestID(t, now)
	templateID := recurrenceTestID(t, now.Add(time.Millisecond))
	limit := 3

	series, err := NewRecurrenceSeries(
		seriesID,
		SeriesCreateParams{
			TemplateTaskID: templateID,
			Rule: RecurrenceRule{
				Frequency: RecurrenceDaily,
				Interval:  2,
			},
			Schedule: RecurrenceSchedule{
				StartDate:      "2026-12-04",
				LocalTime:      "09:00",
				TimeZone:       "UTC",
				MaxOccurrences: &limit,
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	wantKeys := []string{
		"2026-12-04T09:00",
		"2026-12-06T09:00",
		"2026-12-08T09:00",
	}

	for i, want := range wantKeys {
		slot, err := series.NextOccurrence()
		if err != nil {
			t.Fatal(err)
		}

		if slot.Key != want || slot.Sequence != i+1 {
			t.Fatalf(
				"slot = %#v, want key %q sequence %d",
				slot,
				want,
				i+1,
			)
		}

		taskID := recurrenceTestID(
			t,
			now.Add(time.Duration(i+2)*time.Millisecond),
		)

		if _, err := series.RecordOccurrence(
			taskID,
			now.Add(time.Duration(i+1)*time.Minute),
		); err != nil {
			t.Fatal(err)
		}
	}

	if series.Status() != SeriesCompleted {
		t.Fatalf("status = %q, want completed", series.Status())
	}

	if series.GeneratedCount() != 3 {
		t.Fatalf("generated count = %d, want 3", series.GeneratedCount())
	}

	if _, err := series.NextOccurrence(); !errors.Is(err, ErrSeriesNotActive) {
		t.Fatalf("NextOccurrence returned %v after completion", err)
	}
}

func TestWeeklySeriesUsesWeekdaySetAndInterval(t *testing.T) {
	now := recurrenceTestNow()
	seriesID := recurrenceTestID(t, now)
	templateID := recurrenceTestID(t, now.Add(time.Millisecond))

	series, err := NewRecurrenceSeries(
		seriesID,
		SeriesCreateParams{
			TemplateTaskID: templateID,
			Rule: RecurrenceRule{
				Frequency: RecurrenceWeekly,
				Interval:  1,
				Weekdays: []time.Weekday{
					time.Monday,
					time.Wednesday,
				},
			},
			Schedule: RecurrenceSchedule{
				StartDate: "2026-12-04",
				LocalTime: "08:30",
				TimeZone:  "UTC",
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"2026-12-07T08:30",
		"2026-12-09T08:30",
		"2026-12-14T08:30",
	}

	for i, key := range want {
		slot, err := series.NextOccurrence()
		if err != nil {
			t.Fatal(err)
		}

		if slot.Key != key {
			t.Fatalf("slot key = %q, want %q", slot.Key, key)
		}

		taskID := recurrenceTestID(
			t,
			now.Add(time.Duration(i+2)*time.Millisecond),
		)

		if _, err := series.RecordOccurrence(
			taskID,
			now.Add(time.Duration(i+1)*time.Minute),
		); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMonthlySeriesSkipsMonthsWithoutRequestedDay(t *testing.T) {
	now := recurrenceTestNow()
	seriesID := recurrenceTestID(t, now)
	templateID := recurrenceTestID(t, now.Add(time.Millisecond))

	series, err := NewRecurrenceSeries(
		seriesID,
		SeriesCreateParams{
			TemplateTaskID: templateID,
			Rule: RecurrenceRule{
				Frequency:  RecurrenceMonthly,
				Interval:   1,
				DayOfMonth: 31,
			},
			Schedule: RecurrenceSchedule{
				StartDate: "2027-01-31",
				LocalTime: "09:00",
				TimeZone:  "UTC",
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	first, err := series.NextOccurrence()
	if err != nil {
		t.Fatal(err)
	}

	if first.Key != "2027-01-31T09:00" {
		t.Fatalf("first key = %q", first.Key)
	}

	taskID := recurrenceTestID(t, now.Add(2*time.Millisecond))

	if _, err := series.RecordOccurrence(
		taskID,
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	next, err := series.NextOccurrence()
	if err != nil {
		t.Fatal(err)
	}

	if next.Key != "2027-03-31T09:00" {
		t.Fatalf("next key = %q, want 2027-03-31T09:00", next.Key)
	}
}

func TestMonthlyIntervalSkipsInvalidTargetMonthAndContinues(t *testing.T) {
	now := recurrenceTestNow()
	seriesID := recurrenceTestID(t, now)
	templateID := recurrenceTestID(t, now.Add(time.Millisecond))

	series, err := NewRecurrenceSeries(
		seriesID,
		SeriesCreateParams{
			TemplateTaskID: templateID,
			Rule: RecurrenceRule{
				Frequency:  RecurrenceMonthly,
				Interval:   3,
				DayOfMonth: 31,
			},
			Schedule: RecurrenceSchedule{
				StartDate: "2027-01-31",
				LocalTime: "09:00",
				TimeZone:  "UTC",
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	first, err := series.NextOccurrence()
	if err != nil {
		t.Fatal(err)
	}

	if first.Key != "2027-01-31T09:00" {
		t.Fatalf("first key = %q", first.Key)
	}

	taskID := recurrenceTestID(t, now.Add(2*time.Millisecond))

	if _, err := series.RecordOccurrence(
		taskID,
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	next, err := series.NextOccurrence()
	if err != nil {
		t.Fatal(err)
	}

	if next.Key != "2027-07-31T09:00" {
		t.Fatalf("next key = %q, want 2027-07-31T09:00", next.Key)
	}
}

func TestScheduleEndDateStopsSeries(t *testing.T) {
	now := recurrenceTestNow()
	seriesID := recurrenceTestID(t, now)
	templateID := recurrenceTestID(t, now.Add(time.Millisecond))
	end := "2026-12-05"

	series, err := NewRecurrenceSeries(
		seriesID,
		SeriesCreateParams{
			TemplateTaskID: templateID,
			Rule: RecurrenceRule{
				Frequency: RecurrenceDaily,
				Interval:  1,
			},
			Schedule: RecurrenceSchedule{
				StartDate: "2026-12-04",
				LocalTime: "09:00",
				TimeZone:  "UTC",
				EndDate:   &end,
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		taskID := recurrenceTestID(
			t,
			now.Add(time.Duration(i+2)*time.Millisecond),
		)

		if _, err := series.RecordOccurrence(
			taskID,
			now.Add(time.Duration(i+1)*time.Minute),
		); err != nil {
			t.Fatal(err)
		}
	}

	if series.Status() != SeriesCompleted {
		t.Fatalf("status = %q, want completed", series.Status())
	}
}

func TestDSTGapMovesToFirstValidLocalMinute(t *testing.T) {
	now := recurrenceTestNow()
	seriesID := recurrenceTestID(t, now)
	templateID := recurrenceTestID(t, now.Add(time.Millisecond))

	series, err := NewRecurrenceSeries(
		seriesID,
		SeriesCreateParams{
			TemplateTaskID: templateID,
			Rule: RecurrenceRule{
				Frequency: RecurrenceDaily,
				Interval:  1,
			},
			Schedule: RecurrenceSchedule{
				StartDate: "2026-03-08",
				LocalTime: "02:30",
				TimeZone:  "America/New_York",
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	slot, err := series.NextOccurrence()
	if err != nil {
		t.Fatal(err)
	}

	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	local := slot.ScheduledAt.In(location)

	if local.Format("15:04") != "03:00" {
		t.Fatalf(
			"resolved local time = %s, want 03:00",
			local.Format("15:04"),
		)
	}

	if slot.Key != "2026-03-08T02:30" {
		t.Fatalf("occurrence key = %q, want intended wall time", slot.Key)
	}
}

func TestDSTAmbiguousTimeChoosesEarlierInstant(t *testing.T) {
	now := recurrenceTestNow()
	seriesID := recurrenceTestID(t, now)
	templateID := recurrenceTestID(t, now.Add(time.Millisecond))

	series, err := NewRecurrenceSeries(
		seriesID,
		SeriesCreateParams{
			TemplateTaskID: templateID,
			Rule: RecurrenceRule{
				Frequency: RecurrenceDaily,
				Interval:  1,
			},
			Schedule: RecurrenceSchedule{
				StartDate: "2026-11-01",
				LocalTime: "01:30",
				TimeZone:  "America/New_York",
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	slot, err := series.NextOccurrence()
	if err != nil {
		t.Fatal(err)
	}

	want := time.Date(2026, 11, 1, 5, 30, 0, 0, time.UTC)

	if !slot.ScheduledAt.Equal(want) {
		t.Fatalf(
			"scheduledAt = %s, want earlier occurrence %s",
			slot.ScheduledAt,
			want,
		)
	}
}

func TestSeriesPauseResumeStopAndSnapshot(t *testing.T) {
	now := recurrenceTestNow()
	seriesID := recurrenceTestID(t, now)
	templateID := recurrenceTestID(t, now.Add(time.Millisecond))

	series, err := NewRecurrenceSeries(
		seriesID,
		SeriesCreateParams{
			TemplateTaskID: templateID,
			Rule: RecurrenceRule{
				Frequency: RecurrenceDaily,
				Interval:  1,
			},
			Schedule: RecurrenceSchedule{
				StartDate: "2026-12-04",
				LocalTime: "09:00",
				TimeZone:  "UTC",
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	before := series.Snapshot()

	if err := series.Pause(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if series.Status() != SeriesPaused {
		t.Fatal("series did not pause")
	}

	if _, err := series.NextOccurrence(); !errors.Is(err, ErrSeriesNotActive) {
		t.Fatalf("paused NextOccurrence returned %v", err)
	}

	restored, err := ReconstituteRecurrenceSeries(series.Snapshot())
	if err != nil {
		t.Fatal(err)
	}

	if restored.NextOccurrenceKey() != series.NextOccurrenceKey() {
		t.Fatal("snapshot round-trip changed next occurrence key")
	}

	if err := restored.Resume(now.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if restored.Status() != SeriesActive {
		t.Fatal("series did not resume")
	}

	if err := restored.Stop(now.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if restored.Status() != SeriesStopped {
		t.Fatal("series did not stop")
	}

	if restored.Snapshot().StoppedAt == nil {
		t.Fatal("stopped timestamp was not recorded")
	}

	if before.Revision != 1 || restored.Revision() != 4 {
		t.Fatalf("revision sequence = %d, want 4", restored.Revision())
	}
}

func TestSeriesSnapshotRoundTripAfterGeneratedOccurrence(t *testing.T) {
	now := recurrenceTestNow()
	seriesID := recurrenceTestID(t, now)
	templateID := recurrenceTestID(t, now.Add(time.Millisecond))
	taskID := recurrenceTestID(t, now.Add(2*time.Millisecond))

	series, err := NewRecurrenceSeries(
		seriesID,
		SeriesCreateParams{
			TemplateTaskID: templateID,
			Rule: RecurrenceRule{
				Frequency: RecurrenceDaily,
				Interval:  1,
			},
			Schedule: RecurrenceSchedule{
				StartDate: "2026-12-04",
				LocalTime: "09:00",
				TimeZone:  "UTC",
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := series.RecordOccurrence(taskID, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	restored, err := ReconstituteRecurrenceSeries(series.Snapshot())
	if err != nil {
		t.Fatalf("reconstitute series after occurrence: %v", err)
	}

	if restored.GeneratedCount() != 1 ||
		restored.LastOccurrenceKey() != "2026-12-04T09:00" {
		t.Fatalf(
			"restored state has count=%d last=%q",
			restored.GeneratedCount(),
			restored.LastOccurrenceKey(),
		)
	}

	next, err := restored.NextOccurrence()
	if err != nil {
		t.Fatal(err)
	}

	if next.Key != "2026-12-05T09:00" {
		t.Fatalf("restored next occurrence = %q", next.Key)
	}
}

func TestReconstituteRejectsTamperedOccurrenceCursor(t *testing.T) {
	now := recurrenceTestNow()
	seriesID := recurrenceTestID(t, now)
	templateID := recurrenceTestID(t, now.Add(time.Millisecond))

	series, err := NewRecurrenceSeries(
		seriesID,
		SeriesCreateParams{
			TemplateTaskID: templateID,
			Rule: RecurrenceRule{
				Frequency: RecurrenceDaily,
				Interval:  1,
			},
			Schedule: RecurrenceSchedule{
				StartDate: "2026-12-04",
				LocalTime: "09:00",
				TimeZone:  "UTC",
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	snapshot := series.Snapshot()
	snapshot.NextOccurrenceKey = "2026-12-04T10:00"

	if _, err := ReconstituteRecurrenceSeries(snapshot); !errors.Is(err, ErrInvalidOccurrenceKey) {
		t.Fatalf(
			"tampered cursor returned %v, want invalid occurrence key",
			err,
		)
	}
}

func TestRecurrenceRuleRejectsInvalidCombinations(t *testing.T) {
	tests := []RecurrenceRule{
		{Frequency: RecurrenceDaily, Interval: 0},
		{Frequency: RecurrenceDaily, Interval: 1, DayOfMonth: 5},
		{Frequency: RecurrenceWeekly, Interval: 1},
		{
			Frequency: RecurrenceWeekly,
			Interval:  1,
			Weekdays:  []time.Weekday{time.Monday, time.Monday},
		},
		{Frequency: RecurrenceMonthly, Interval: 1, DayOfMonth: 32},
		{Frequency: "yearly", Interval: 1},
	}

	for i, rule := range tests {
		if err := rule.Validate(); !errors.Is(err, ErrInvalidRecurrenceRule) {
			t.Errorf(
				"case %d returned %v, want invalid recurrence rule",
				i,
				err,
			)
		}
	}
}
