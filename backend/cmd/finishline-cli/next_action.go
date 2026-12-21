package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const nextActionUsage = "next-action PROJECT_ID"

func executeNextAction(args []string, options cliOptions, stdout io.Writer) error {
	if len(args) == 1 {
		switch args[0] {
		case "help", "-h", "--help":
			_, err := fmt.Fprintln(stdout, "Usage: "+nextActionUsage+
				"\nPreview slots: "+nextActionUsage+
				" --plan-from RFC3339 --plan-to RFC3339 --zone IANA_ZONE"+
				"\nOptional minute settings: --focus-max N --buffer-before N --break-after N"+
				"\nSchedule previews include a capacity and feasibility report.")
			return err
		}
	}
	if len(args) == 0 || (len(args) > 1 && !strings.HasPrefix(args[1], "--")) {
		return fmt.Errorf("usage: %s", nextActionUsage)
	}
	projectID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid Project ID: %w", err)
	}
	if projectID.IsZero() {
		return errors.New("Project ID must be nonzero")
	}
	if len(args) == 1 {
		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			result, err := application.SuggestProjectNextAction(ctx, projectID, app.NextActionOptions{})
			if err != nil {
				return fmt.Errorf("suggest next action for Project %s: %w", projectID, err)
			}
			return printNextAction(stdout, result)
		})
	}

	fs := flag.NewFlagSet("next-action slot preview", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	from := fs.String("plan-from", "", "Planning horizon start")
	to := fs.String("plan-to", "", "Planning horizon end")
	zone := fs.String("zone", "", "Planning and display time zone")
	var focus scheduling.FocusPolicy
	fs.IntVar(&focus.MaxFocusMinutes, "focus-max", 0, "Maximum uninterrupted Task minutes")
	fs.IntVar(&focus.BufferBeforeMinutes, "buffer-before", 0, "Preparation minutes before each work block")
	fs.IntVar(&focus.BreakAfterMinutes, "break-after", 0, "Recovery minutes after each work block")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 || *from == "" || *to == "" || *zone == "" || *zone == "Local" {
		return errors.New("slot preview requires --plan-from, --plan-to, and an explicit --zone")
	}
	if err := focus.Validate(); err != nil {
		return err
	}
	start, err := time.Parse(time.RFC3339, *from)
	if err != nil {
		return fmt.Errorf("invalid --plan-from: %w", err)
	}
	end, err := time.Parse(time.RFC3339, *to)
	if err != nil || !end.After(start) {
		return errors.New("--plan-to must be an RFC3339 timestamp after --plan-from")
	}
	loc, err := time.LoadLocation(*zone)
	if err != nil {
		return fmt.Errorf("invalid --zone: %w", err)
	}
	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		preview, err := application.PreviewProjectSlots(ctx, projectID, app.SlotPreviewOptions{
			Horizon: scheduling.Interval{Start: start, End: end}, TimeZone: *zone, Focus: focus,
		})
		if err != nil {
			return err
		}
		return printSlotPreview(stdout, preview, loc)
	})
}

func printSlotPreview(w io.Writer, preview *app.ProjectSlotPreview, loc *time.Location) error {
	var out strings.Builder
	fmt.Fprintf(&out, "Draft schedule for Project %s (%s)\n", preview.ProjectID, loc)
	rows := append([]scheduling.SlotDecision(nil), preview.Decisions...)
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i].Block, rows[j].Block
		if a == nil {
			return false
		}
		return b == nil || a.Start.Before(b.Start)
	})
	if len(rows) == 0 {
		out.WriteString("No Tasks are available to evaluate in this Project.\n")
	}

	findings := make(map[id.UUID]scheduling.FeasibilityFinding, len(preview.Feasibility.Findings))
	for _, f := range preview.Feasibility.Findings {
		findings[f.TaskID] = f
	}
	for _, row := range rows {
		if row.Block == nil {
			fmt.Fprintf(&out, "  %s [%s]: %s\n", row.Title, row.TaskID,
				strings.ReplaceAll(row.Reason, "_", " "))
			if f, ok := findings[row.TaskID]; ok {
				fmt.Fprintf(&out, "    Why: %s\n", f.Detail)
				if f.Suggestion != "" {
					fmt.Fprintf(&out, "    Option: %s\n", f.Suggestion)
				}
			}
			continue
		}
		writePreviewInterval(&out, loc, row.Preparation, "Preparation for "+row.Title)
		writePreviewInterval(&out, loc, row.Block, fmt.Sprintf("%s [%s]", row.Title, row.TaskID))
		writePreviewInterval(&out, loc, row.Recovery, "Recovery after "+row.Title)
	}

	r := preview.Feasibility
	status := "All eligible work scheduled"
	switch {
	case r.Unscheduled > 0:
		status = "Work remains unscheduled"
	case r.Scheduled == 0 && r.ZeroDuration == 0:
		status = "No eligible work"
	}
	fmt.Fprintf(&out, "\nFeasibility: %s\n", status)
	fmt.Fprintf(&out, "Tasks: %d scheduled, %d unscheduled, %d excluded, %d zero-duration\n",
		r.Scheduled, r.Unscheduled, r.Excluded, r.ZeroDuration)
	fmt.Fprintf(&out, "Working time: %s | Calendar blocks: %s | Available: %s\n",
		previewDuration(r.Working), previewDuration(r.CalendarBusy), previewDuration(r.Available))
	fmt.Fprintf(&out, "Work: %s | Preparation: %s | Recovery: %s | Remaining: %s\n",
		previewDuration(r.Work), previewDuration(r.Preparation), previewDuration(r.Recovery),
		previewDuration(r.Remaining))
	_, err := io.WriteString(w, out.String())
	return err
}

func previewDuration(d time.Duration) string {
	if d%time.Minute == 0 {
		return fmt.Sprintf("%d min", d/time.Minute)
	}
	return d.String()
}

func writePreviewInterval(out *strings.Builder, loc *time.Location, block *scheduling.Interval, label string) {
	if block != nil {
		fmt.Fprintf(out, "  %s to %s  %s\n",
			block.Start.In(loc).Format(time.RFC3339), block.End.In(loc).Format(time.RFC3339), label)
	}
}

func printNextAction(output io.Writer, result *app.ProjectNextAction) error {
	if result == nil {
		return errors.New("next-action operation returned no result")
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Project: %s\n", result.ProjectID)
	action := result.Suggestion
	if action == nil {
		if len(result.Excluded) == 0 {
			fmt.Fprintln(&text, "No Tasks are available to evaluate in this Project.")
		} else {
			fmt.Fprintln(&text, "No eligible next action.")
		}
	} else {
		fmt.Fprintf(&text, "\nNext action: %s\n", action.Instruction)
		fmt.Fprintf(&text, "Task ID: %s\n", action.TaskID)
		if tip := action.FirstStep; tip != nil {
			fmt.Fprintf(&text, "Suggested first step: %s\n", tip.Action)
			fmt.Fprintf(&text, "Why this step: %s\n", tip.Why)
		}
		if len(action.Reasons) > 0 {
			fmt.Fprintln(&text, "Why this Task:")
			for _, reason := range action.Reasons {
				fmt.Fprintf(&text, "  - %s\n", reason)
			}
		}
		if action.FinishPending {
			fmt.Fprintln(&text, "A finish dependency is still pending. You can work on this Task before it is ready to finish.")
		}
	}
	if len(result.Excluded) > 0 {
		fmt.Fprintln(&text, "\nExcluded Tasks:")
		for _, item := range result.Excluded {
			reasons := make([]string, 0, len(item.Codes))
			for _, code := range item.Codes {
				reasons = append(reasons, nextActionReasonText(code))
			}
			fmt.Fprintf(&text, "  - %s [%s]: %s\n", item.Title, item.TaskID, strings.Join(reasons, ", "))
		}
	}
	_, err := io.WriteString(output, text.String())
	return err
}

func nextActionReasonText(code string) string {
	switch code {
	case "dependency_start_pending":
		return "waiting for a start prerequisite"
	case "required_requirements_blocked":
		return "a required prerequisite is blocked"
	case "required_requirements_pending":
		return "a required prerequisite is pending"
	case "external_start_prerequisite_unverified":
		return "a start prerequisite outside this Project needs verification"
	case "start_lag_timing_unverified":
		return "the required wait after a predecessor needs verification"
	case "task_on_hold":
		return "on hold"
	case "task_completed":
		return "completed"
	case "task_skipped":
		return "skipped"
	case "task_unavailable":
		return "unavailable"
	case "task_not_ready":
		return "not ready to start"
	default:
		return code
	}
}
