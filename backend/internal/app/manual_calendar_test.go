package app

import (
	"context"
	"errors"
	"testing"
	"time"

	d "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	execsqlite "github.com/ashklucy5/finishline/backend/internal/features/execution/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestManualCalendarScheduling(t *testing.T) {
	ctx := context.Background()

	_, db, now := durableFixture(t)

	repo, err := execsqlite.NewRepository(
		db.Writer(),
		db.Reader(),
		executionTestClock{now},
	)
	if err != nil {
		t.Fatal(err)
	}

	exec := func(query string, args ...any) {
		t.Helper()

		if _, err := db.Writer().ExecContext(
			ctx,
			query,
			args...,
		); err != nil {
			t.Fatal(err)
		}
	}

	area := id.UUID{101}

	exec(
		`INSERT INTO life_areas(
			id,
			name,
			created_at_ms,
			updated_at_ms
		) VALUES(?,?,?,?)`,
		area.Bytes(),
		"Manual calendar tests",
		now.UnixMilli(),
		now.UnixMilli(),
	)

	makeTask := func(value byte, title string) id.UUID {
		t.Helper()

		key := id.UUID{value}

		exec(
			`INSERT INTO tasks(
				id,
				life_area_id,
				title,
				deadline_kind,
				due_at_ms,
				created_at_ms,
				updated_at_ms
			) VALUES(?,?,?,?,?,?,?)`,
			key.Bytes(),
			area.Bytes(),
			title,
			"hard",
			now.AddDate(1, 0, 0).UnixMilli(),
			now.UnixMilli(),
			now.UnixMilli(),
		)

		return key
	}

	taskA := makeTask(102, "Calendar A")
	taskB := makeTask(103, "Calendar B")
	taskC := makeTask(104, "Calendar C")
	taskD := makeTask(105, "Calendar D")
	taskE := makeTask(106, "Calendar E")
	taskF := makeTask(107, "Calendar F")

	start := now.Add(2 * time.Hour)
	end := start.Add(3 * time.Hour)

	command := func(
		key id.UUID,
		from time.Time,
		until time.Time,
	) d.CommitCommand {
		return d.CommitCommand{
			TaskID:       key,
			TaskRevision: 1,
			Zone:         "UTC",
			Start:        from,
			End:          until,
		}
	}

	first, err := repo.CreateCalendarCommitment(
		ctx,
		command(taskA, start, end),
	)
	if err != nil {
		t.Fatalf("first commitment: %v", err)
	}

	second, err := repo.CreateCalendarCommitment(
		ctx,
		command(taskB, start, end),
	)
	if err != nil {
		t.Fatalf("parallel commitment: %v", err)
	}

	if first.ID == second.ID {
		t.Fatal("parallel commitments must have different identities")
	}

	t.Log("IDENTICAL_WINDOWS_DIFFERENT_TASKS=PASS")

	_, err = repo.CreateCalendarCommitment(
		ctx,
		command(
			taskC,
			start.Add(30*time.Minute),
			start.Add(90*time.Minute),
		),
	)
	if err != nil {
		t.Fatalf("nested commitment: %v", err)
	}

	t.Log("NESTED_COMMITMENT=PASS")

	_, err = repo.CreateCalendarCommitment(
		ctx,
		command(taskA, start, end),
	)
	if !errors.Is(err, d.ErrConflict) {
		t.Fatalf("duplicate task must conflict: %v", err)
	}

	t.Log("DUPLICATE_TASK_REJECTED=PASS")

	_, err = repo.CreateCalendarCommitment(
		ctx,
		command(
			taskA,
			end,
			end.Add(time.Hour),
		),
	)
	if err != nil {
		t.Fatalf("adjacent commitment: %v", err)
	}

	t.Log("ADJACENT_WINDOWS_ALLOWED=PASS")

	longEnd := start.AddDate(0, 0, 45)

	longTask, err := repo.CreateCalendarCommitment(
		ctx,
		command(taskD, start, longEnd),
	)
	if err != nil {
		t.Fatalf("45-day commitment: %v", err)
	}

	if longTask.End.UnixMilli() != longEnd.UnixMilli() {
		t.Fatal("long commitment end changed")
	}

	t.Log("FORTY_FIVE_DAY_COMMITMENT=PASS")

	middle := start.AddDate(0, 0, 20)

	entries, err := repo.ActiveCommitments(
		ctx,
		middle,
		middle.Add(12*time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	found := false

	for _, entry := range entries {
		if entry.ID == longTask.ID {
			found = true
			break
		}
	}

	if !found {
		t.Fatal("multi-day commitment missing from middle of range")
	}

	t.Log("MULTI_DAY_RANGE_QUERY=PASS")

	_, err = repo.CreateCalendarCommitment(
		ctx,
		command(
			taskE,
			middle,
			middle.Add(time.Hour),
		),
	)
	if err != nil {
		t.Fatalf("task inside long commitment: %v", err)
	}

	t.Log("TASK_INSIDE_LONG_COMMITMENT=PASS")

	_, err = repo.CreateCommitment(
		ctx,
		command(taskF, start, end),
	)
	if !errors.Is(err, d.ErrConflict) {
		t.Fatalf("strict overlap protection lost: %v", err)
	}

	t.Log("STRICT_SCHEDULING_PRESERVED=PASS")

	_, err = repo.CreateCommitment(
		ctx,
		command(taskF, start, longEnd),
	)
	if !errors.Is(err, d.ErrInvalid) {
		t.Fatalf("strict duration validation lost: %v", err)
	}

	t.Log("STRICT_DURATION_LIMIT_PRESERVED=PASS")

	stale := command(taskF, start, end)
	stale.TaskRevision = 99

	_, err = repo.CreateCalendarCommitment(
		ctx,
		stale,
	)
	if !errors.Is(err, d.ErrStale) {
		t.Fatalf("stale task revision: %v", err)
	}

	t.Log("STALE_REVISION_REJECTED=PASS")

	invalid := []d.CommitCommand{
		command(taskF, end, start),
		command(taskF, start, start),
		command(
			taskF,
			now.Add(-2*time.Hour),
			now.Add(-time.Hour),
		),
	}

	badZone := command(taskF, start, end)
	badZone.Zone = "Invalid/CalendarZone"

	invalid = append(invalid, badZone)

	for index, cmd := range invalid {
		_, err := repo.CreateCalendarCommitment(ctx, cmd)

		if !errors.Is(err, d.ErrInvalid) {
			t.Fatalf(
				"invalid window %d accepted: %v",
				index,
				err,
			)
		}
	}

	t.Log("INVALID_WINDOWS_REJECTED=PASS")

	minute := now.Truncate(time.Minute)

	_, err = repo.CreateCalendarCommitment(
		ctx,
		command(
			taskF,
			minute,
			minute.Add(time.Hour),
		),
	)
	if err != nil {
		t.Fatalf("current minute: %v", err)
	}

	t.Log("CURRENT_MINUTE_ALLOWED=PASS")

	protectedStart := start.AddDate(0, 0, 50)
	protectedEnd := protectedStart.Add(time.Hour)
	protectedID := id.UUID{108}

	exec(
		`INSERT INTO calendar_blocks(
			id,
			title,
			block_type,
			source,
			start_at_ms,
			end_at_ms,
			time_zone,
			created_at_ms,
			updated_at_ms
		) VALUES(?,?,?,?,?,?,?,?,?)`,
		protectedID.Bytes(),
		"Protected period",
		"protected_time",
		"manual",
		protectedStart.UnixMilli(),
		protectedEnd.UnixMilli(),
		"UTC",
		now.UnixMilli(),
		now.UnixMilli(),
	)

	_, err = repo.CreateCalendarCommitment(
		ctx,
		command(
			taskB,
			protectedStart,
			protectedEnd,
		),
	)
	if !errors.Is(err, d.ErrConflict) {
		t.Fatalf("protected calendar period lost: %v", err)
	}

	t.Log("PROTECTED_TIME_PRESERVED=PASS")

	_, err = repo.PostponeCalendarCommitment(
		ctx,
		d.PostponeCommand{
			ID:           second.ID,
			Revision:     second.Revision,
			TaskRevision: 1,
			Zone:         "UTC",
			Start:        protectedStart,
			End:          protectedEnd,
			Reason:       "Check failed replacement",
		},
	)
	if !errors.Is(err, d.ErrConflict) {
		t.Fatalf("protected postponement: %v", err)
	}

	original, err := repo.GetCommitment(
		ctx,
		second.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if original.Status != "committed" ||
		original.Revision != second.Revision {
		t.Fatal("failed postponement changed original commitment")
	}

	t.Log("FAILED_POSTPONEMENT_ROLLBACK=PASS")

	moved, err := repo.PostponeCalendarCommitment(
		ctx,
		d.PostponeCommand{
			ID:           second.ID,
			Revision:     second.Revision,
			TaskRevision: 1,
			Zone:         "UTC",
			Start:        start.Add(time.Hour),
			End:          end.Add(time.Hour),
			Reason:       "Move into overlapping calendar time",
		},
	)
	if err != nil {
		t.Fatalf("parallel postponement: %v", err)
	}

	if moved.Supersedes == nil ||
		*moved.Supersedes != second.ID {
		t.Fatal("postponement history missing")
	}

	original, err = repo.GetCommitment(
		ctx,
		second.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if original.Status != "postponed" {
		t.Fatalf(
			"unexpected previous status: %s",
			original.Status,
		)
	}

	t.Log("PARALLEL_POSTPONEMENT=PASS")
	t.Log("COMMITMENT_HISTORY_PRESERVED=PASS")
	t.Log("MANUAL_CALENDAR_SCHEDULING=PASS")
}
