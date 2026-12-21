package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

const scheduleRestartChildEnv = "FINISHLINE_TEST_SCHEDULE_RESTART_CHILD"

// TestScheduleVersionRestartChild runs one CLI invocation
// in a fresh process.
//
// A normal go test invocation never executes the child branch.
func TestScheduleVersionRestartChild(t *testing.T) {
	if os.Getenv(scheduleRestartChildEnv) != "1" {
		return
	}

	for i, arg := range os.Args {
		if arg == "--" {
			if err := executeWithIO(
				os.Args[i+1:],
				os.Stdout,
				os.Stderr,
			); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}

			os.Exit(0)
		}
	}

	t.Fatal("missing child CLI arguments")
}

func runScheduleRestartCLI(
	t *testing.T,
	dir string,
	args ...string,
) string {
	t.Helper()

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		45*time.Second,
	)
	defer cancel()

	full := []string{
		"-test.run=^TestScheduleVersionRestartChild$",
		"--",
		"--data-dir",
		dir,
		"--log-level",
		"error",
	}

	full = append(full, args...)

	cmd := exec.CommandContext(
		ctx,
		executable,
		full...,
	)

	cmd.Env = append(
		os.Environ(),
		scheduleRestartChildEnv+"=1",
	)

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	output, err := cmd.Output()
	if err != nil {
		t.Fatalf(
			"child CLI failed: %v\nargs: %v\nstdout: %s\nstderr: %s",
			err,
			args,
			output,
			stderr.String(),
		)
	}

	return string(output)
}

func TestScheduleVersionWindowsRestartAndDeadlineImpact(
	t *testing.T,
) {
	// Every subprocess uses this isolated encrypted database.
	// The user's real FINISHLINE database is never accessed.
	dir := filepath.Join(
		t.TempDir(),
		"schedule-restart",
	)

	run := func(args ...string) string {
		t.Helper()

		return runScheduleRestartCLI(
			t,
			dir,
			args...,
		)
	}

	// --------------------------------------------------------
	// Create the project and its initial task.
	// --------------------------------------------------------

	projectID := extractCLIValue(
		t,
		run(
			"project",
			"create",
			"--title", "Deadline regression",
		),
		"ID:",
	)

	created := run(
		"task",
		"create",
		"--project-id", projectID,
		"--title", "Submit report",
		"--estimate-minutes", "20",
		"--deadline-kind", "hard",
		"--due-at", "2026-12-14T09:30:00+09:00",
	)

	taskID := extractCLIValue(
		t,
		created,
		"ID:",
	)

	revision := extractCLIValue(
		t,
		created,
		"Revision:",
	)

	run(
		"availability",
		"create",
		"--weekday", "mon",
		"--start-time", "09:00",
		"--end-time", "11:00",
		"--time-zone", "Asia/Tokyo",
		"--effective-from", "2026-12-07",
	)

	// --------------------------------------------------------
	// Schedule version command helpers.
	// --------------------------------------------------------

	version := func(
		command string,
		extra ...string,
	) string {
		t.Helper()

		args := []string{
			"schedule-version",
			command,
			projectID,
			"--date", "2026-12-14",
			"--zone", "Asia/Tokyo",
		}

		return run(
			append(args, extra...)...,
		)
	}

	horizon := []string{
		"--plan-from", "2026-12-14T09:00:00+09:00",
		"--plan-to", "2026-12-14T11:00:00+09:00",
	}

	type savedVersion struct {
		Version  int64                       `json:"version"`
		Snapshot scheduling.ScheduleSnapshot `json:"snapshot"`
	}

	decode := func(raw string) savedVersion {
		t.Helper()

		var value savedVersion

		if err := json.Unmarshal(
			[]byte(raw),
			&value,
		); err != nil {
			t.Fatalf(
				"invalid schedule JSON: %v\n%s",
				err,
				raw,
			)
		}

		if len(value.Snapshot.Tasks) != 1 ||
			len(value.Snapshot.Decisions) != 1 {
			t.Fatalf(
				"unexpected task records: %+v",
				value,
			)
		}

		return value
	}

	// --------------------------------------------------------
	// Version 1: the original deadline is feasible.
	// --------------------------------------------------------

	version(
		"create",
		horizon...,
	)

	original := version(
		"show",
		"--version", "1",
		"--json",
	)

	a := decode(original)

	if a.Version != 1 ||
		a.Snapshot.Feasibility.Scheduled != 1 ||
		a.Snapshot.Decisions[0].Block == nil ||
		a.Snapshot.Tasks[0].EffectiveDeadline == nil {
		t.Fatal(
			"baseline must have a scheduled task with a deadline",
		)
	}

	// --------------------------------------------------------
	// Tighten the hard deadline.
	//
	// Available time remains unchanged, but the 20-minute
	// task can no longer finish before the 09:10 deadline.
	// --------------------------------------------------------

	run(
		"task",
		"update",
		taskID,
		"--revision", revision,
		"--deadline-kind", "hard",
		"--due-at", "2026-12-14T09:10:00+09:00",
	)

	taskBefore := run(
		"task",
		"show",
		taskID,
	)

	// --------------------------------------------------------
	// Version 2: the revised deadline is infeasible.
	// --------------------------------------------------------

	version(
		"create",
		horizon...,
	)

	latest := version(
		"latest",
		"--json",
	)

	b := decode(latest)

	if b.Version != 2 ||
		b.Snapshot.Feasibility.Scheduled != 0 ||
		b.Snapshot.Feasibility.Unscheduled != 1 ||
		b.Snapshot.Decisions[0].Block != nil ||
		b.Snapshot.Decisions[0].Reason !=
			string(scheduling.PlacementDeadline) {
		t.Fatalf(
			"tight deadline was not explained: %+v",
			b,
		)
	}

	if b.Snapshot.Tasks[0].EffectiveDeadline == nil ||
		a.Snapshot.Tasks[0].EffectiveDeadline.Sub(
			*b.Snapshot.Tasks[0].EffectiveDeadline,
		) != 20*time.Minute {
		t.Fatal(
			"effective deadline change was not preserved",
		)
	}

	// --------------------------------------------------------
	// Historical integrity across process restarts.
	// --------------------------------------------------------

	if got := version(
		"show",
		"--version", "1",
		"--json",
	); got != original {
		t.Fatal(
			"historical version changed after restart and task edit",
		)
	}

	// --------------------------------------------------------
	// Validate the actual deadline impact through the CLI.
	// --------------------------------------------------------

	var comparison scheduling.ScheduleComparison

	raw := version(
		"compare",
		"--baseline", "1",
		"--target", "2",
		"--json",
	)

	if err := json.Unmarshal(
		[]byte(raw),
		&comparison,
	); err != nil {
		t.Fatalf(
			"invalid comparison JSON: %v\n%s",
			err,
			raw,
		)
	}

	if len(comparison.Tasks) != 1 ||
		comparison.Counts[scheduling.ChangeNewlyUnscheduled] != 1 ||
		comparison.Counts[scheduling.ChangeDeadline] != 1 ||
		comparison.Counts[scheduling.ChangeEffectiveDeadline] != 1 ||
		comparison.Delta.Scheduled != -1 ||
		comparison.Delta.Unscheduled != 1 ||
		comparison.Delta.Work != -20*time.Minute ||
		comparison.Delta.Available != 0 {
		t.Fatalf(
			"wrong deadline impact: %+v",
			comparison,
		)
	}

	// --------------------------------------------------------
	// Saving and comparing previews must not mutate live tasks.
	// --------------------------------------------------------

	if got := run(
		"task",
		"show",
		taskID,
	); got != taskBefore {
		t.Fatal(
			"schedule creation or reads mutated the live task",
		)
	}

	// --------------------------------------------------------
	// Reads and comparisons must not create or modify versions.
	// --------------------------------------------------------

	if got := version(
		"latest",
		"--json",
	); got != latest {
		t.Fatal(
			"historical read or comparison changed latest version",
		)
	}

	if got := version("list"); strings.Count(
		got,
		" | graph revision ",
	) != 2 {
		t.Fatalf(
			"expected exactly two historical versions:\n%s",
			got,
		)
	}

	// --------------------------------------------------------
	// Schedule history must remain isolated by local date.
	// --------------------------------------------------------

	if got := run(
		"schedule-version",
		"list",
		projectID,
		"--date", "2026-12-15",
		"--zone", "Asia/Tokyo",
	); !strings.Contains(
		got,
		"No saved schedule versions.",
	) {
		t.Fatalf(
			"history leaked across dates: %s",
			got,
		)
	}
}
