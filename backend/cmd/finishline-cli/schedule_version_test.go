package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestScheduleVersionCLIHelp(t *testing.T) {
	for _, args := range [][]string{
		{"help"},
		{"schedule-version"},
		{"schedule-version", "create", "--help"},
	} {
		var out bytes.Buffer

		if err := executeWithIO(
			args,
			&out,
			&out,
		); err != nil {
			t.Fatal(err)
		}

		for _, want := range []string{
			"schedule-version create",
			"schedule-version show",
			"schedule-version latest",
			"schedule-version list",
			"schedule-version compare",
		} {
			if !strings.Contains(out.String(), want) {
				t.Fatalf(
					"missing %q",
					want,
				)
			}
		}
	}
}

func TestScheduleVersionCLIInvalidArguments(t *testing.T) {
	const project = "01a2332e-d810-7294-acfa-92d95cfbb6df"

	common := []string{
		project,
		"--date", "2026-12-14",
		"--zone", "Asia/Tokyo",
	}

	for _, tc := range []struct {
		command string
		args    []string
		want    error
	}{
		{
			"show",
			common,
			scheduling.ErrInvalidScheduleVersion,
		},
		{
			"compare",
			append(
				append([]string{}, common...),
				"--baseline", "1",
			),
			scheduling.ErrInvalidScheduleVersion,
		},
		{
			"list",
			append(
				append([]string{}, common...),
				"--limit", "201",
			),
			scheduling.ErrInvalidScheduleVersionPage,
		},
		{
			"latest",
			[]string{
				project,
				"--date", "2026-02-30",
				"--zone", "UTC",
			},
			scheduling.ErrInvalidSchedulePlanKey,
		},
		{
			"create",
			append(
				append([]string{}, common...),
				"--plan-from", "2026-12-14T09:00:00+09:00",
				"--plan-to", "2026-12-15T10:00:00+09:00",
			),
			scheduling.ErrInvalidScheduleSnapshot,
		},
	} {
		var out bytes.Buffer

		args := append(
			[]string{
				"schedule-version",
				tc.command,
			},
			tc.args...,
		)

		if err := executeWithIO(
			args,
			&out,
			&out,
		); !errors.Is(err, tc.want) {
			t.Fatalf(
				"%v: got %v, want %v",
				args,
				err,
				tc.want,
			)
		}
	}

	for _, args := range [][]string{
		{"schedule-version", "unknown"},
		{"schedule-version", "latest"},
		{"schedule-version", "show", "bad-id"},
		{"schedule-version", "latest", project, "--version", "1"},
	} {
		var out bytes.Buffer

		if err := executeWithIO(
			args,
			&out,
			&out,
		); err == nil {
			t.Fatalf(
				"accepted %v",
				args,
			)
		}
	}
}

func TestScheduleVersionCLIOutput(t *testing.T) {
	project, err := id.Parse(
		"01a2332e-d810-7294-acfa-92d95cfbb6df",
	)
	if err != nil {
		t.Fatal(err)
	}

	key := scheduling.SchedulePlanKey{
		ProjectID: project,
		PlanDate:  "2026-12-14",
		TimeZone:  "UTC",
	}

	start := time.Date(
		2026,
		12,
		14,
		9,
		0,
		0,
		0,
		time.UTC,
	)

	s := scheduling.ScheduleSnapshot{
		ProjectID:        project,
		GraphRevision:    1,
		AlgorithmVersion: scheduling.ScheduleAlgorithmVersion,
		PriorityVersion:  scheduling.PriorityPolicyVersion,

		Horizon: scheduling.Interval{
			Start: start,
			End:   start.Add(time.Hour),
		},
	}

	first, err := scheduling.NewSchedulePlanVersion(
		key,
		1,
		start,
		s,
	)
	if err != nil {
		t.Fatal(err)
	}

	s.GraphRevision = 2

	second, err := scheduling.NewSchedulePlanVersion(
		key,
		2,
		start,
		s,
	)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer

	if err := printSavedScheduleVersion(
		&out,
		first,
		true,
	); err != nil {
		t.Fatal(err)
	}

	var decoded struct {
		Version  int64                       `json:"version"`
		Snapshot scheduling.ScheduleSnapshot `json:"snapshot"`
	}

	if err := json.Unmarshal(
		out.Bytes(),
		&decoded,
	); err != nil ||
		decoded.Version != 1 ||
		decoded.Snapshot.GraphRevision != 1 {
		t.Fatal(
			"invalid historical JSON",
			err,
		)
	}

	out.Reset()

	if err := printScheduleVersionHistory(
		&out,
		key,
		[]scheduling.SchedulePlanVersion{
			second,
			first,
		},
		2,
	); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(
		out.String(),
		"--before-version 1",
	) ||
		strings.Index(out.String(), "Version 2") >=
			strings.Index(out.String(), "Version 1") {
		t.Fatal(out.String())
	}

	c, err := scheduling.CompareScheduleVersions(
		first,
		second,
	)
	if err != nil {
		t.Fatal(err)
	}

	out.Reset()

	if err := printScheduleVersionComparison(
		&out,
		c,
	); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"version 1 -> version 2",
		"graph revision",
		"Changed tasks: 0",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
}
