package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rescheduling"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func printRescheduleHelp(w io.Writer) {
	fmt.Fprintln(w, "Rescheduling commands:")
	fmt.Fprintln(w, "  reschedule propose PROJECT_ID --date DATE --zone IANA_ZONE --task-id ID --remaining-minutes N --observed-at RFC3339 --plan-from RFC3339 --plan-to RFC3339 [--json]")
	fmt.Fprintln(w, "  reschedule show PROPOSAL_ID [--json]")
	fmt.Fprintln(w, "  reschedule approve PROPOSAL_ID --digest SHA256 --strategy STRATEGY --actor LABEL --reason TEXT [--accept-incomplete] [--json]")
	fmt.Fprintln(w, "  strategies: priority-v1, deadline-first-v1, affected-first-v1")
	fmt.Fprintln(w, "A proposal is immutable and unapproved until explicit approval.")
	fmt.Fprintln(w, "Approval appends a schedule version and audit event atomically; Tasks and calendar commitments are not modified.")
}

func executeReschedule(args []string, options cliOptions, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		printRescheduleHelp(stdout)
		return nil
	}
	switch args[0] {
	case "propose":
		return executeReschedulePropose(args[1:], options, stdout, stderr)
	case "show":
		return executeRescheduleShow(args[1:], options, stdout, stderr)
	case "approve":
		return executeRescheduleApprove(args[1:], options, stdout, stderr)
	default:
		return fmt.Errorf("unknown reschedule command %q; use reschedule help", args[0])
	}
}

func executeReschedulePropose(args []string, options cliOptions, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: reschedule propose PROJECT_ID --date DATE --zone ZONE --task-id ID --remaining-minutes N --observed-at RFC3339 --plan-from RFC3339 --plan-to RFC3339")
	}
	projectID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid Project ID: %w", err)
	}

	fs := newRescheduleFlagSet("reschedule propose", stdout, stderr)
	var key scheduling.SchedulePlanKey
	key.ProjectID = projectID
	var taskIDText, observedText, fromText, toText string
	var remaining int64
	var focus scheduling.FocusPolicy
	var jsonOutput bool

	fs.StringVar(&key.PlanDate, "date", "", "Local plan date (YYYY-MM-DD)")
	fs.StringVar(&key.TimeZone, "zone", "", "IANA timezone")
	fs.StringVar(&taskIDText, "task-id", "", "Task with the missed historical block")
	fs.Int64Var(&remaining, "remaining-minutes", 0, "Explicit unfinished work in whole minutes")
	fs.StringVar(&observedText, "observed-at", "", "When missed work was observed (RFC3339)")
	fs.StringVar(&fromText, "plan-from", "", "Future remaining horizon start (RFC3339)")
	fs.StringVar(&toText, "plan-to", "", "Exclusive remaining horizon end (RFC3339)")
	fs.IntVar(&focus.MaxFocusMinutes, "focus-max", 0, "Maximum uninterrupted Task minutes")
	fs.IntVar(&focus.BufferBeforeMinutes, "buffer-before", 0, "Preparation minutes")
	fs.IntVar(&focus.BreakAfterMinutes, "break-after", 0, "Recovery minutes")
	fs.BoolVar(&jsonOutput, "json", false, "Emit JSON")

	if err := parseRescheduleFlags(fs, args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected reschedule propose arguments")
	}
	if err := key.Validate(); err != nil {
		return fmt.Errorf("valid --date and --zone are required: %w", err)
	}
	if taskIDText == "" {
		return errors.New("--task-id is required")
	}
	taskID, err := id.Parse(taskIDText)
	if err != nil {
		return fmt.Errorf("invalid --task-id: %w", err)
	}
	if remaining < 1 ||
		remaining > math.MaxInt64/int64(time.Minute) ||
		remaining > int64(int(^uint(0)>>1)) {
		return errors.New("--remaining-minutes must be a positive whole-minute value within the supported duration range")
	}
	if err := focus.Validate(); err != nil {
		return err
	}

	observedAt, err := time.Parse(time.RFC3339Nano, observedText)
	if err != nil {
		return fmt.Errorf("invalid --observed-at: %w", err)
	}
	from, err := time.Parse(time.RFC3339Nano, fromText)
	if err != nil {
		return fmt.Errorf("invalid --plan-from: %w", err)
	}
	to, err := time.Parse(time.RFC3339Nano, toText)
	if err != nil || !to.After(from) {
		return errors.New("--plan-to must be an RFC3339 timestamp after --plan-from")
	}
	loc, err := time.LoadLocation(key.TimeZone)
	if err != nil {
		return err
	}
	if from.Before(observedAt) ||
		from.In(loc).Format("2006-01-02") != key.PlanDate ||
		to.Add(-time.Nanosecond).In(loc).Format("2006-01-02") != key.PlanDate {
		return fmt.Errorf("%w: remaining horizon must follow the observation and remain within --date in --zone", rescheduling.ErrInvalidReplanInput)
	}

	observation := rescheduling.MissedWork{
		TaskID: taskID, ObservedAt: observedAt.UTC(),
		RemainingWork: time.Duration(remaining) * time.Minute,
	}
	preview := app.SlotPreviewOptions{
		Horizon:  scheduling.Interval{Start: from, End: to},
		TimeZone: key.TimeZone, Focus: focus,
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		proposal, err := application.CreateProjectReschedulingProposal(ctx, key, observation, preview)
		if err != nil {
			return err
		}
		return printRescheduleProposal(stdout, proposal, jsonOutput)
	})
}

func executeRescheduleShow(args []string, options cliOptions, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: reschedule show PROPOSAL_ID [--json]")
	}
	proposalID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid proposal ID: %w", err)
	}
	fs := newRescheduleFlagSet("reschedule show", stdout, stderr)
	jsonOutput := fs.Bool("json", false, "Emit JSON")
	if err := parseRescheduleFlags(fs, args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected reschedule show arguments")
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		proposal, err := application.GetProjectReschedulingProposal(ctx, proposalID)
		if err != nil {
			return err
		}
		return printRescheduleProposal(stdout, proposal, *jsonOutput)
	})
}

func executeRescheduleApprove(args []string, options cliOptions, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: reschedule approve PROPOSAL_ID --digest SHA256 --strategy STRATEGY --actor LABEL --reason TEXT")
	}
	proposalID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid proposal ID: %w", err)
	}
	fs := newRescheduleFlagSet("reschedule approve", stdout, stderr)
	var digest, strategy, actor, reason string
	var acceptIncomplete, jsonOutput bool
	fs.StringVar(&digest, "digest", "", "Exact SHA-256 digest shown during review")
	fs.StringVar(&strategy, "strategy", "", "Selected alternative strategy")
	fs.StringVar(&actor, "actor", "", "Audit actor label")
	fs.StringVar(&reason, "reason", "", "Approval reason")
	fs.BoolVar(&acceptIncomplete, "accept-incomplete", false, "Acknowledge unscheduled or unknown remaining work")
	fs.BoolVar(&jsonOutput, "json", false, "Emit JSON")
	if err := parseRescheduleFlags(fs, args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected reschedule approve arguments")
	}
	if digest == "" || actor == "" || reason == "" {
		return errors.New("--digest, --actor and --reason are required")
	}

	selected := rescheduling.ReplanStrategy(strategy)
	switch selected {
	case rescheduling.StrategyPriority, rescheduling.StrategyDeadlineFirst, rescheduling.StrategyAffectedFirst:
	default:
		return fmt.Errorf("unsupported --strategy %q", strategy)
	}

	command := rescheduling.ApprovalCommand{
		ProposalID: proposalID, ExpectedDigest: digest, Strategy: selected,
		Actor: actor, Reason: reason, AcceptIncomplete: acceptIncomplete,
	}
	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		result, err := application.ApproveProjectReschedulingProposal(ctx, command)
		if err != nil {
			return err
		}
		if jsonOutput {
			return writeRescheduleJSON(stdout, result)
		}
		if result.AlreadyApproved {
			_, err = fmt.Fprintf(stdout, "Proposal was already approved.\nAccepted schedule version: %d\n", result.Version)
		} else {
			_, err = fmt.Fprintf(stdout, "Rescheduling proposal approved successfully.\nAccepted schedule version: %d\nTasks and calendar commitments were not modified.\n", result.Version)
		}
		return err
	})
}

type rescheduleProposalJSON struct {
	ProposalID string                        `json:"proposal_id"`
	Digest     string                        `json:"digest"`
	Document   rescheduling.ProposalDocument `json:"document"`
}

func printRescheduleProposal(w io.Writer, proposal rescheduling.Proposal, jsonOutput bool) error {
	document, err := proposal.Document()
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeRescheduleJSON(w, rescheduleProposalJSON{
			ProposalID: document.ID.String(), Digest: proposal.Digest(), Document: document,
		})
	}

	var out strings.Builder
	fmt.Fprintf(&out, "Rescheduling proposal: %s\nReview digest (SHA-256): %s\nCreated: %s\nProject: %s\nPlan date: %s\nTimezone: %s\nBaseline version: %d\n",
		document.ID, proposal.Digest(), document.CreatedAt.Format(time.RFC3339),
		document.Source.Key.ProjectID, document.Source.Key.PlanDate,
		document.Source.Key.TimeZone, document.Source.LatestVersion)
	fmt.Fprintf(&out, "\nMissed Task: %s\nObserved: %s\nRemaining work: %s\nHistorical block: %s to %s\nAffected dependents: %d\n",
		document.Impact.Observation.TaskID,
		document.Impact.Observation.ObservedAt.Format(time.RFC3339),
		previewDuration(document.Impact.Observation.RemainingWork),
		document.Impact.MissedBlock.Start.Format(time.RFC3339),
		document.Impact.MissedBlock.End.Format(time.RFC3339),
		len(document.Impact.Dependents))

	if document.DeadlineRisk == nil {
		out.WriteString("\nDeadline-risk report unavailable; missing remaining estimates:\n")
		for _, item := range document.MissingRiskEstimates {
			fmt.Fprintf(&out, "  - %s [%s]\n", item.Title, item.TaskID)
		}
	} else {
		out.WriteString("\nDeadline-risk scenario (parallel CPM; not calendar feasibility):\n")
		for _, item := range document.DeadlineRisk.Tasks {
			fmt.Fprintf(&out, "  - %s [%s]: critical=%t, float=%d min, margin=%s\n",
				item.Title, item.TaskID, item.CPM.Critical,
				item.CPM.TotalFloatMinutes, item.Margin.Status)
		}
		for _, item := range document.DeadlineRisk.Milestones {
			fmt.Fprintf(&out, "  - Milestone %s: %s, margin=%s\n",
				item.Title, item.Status, item.Margin.Status)
		}
	}

	out.WriteString("\nAlternatives (none is approved yet):\n")
	for _, candidate := range document.Candidates {
		a := candidate.Alternative
		f := a.Snapshot.Feasibility
		fmt.Fprintf(&out, "\n%s: scheduled=%d unscheduled=%d excluded=%d missed-task-scheduled=%t unknown-estimates=%d review-items=%d\n",
			a.Strategy, f.Scheduled, f.Unscheduled, f.Excluded,
			a.MissedTaskScheduled, a.UnknownRemainingTasks, len(a.Reviews))
		fmt.Fprintf(&out, "  comparison to version %d: scheduled %+d, unscheduled %+d, available %s\n",
			candidate.Comparison.TargetVersion,
			candidate.Comparison.Delta.Scheduled,
			candidate.Comparison.Delta.Unscheduled,
			previewDuration(candidate.Comparison.Delta.Available))
		for _, review := range a.Reviews {
			fmt.Fprintf(&out, "  - Task %s: %s\n", review.TaskID, review.Kind)
		}
	}
	out.WriteString("\nApproval requires the proposal ID, exact digest, strategy, actor and reason.\n")
	out.WriteString("Approval does not edit Tasks, deadlines or calendar commitments.\n")
	_, err = io.WriteString(w, out.String())
	return err
}

func writeRescheduleJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func newRescheduleFlagSet(name string, stdout, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { printRescheduleHelp(stdout) }
	return fs
}

func parseRescheduleFlags(fs *flag.FlagSet, args []string) error {
	return fs.Parse(args)
}
