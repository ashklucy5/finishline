package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"reflect"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/config"
	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const executionHelp = `FINISHLINE local execution
  execution tick
  execution commit --task UUID --task-revision N --start RFC3339 --end RFC3339 --timezone IANA --confirm
      optional saved-plan link: --project UUID --date YYYY-MM-DD --plan-version N
  execution commitments [--task UUID]
  execution commitment --id UUID
  execution resolve --id UUID --revision N --status fulfilled|missed|cancelled --reason TEXT [--remaining N] --confirm
  execution postpone --id UUID --revision N --task-revision N --start RFC3339 --end RFC3339 --timezone IANA --reason TEXT --confirm
  execution focus-start --task UUID --task-revision N [--commitment UUID] [--planned N]
  execution focus --id UUID
  execution sessions [--task UUID]
  execution focus-heartbeat|focus-pause|focus-resume|focus-end|focus-interrupt --id UUID --token UUID --revision N
      Send foreground heartbeats every 30 seconds; refresh revision after each successful call.
  execution focus-review --id UUID --revision CURRENT_REVIEW_VERSION --outcome progressed|blocked|finished_work|abandoned|interrupted --confirmed-ms N [--remaining N] [--obstacles TEXT] [--progress TEXT] [--next TEXT]
  execution reviews --id SESSION_UUID
  execution accountability --task UUID
  execution accountability-review --task UUID [--commitment UUID] --decision continue|reduce_scope|renegotiate|defer|cancel|revise_plan --reason TEXT [--next TEXT]
  execution reminder-add --task UUID --kind custom --due RFC3339 --timezone IANA [--all-subtasks]
      or --kind commitment_before --commitment UUID --offset MINUTES
      optional: --quiet-start MINUTE_OF_DAY --quiet-end MINUTE_OF_DAY --max-retries N --max-escalations N --escalation-minutes N
  execution reminder-rules [--task UUID]
  execution reminder-enable|reminder-disable --id RULE_UUID --revision N
  execution reminders [--task UUID] [--status STATUS]
  execution reminder-get --id UUID
  execution reminder-claim [--through RFC3339] [--limit N]
  execution reminder-registered|reminder-delivered|reminder-retry --id UUID --revision N [--token UUID] [--error TEXT]
  execution reminder-acknowledge|reminder-dismiss|reminder-snooze --id UUID --revision N [--until RFC3339]
  execution effort
  execution insights --from YYYY-MM-DD --until YYYY-MM-DD [--timezone IANA] [--project UUID]
      Until is exclusive; maximum 90 local days.
  execution missed-proposal --id COMMITMENT_UUID --revision N --start RFC3339 --end RFC3339 [--remaining N]
      Stores a proposal only; existing reschedule approval remains separate.
All timestamps are RFC3339 with offset. Results are JSON. No AI calls.
Set FINISHLINE_EXECUTION_TIME_ZONE to your IANA zone for non-objective root date reminders.
Native notification adapters register/cancel by stable reminder UUID; claim does not mean delivery.`

// UUIDs are plain strings in CLI results; preserve timestamps and nulls.
func executionOutput(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}

	if v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		return executionOutput(v.Elem())
	}

	if v.Type() == reflect.TypeOf(id.UUID{}) {
		return v.Interface().(id.UUID).String()
	}

	if v.Type() == reflect.TypeOf(time.Time{}) {
		return v.Interface()
	}

	switch v.Kind() {
	case reflect.Struct:
		m := map[string]any{}

		for i := 0; i < v.NumField(); i++ {
			f := v.Type().Field(i)

			if f.PkgPath == "" {
				m[f.Name] = executionOutput(v.Field(i))
			}
		}

		return m

	case reflect.Slice, reflect.Array:
		a := make([]any, v.Len())

		for i := range a {
			a[i] = executionOutput(v.Index(i))
		}

		return a

	default:
		return v.Interface()
	}
}

func executeExecution(
	args []string,
	options cliOptions,
	stdout, stderr io.Writer,
) (runErr error) {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Fprintln(stdout, executionHelp)
		return nil
	}

	command := args[0]

	if command == "insights" {
		return executeExecutionInsights(
			args[1:], options, stdout, stderr,
		)
	}

	switch command {
	case "tick", "commit", "commitments", "commitment",
		"resolve", "postpone", "focus-start", "focus", "sessions",
		"focus-heartbeat", "focus-pause", "focus-resume",
		"focus-end", "focus-interrupt", "focus-review", "reviews",
		"accountability", "accountability-review",
		"reminder-add", "reminder-rules", "reminder-enable",
		"reminder-disable", "reminders", "reminder-get",
		"reminder-claim", "reminder-registered", "reminder-delivered",
		"reminder-retry", "reminder-acknowledge", "reminder-dismiss",
		"reminder-snooze", "effort", "missed-proposal":
	default:
		return fmt.Errorf("unknown execution command: %s", command)
	}

	f := flag.NewFlagSet("execution "+command, flag.ContinueOnError)
	f.SetOutput(stderr)

	var keyText, taskText, projectText, commitText, tokenText string
	var zone, date, startText, endText, dueText, throughText, untilText string
	var status, reason, kind, outcome, obstacles, progress, next, decision, deliveryError string
	var revision, taskRevision, planVersion, confirmed int64
	var remaining, planned, offset, quietStart, quietEnd int
	var maxRetries, maxEscalations, escalation, limit int
	var confirm, allSubtasks bool

	f.StringVar(&keyText, "id", "", "record UUID")
	f.StringVar(&taskText, "task", "", "canonical Task UUID")
	f.StringVar(&projectText, "project", "", "saved plan project UUID")
	f.StringVar(&commitText, "commitment", "", "commitment UUID")
	f.StringVar(&tokenText, "token", "", "lease token")
	f.StringVar(&zone, "timezone", "", "IANA time zone")
	f.StringVar(&date, "date", "", "saved plan date")
	f.StringVar(&startText, "start", "", "RFC3339 window start")
	f.StringVar(&endText, "end", "", "RFC3339 window end")
	f.StringVar(&dueText, "due", "", "RFC3339 reminder due")
	f.StringVar(&throughText, "through", "", "claim through RFC3339")
	f.StringVar(&untilText, "until", "", "snooze until RFC3339")
	f.StringVar(&status, "status", "", "status")
	f.StringVar(&reason, "reason", "", "explicit reason")
	f.StringVar(&kind, "kind", "custom", "reminder kind")
	f.StringVar(&outcome, "outcome", "", "review outcome")
	f.StringVar(&obstacles, "obstacles", "", "review obstacles")
	f.StringVar(&progress, "progress", "", "progress")
	f.StringVar(&next, "next", "", "next action")
	f.StringVar(&decision, "decision", "", "accountability decision")
	f.StringVar(&deliveryError, "error", "", "local delivery error")
	f.Int64Var(&revision, "revision", 0, "record revision or current review version")
	f.Int64Var(&taskRevision, "task-revision", 0, "canonical Task revision")
	f.Int64Var(&planVersion, "plan-version", 0, "saved plan version")
	f.Int64Var(&confirmed, "confirmed-ms", -1, "explicitly confirmed active milliseconds")
	f.IntVar(&remaining, "remaining", -1, "confirmed remaining minutes")
	f.IntVar(&planned, "planned", -1, "planned minutes")
	f.IntVar(&offset, "offset", -1, "before commitment, minutes")
	f.IntVar(&quietStart, "quiet-start", -1, "local minute of day")
	f.IntVar(&quietEnd, "quiet-end", -1, "local minute of day")
	f.IntVar(&maxRetries, "max-retries", 3, "max retries")
	f.IntVar(&maxEscalations, "max-escalations", 0, "max escalations")
	f.IntVar(&escalation, "escalation-minutes", -1, "escalation delay")
	f.IntVar(&limit, "limit", 100, "maximum records")
	f.BoolVar(&confirm, "confirm", false, "explicit commitment decision")
	f.BoolVar(&allSubtasks, "all-subtasks", false, "create optional rules for current descendants")

	if err := f.Parse(args[1:]); err != nil {
		return err
	}

	if f.NArg() != 0 {
		return execution.ErrInvalid
	}

	if execution.IsOneOf(command, "commit", "resolve", "postpone") && !confirm {
		return errors.New("explicit --confirm required")
	}

	parseID := func(s string) (id.UUID, error) {
		if s == "" {
			return id.UUID{}, nil
		}

		return id.Parse(s)
	}

	key, err := parseID(keyText)
	if err != nil {
		return err
	}

	taskID, err := parseID(taskText)
	if err != nil {
		return err
	}

	project, err := parseID(projectText)
	if err != nil {
		return err
	}

	commit, err := parseID(commitText)
	if err != nil {
		return err
	}

	token, err := parseID(tokenText)
	if err != nil {
		return err
	}

	idPtr := func(v id.UUID) *id.UUID {
		if v.IsZero() {
			return nil
		}
		return &v
	}

	parseTime := func(s string) (time.Time, error) {
		if s == "" {
			return time.Time{}, nil
		}
		return time.Parse(time.RFC3339Nano, s)
	}

	start, err := parseTime(startText)
	if err != nil {
		return err
	}

	end, err := parseTime(endText)
	if err != nil {
		return err
	}

	due, err := parseTime(dueText)
	if err != nil {
		return err
	}

	through, err := parseTime(throughText)
	if err != nil {
		return err
	}

	until, err := parseTime(untilText)
	if err != nil {
		return err
	}

	if through.IsZero() {
		through = time.Now().UTC().Add(time.Second)
	}

	timePtr := func(v time.Time) *time.Time {
		if v.IsZero() {
			return nil
		}
		return &v
	}

	num := func(v int) *int {
		if v == -1 {
			return nil
		}
		return &v
	}

	var plan *execution.PlanRef

	if !project.IsZero() || date != "" || planVersion != 0 {
		if project.IsZero() || date == "" || planVersion < 1 {
			return execution.ErrInvalid
		}

		plan = &execution.PlanRef{
			ProjectID: project,
			Date:      date,
			Zone:      zone,
			Version:   planVersion,
		}
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	a, err := bootstrap.NewWithOptions(ctx, config.Options{
		DataDir:  options.dataDir,
		LogLevel: options.logLevel,
	})
	if err != nil {
		return err
	}

	defer func() {
		runErr = errors.Join(runErr, a.Close())
	}()

	repo, err := a.Execution()
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")

	write := func(v any, e error) error {
		if e != nil {
			return e
		}

		return encoder.Encode(executionOutput(reflect.ValueOf(v)))
	}

	switch command {
	case "tick":
		return write(a.RunExecutionOnce(ctx))

	case "commit":
		return write(repo.CreateCommitment(ctx, execution.CommitCommand{
			TaskID:       taskID,
			TaskRevision: taskRevision,
			Plan:         plan,
			Zone:         zone,
			Start:        start,
			End:          end,
		}))

	case "commitments":
		return write(repo.ListCommitments(ctx, idPtr(taskID), limit))

	case "commitment":
		return write(repo.GetCommitment(ctx, key))

	case "resolve":
		return write(repo.ResolveCommitment(ctx, execution.ResolveCommand{
			ID:               key,
			Revision:         revision,
			Status:           status,
			Reason:           reason,
			RemainingMinutes: num(remaining),
		}))

	case "postpone":
		return write(repo.PostponeCommitment(ctx, execution.PostponeCommand{
			ID:               key,
			Revision:         revision,
			TaskRevision:     taskRevision,
			Zone:             zone,
			Start:            start,
			End:              end,
			Reason:           reason,
			RemainingMinutes: num(remaining),
		}))

	case "focus-start":
		return write(repo.StartFocus(ctx, execution.StartFocusCommand{
			TaskID:         taskID,
			TaskRevision:   taskRevision,
			CommitmentID:   idPtr(commit),
			PlannedMinutes: num(planned),
		}))

	case "focus":
		return write(repo.GetFocus(ctx, key))

	case "sessions":
		return write(repo.ListFocus(ctx, idPtr(taskID), limit))

	case "focus-heartbeat", "focus-pause", "focus-resume",
		"focus-end", "focus-interrupt":

		return write(repo.ChangeFocus(ctx, execution.FocusCommand{
			ID:       key,
			Token:    token,
			Revision: revision,
			Action:   command[len("focus-"):],
		}))

	case "focus-review":
		return write(repo.ReviewFocus(ctx, execution.ReviewCommand{
			SessionID:        key,
			ExpectedVersion:  revision,
			Outcome:          outcome,
			ConfirmedMillis:  confirmed,
			RemainingMinutes: num(remaining),
			Obstacles:        obstacles,
			ProgressNote:     progress,
			NextAction:       next,
		}))

	case "reviews":
		return write(repo.ListReviews(ctx, key))

	case "accountability":
		return write(repo.Accountability(ctx, taskID))

	case "accountability-review":
		return write(repo.AddAccountability(ctx, execution.AccountabilityCommand{
			TaskID:       taskID,
			CommitmentID: idPtr(commit),
			Decision:     decision,
			Reason:       reason,
			NextAction:   next,
		}))

	case "reminder-add":
		return write(repo.AddReminderRules(ctx, execution.ReminderRuleCommand{
			TaskID:            taskID,
			CommitmentID:      idPtr(commit),
			DescendantsOnly:   allSubtasks,
			Kind:              kind,
			Zone:              zone,
			DueAt:             timePtr(due),
			OffsetMinutes:     num(offset),
			QuietStart:        num(quietStart),
			QuietEnd:          num(quietEnd),
			MaxRetries:        maxRetries,
			MaxEscalations:    maxEscalations,
			EscalationMinutes: num(escalation),
		}))

	case "reminder-rules":
		return write(repo.ListRules(ctx, idPtr(taskID), limit))

	case "reminder-enable", "reminder-disable":
		return write(repo.SetRuleEnabled(
			ctx, key, revision, command == "reminder-enable",
		))

	case "reminders":
		return write(repo.ListReminders(ctx, idPtr(taskID), status, limit))

	case "reminder-get":
		return write(repo.GetReminder(ctx, key))

	case "reminder-claim":
		if _, err := a.RunExecutionOnce(ctx); err != nil {
			return err
		}

		return write(repo.ClaimReminders(ctx, through, limit))

	case "reminder-registered", "reminder-delivered", "reminder-retry",
		"reminder-acknowledge", "reminder-dismiss", "reminder-snooze":

		return write(repo.ChangeReminder(ctx, execution.ReminderCommand{
			ID:       key,
			Token:    idPtr(token),
			Revision: revision,
			Action:   command[len("reminder-"):],
			Until:    timePtr(until),
			Error:    deliveryError,
		}))

	case "effort":
		return write(repo.CompletedEffort(ctx))

	case "missed-proposal":
		p, err := a.CreateCommitmentReschedulingProposal(
			ctx,
			key,
			revision,
			num(remaining),
			app.SlotPreviewOptions{
				Horizon: scheduling.Interval{
					Start: start,
					End:   end,
				},
			},
		)
		if err != nil {
			return err
		}

		return encoder.Encode(map[string]any{
			"digest":   p.Digest(),
			"proposal": json.RawMessage(p.JSON()),
		})
	}

	return execution.ErrInvalid
}
