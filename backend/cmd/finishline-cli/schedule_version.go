package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func printScheduleVersionHelp(w io.Writer) {
	fmt.Fprintln(w, "FINISHLINE Schedule Version Commands")
	fmt.Fprintln(w, "  schedule-version create PROJECT_ID --date YYYY-MM-DD --zone IANA_ZONE --plan-from RFC3339 --plan-to RFC3339")
	fmt.Fprintln(w, "  schedule-version show PROJECT_ID --date YYYY-MM-DD --zone IANA_ZONE --version N")
	fmt.Fprintln(w, "  schedule-version latest PROJECT_ID --date YYYY-MM-DD --zone IANA_ZONE")
	fmt.Fprintln(w, "  schedule-version list PROJECT_ID --date YYYY-MM-DD --zone IANA_ZONE [--before-version N] [--limit N]")
	fmt.Fprintln(w, "  schedule-version compare PROJECT_ID --date YYYY-MM-DD --zone IANA_ZONE --baseline N --target N")
	fmt.Fprintln(w, "Create options: --focus-max N --buffer-before N --break-after N")
	fmt.Fprintln(w, "Show, latest and compare support --json for detailed historical data.")
	fmt.Fprintln(w, "Saved versions are historical previews, not approved commitments.")
}

func executeScheduleVersion(
	args []string,
	options cliOptions,
	stdout, stderr io.Writer,
) error {
	if len(args) == 0 ||
		isScheduleVersionHelp(args[0]) ||
		(len(args) == 2 && isScheduleVersionHelp(args[1])) {
		printScheduleVersionHelp(stdout)
		return nil
	}

	command := args[0]

	switch command {
	case "create", "show", "latest", "list", "compare":
	default:
		return fmt.Errorf(
			"unknown schedule-version command %q",
			command,
		)
	}

	if len(args) < 2 {
		return errors.New(
			"schedule-version requires PROJECT_ID; use schedule-version help",
		)
	}

	projectID, err := id.Parse(args[1])
	if err != nil {
		return fmt.Errorf(
			"invalid Project ID: %w",
			err,
		)
	}

	fs := flag.NewFlagSet(
		"schedule-version "+command,
		flag.ContinueOnError,
	)

	fs.SetOutput(stderr)

	fs.Usage = func() {
		printScheduleVersionHelp(stdout)
	}

	key := scheduling.SchedulePlanKey{
		ProjectID: projectID,
	}

	fs.StringVar(
		&key.PlanDate,
		"date",
		"",
		"Local calendar date",
	)

	fs.StringVar(
		&key.TimeZone,
		"zone",
		"",
		"IANA time zone",
	)

	var from, to string
	var focus scheduling.FocusPolicy
	var version, before, baseline, target int64
	var limit int
	var jsonOutput bool

	switch command {
	case "create":
		fs.StringVar(&from, "plan-from", "", "Planning horizon start (RFC3339)")
		fs.StringVar(&to, "plan-to", "", "Planning horizon end (RFC3339)")
		fs.IntVar(&focus.MaxFocusMinutes, "focus-max", 0, "Maximum uninterrupted Task minutes")
		fs.IntVar(&focus.BufferBeforeMinutes, "buffer-before", 0, "Preparation minutes")
		fs.IntVar(&focus.BreakAfterMinutes, "break-after", 0, "Recovery minutes")

	case "show":
		fs.Int64Var(&version, "version", 0, "Exact historical version")
		fs.BoolVar(&jsonOutput, "json", false, "Detailed historical JSON")

	case "latest":
		fs.BoolVar(&jsonOutput, "json", false, "Detailed historical JSON")

	case "list":
		fs.Int64Var(&before, "before-version", 0, "Return versions strictly below this cursor")
		fs.IntVar(&limit, "limit", 50, "Maximum versions to return")

	case "compare":
		fs.Int64Var(&baseline, "baseline", 0, "Baseline version")
		fs.Int64Var(&target, "target", 0, "Target version")
		fs.BoolVar(&jsonOutput, "json", false, "Detailed comparison JSON")
	}

	if err := fs.Parse(args[2:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"unexpected schedule-version arguments",
		)
	}

	if err := key.Validate(); err != nil {
		return fmt.Errorf(
			"valid PROJECT_ID, --date and --zone required: %w",
			err,
		)
	}

	var previewOptions app.SlotPreviewOptions

	switch command {
	case "create":
		start, err := time.Parse(
			time.RFC3339,
			from,
		)
		if err != nil {
			return fmt.Errorf(
				"invalid --plan-from: %w",
				err,
			)
		}

		end, err := time.Parse(
			time.RFC3339,
			to,
		)
		if err != nil || !end.After(start) {
			return errors.New(
				"--plan-to must be an RFC3339 timestamp after --plan-from",
			)
		}

		loc, err := time.LoadLocation(key.TimeZone)
		if err != nil {
			return err
		}

		if start.In(loc).Format("2006-01-02") != key.PlanDate ||
			end.Add(-time.Nanosecond).In(loc).Format("2006-01-02") != key.PlanDate {
			return fmt.Errorf(
				"%w: horizon must lie within --date in --zone",
				scheduling.ErrInvalidScheduleSnapshot,
			)
		}

		if err := focus.Validate(); err != nil {
			return err
		}

		previewOptions = app.SlotPreviewOptions{
			Horizon: scheduling.Interval{
				Start: start,
				End:   end,
			},
			TimeZone: key.TimeZone,
			Focus:    focus,
		}

	case "show":
		if version < 1 {
			return scheduling.ErrInvalidScheduleVersion
		}

	case "list":
		if before < 0 ||
			limit < 1 ||
			limit > scheduling.MaxScheduleVersionPageSize {
			return scheduling.ErrInvalidScheduleVersionPage
		}

	case "compare":
		if baseline < 1 || target < 1 {
			return scheduling.ErrInvalidScheduleVersion
		}
	}

	return withApplication(
		options,
		func(ctx context.Context, a *app.Application) error {
			switch command {
			case "create":
				v, err := a.CreateProjectScheduleVersion(
					ctx,
					key,
					previewOptions,
				)
				if err != nil {
					return err
				}

				return printSavedScheduleVersion(
					stdout,
					v,
					false,
				)

			case "show":
				v, err := a.GetProjectScheduleVersion(
					ctx,
					key,
					version,
				)
				if err != nil {
					return err
				}

				return printSavedScheduleVersion(
					stdout,
					v,
					jsonOutput,
				)

			case "latest":
				v, err := a.LatestProjectScheduleVersion(
					ctx,
					key,
				)
				if err != nil {
					return err
				}

				return printSavedScheduleVersion(
					stdout,
					v,
					jsonOutput,
				)

			case "list":
				values, err := a.ListProjectScheduleVersions(
					ctx,
					key,
					before,
					limit,
				)
				if err != nil {
					return err
				}

				return printScheduleVersionHistory(
					stdout,
					key,
					values,
					limit,
				)

			case "compare":
				c, err := a.CompareProjectScheduleVersions(
					ctx,
					key,
					baseline,
					target,
				)
				if err != nil {
					return err
				}

				if jsonOutput {
					return writeScheduleVersionJSON(
						stdout,
						c,
					)
				}

				return printScheduleVersionComparison(
					stdout,
					c,
				)

			default:
				return errors.New(
					"unsupported schedule-version command",
				)
			}
		},
	)
}

func isScheduleVersionHelp(value string) bool {
	return value == "help" ||
		value == "-h" ||
		value == "--help"
}

func writeScheduleVersionJSON(
	w io.Writer,
	value any,
) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")

	return encoder.Encode(value)
}

func printSavedScheduleVersion(
	w io.Writer,
	v scheduling.SchedulePlanVersion,
	jsonOutput bool,
) error {
	s, err := v.Snapshot()
	if err != nil {
		return err
	}

	key := v.Key()

	if jsonOutput {
		return writeScheduleVersionJSON(
			w,
			struct {
				Key            scheduling.SchedulePlanKey  `json:"key"`
				Version        int64                       `json:"version"`
				CreatedAt      time.Time                   `json:"created_at"`
				SnapshotFormat int                         `json:"snapshot_format"`
				Snapshot       scheduling.ScheduleSnapshot `json:"snapshot"`
			}{
				key,
				v.Version(),
				v.CreatedAt(),
				v.SnapshotFormat(),
				s,
			},
		)
	}

	loc, err := time.LoadLocation(key.TimeZone)
	if err != nil {
		return err
	}

	var out strings.Builder

	fmt.Fprintf(
		&out,
		"Schedule version: %d\nPlan date: %s\nTimezone: %s\nCreated at: %s\nGraph revision: %d\nSnapshot format: %d\nHistorical preview; not an approved commitment.\n\n",
		v.Version(),
		key.PlanDate,
		key.TimeZone,
		v.CreatedAt().Format(time.RFC3339Nano),
		s.GraphRevision,
		v.SnapshotFormat(),
	)

	if err := printSlotPreview(
		&out,
		&app.ProjectSlotPreview{
			ProjectID:     key.ProjectID,
			GraphRevision: s.GraphRevision,
			Decisions:     s.Decisions,
			Feasibility:   s.Feasibility,
		},
		loc,
	); err != nil {
		return err
	}

	_, err = io.WriteString(
		w,
		out.String(),
	)

	return err
}

func printScheduleVersionHistory(
	w io.Writer,
	key scheduling.SchedulePlanKey,
	values []scheduling.SchedulePlanVersion,
	limit int,
) error {
	var out strings.Builder

	fmt.Fprintf(
		&out,
		"Schedule history: %s | %s | %s\n",
		key.ProjectID,
		key.PlanDate,
		key.TimeZone,
	)

	if len(values) == 0 {
		out.WriteString(
			"No saved schedule versions.\n",
		)
	}

	for _, v := range values {
		s, err := v.Snapshot()
		if err != nil {
			return err
		}

		fmt.Fprintf(
			&out,
			"Version %d | %s | graph revision %d | %d scheduled | %d unscheduled\n",
			v.Version(),
			v.CreatedAt().Format(time.RFC3339Nano),
			s.GraphRevision,
			s.Feasibility.Scheduled,
			s.Feasibility.Unscheduled,
		)
	}

	if len(values) > 0 && len(values) == limit {
		fmt.Fprintf(
			&out,
			"To check for older versions: --before-version %d\n",
			values[len(values)-1].Version(),
		)
	}

	_, err := io.WriteString(
		w,
		out.String(),
	)

	return err
}

func printScheduleVersionComparison(
	w io.Writer,
	c scheduling.ScheduleComparison,
) error {
	var out strings.Builder

	fmt.Fprintf(
		&out,
		"Schedule comparison: version %d -> version %d\nProject: %s | %s | %s\n",
		c.BaselineVersion,
		c.TargetVersion,
		c.Key.ProjectID,
		c.Key.PlanDate,
		c.Key.TimeZone,
	)

	out.WriteString(
		"Historical comparison; not an approval or a live freshness check.\n",
	)

	var inputs []string

	for _, x := range []struct {
		name    string
		changed bool
	}{
		{"graph revision", c.Inputs.GraphRevision},
		{"algorithm", c.Inputs.Algorithm},
		{"priority policy", c.Inputs.Priority},
		{"horizon", c.Inputs.Horizon},
		{"focus policy", c.Inputs.Focus},
		{"working capacity", c.Inputs.Working},
		{"free capacity", c.Inputs.Free},
	} {
		if x.changed {
			inputs = append(
				inputs,
				x.name,
			)
		}
	}

	if len(inputs) == 0 {
		out.WriteString(
			"Planning input changes: none recorded\n",
		)
	} else {
		fmt.Fprintf(
			&out,
			"Planning input changes: %s\n",
			strings.Join(inputs, ", "),
		)
	}

	out.WriteString(
		"Capacity and feasibility deltas (target minus baseline):\n",
	)

	for _, x := range []struct {
		name  string
		delta time.Duration
	}{
		{"Working", c.Delta.Working},
		{"Calendar busy", c.Delta.CalendarBusy},
		{"Available", c.Delta.Available},
		{"Work", c.Delta.Work},
		{"Preparation", c.Delta.Preparation},
		{"Recovery", c.Delta.Recovery},
		{"Remaining", c.Delta.Remaining},
	} {
		fmt.Fprintf(
			&out,
			"  %s: %s\n",
			x.name,
			previewDuration(x.delta),
		)
	}

	fmt.Fprintf(
		&out,
		"Tasks: scheduled %+d | unscheduled %+d | excluded %+d | zero-duration %+d\n",
		c.Delta.Scheduled,
		c.Delta.Unscheduled,
		c.Delta.Excluded,
		c.Delta.ZeroDuration,
	)

	fmt.Fprintf(
		&out,
		"Changed tasks: %d\n",
		len(c.Tasks),
	)

	loc, err := time.LoadLocation(c.Key.TimeZone)
	if err != nil {
		return err
	}

	for _, change := range c.Tasks {
		record := change.After

		if record == nil {
			record = change.Before
		}

		fmt.Fprintf(
			&out,
			"  %s [%s]\n",
			record.Input.Title,
			change.TaskID,
		)

		for _, kind := range change.Kinds {
			fmt.Fprintf(
				&out,
				"    %s\n",
				kind,
			)
		}

		for _, x := range []struct {
			label string
			r     *scheduling.ScheduleTaskRecord
		}{
			{"Before", change.Before},
			{"After", change.After},
		} {
			if x.r == nil {
				fmt.Fprintf(
					&out,
					"    %s: absent\n",
					x.label,
				)
				continue
			}

			fmt.Fprintf(
				&out,
				"    %s: %s (%s)\n",
				x.label,
				x.r.State,
				x.r.Decision.Reason,
			)

			writePreviewInterval(
				&out,
				loc,
				x.r.Decision.Block,
				x.label+" work",
			)

			if x.r.Finding != nil {
				fmt.Fprintf(
					&out,
					"    %s finding: %s\n",
					x.label,
					x.r.Finding.Detail,
				)
			}
		}

		for _, x := range []struct {
			label string
			delta *time.Duration
		}{
			{"Start delta", change.StartDelta},
			{"Finish delta", change.FinishDelta},
			{"Work duration delta", change.WorkDurationDelta},
		} {
			if x.delta != nil {
				fmt.Fprintf(
					&out,
					"    %s: %s\n",
					x.label,
					previewDuration(*x.delta),
				)
			}
		}
	}

	_, err = io.WriteString(
		w,
		out.String(),
	)

	return err
}
