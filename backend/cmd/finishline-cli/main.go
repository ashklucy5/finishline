package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/buildinfo"
	"github.com/ashklucy5/finishline/backend/internal/config"
)

type cliOptions struct {
	dataDir  string
	logLevel string
}

func main() {
	if err := execute(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "FINISHLINE:", err)
		os.Exit(1)
	}
}

func execute(args []string) error {
	return executeWithIO(args, os.Stdout, os.Stderr)
}

func executeWithIO(
	args []string,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}

	var options cliOptions

	root := flag.NewFlagSet("finishline", flag.ContinueOnError)
	root.SetOutput(stderr)

	root.StringVar(
		&options.dataDir,
		"data-dir",
		"",
		"FINISHLINE data directory",
	)
	root.StringVar(
		&options.logLevel,
		"log-level",
		"",
		"Logging level: debug, info, warn or error",
	)

	root.Usage = func() {
		printHelp(stdout)
	}

	if err := root.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	args = root.Args()

	if len(args) == 0 {
		return runApplication(options)
	}

	command := args[0]
	commandArgs := args[1:]

	switch command {
	case "run":
		if len(commandArgs) != 0 {
			return errors.New("run does not accept additional arguments")
		}
		return runApplication(options)

	case "version", "--version":
		if len(commandArgs) != 0 {
			return errors.New("version does not accept additional arguments")
		}
		_, err := fmt.Fprintf(
			stdout,
			"%s %s\n",
			buildinfo.Name,
			buildinfo.Version,
		)
		return err

	case "capture":
		return executeCapture(commandArgs, options, stdout, stderr)

	case "next-action":
		return executeNextAction(commandArgs, options, stdout)

	case "schedule-version":
		return executeScheduleVersion(commandArgs, options, stdout, stderr)

	case "reschedule":
		return executeReschedule(commandArgs, options, stdout, stderr)

	case "project":
		return executeProject(commandArgs, options, stdout, stderr)

	case "life-area":
		return executeLifeArea(commandArgs, options, stdout, stderr)

	case "goal":
		return executeGoal(commandArgs, options, stdout, stderr)

	case "goal-metric":
		return executeGoalMetric(commandArgs, options, stdout, stderr)

	case "goal-project":
		return executeGoalProject(commandArgs, options, stdout, stderr)

	case "milestone":
		return executeMilestone(commandArgs, options, stdout, stderr)

	case "deliverable":
		return executeDeliverable(commandArgs, options, stdout, stderr)

	case "objective-draft":
		return executeObjectiveDraft(commandArgs, options, stdout, stderr)

	case "execution":
		return executeExecution(commandArgs, options, stdout, stderr)

	case "task":
		return executeTask(commandArgs, options, stdout, stderr)

	case "tag":
		return executeTag(commandArgs, options, stdout, stderr)

	case "availability":
		return executeAvailability(commandArgs, options, stdout, stderr)

	case "calendar":
		return executeCalendar(commandArgs, options, stdout, stderr)

	case "recurrence":
		return executeRecurrence(commandArgs, options, stdout, stderr)

	case "knowledge":
		return executeKnowledge(commandArgs, options, stdout, stderr)

	case "history":
		return executeHistory(commandArgs, options, stdout, stderr)
	case "jobs":
		return executeLocalJobs(
			commandArgs,
			options,
			stdout,
			stderr,
		)

	case "search":
		return executeSearch(commandArgs, options, stdout, stderr)

	case "proposal":
		return executeProposal(commandArgs, options, stdout, stderr)

	case "ai-preview":
		return executeAIPreview(commandArgs, stdout, stderr)

	case "ai-provider":
		return executeAIProvider(commandArgs, options, stdout, stderr)

	case "help", "--help", "-h":
		printHelp(stdout)
		return nil

	default:
		return fmt.Errorf(
			"unknown command %q; use help",
			command,
		)
	}
}

func runApplication(options cliOptions) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	application, err := bootstrap.NewWithOptions(
		ctx,
		config.Options{
			DataDir:  options.dataDir,
			LogLevel: options.logLevel,
		},
	)
	if err != nil {
		return fmt.Errorf(
			"bootstrap application: %w",
			err,
		)
	}

	return application.Run(ctx)
}

func withApplication(
	options cliOptions,
	action func(context.Context, *app.Application) error,
) (runErr error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	application, err := bootstrap.NewWithOptions(
		ctx,
		config.Options{
			DataDir:  options.dataDir,
			LogLevel: options.logLevel,
		},
	)
	if err != nil {
		return fmt.Errorf(
			"bootstrap application: %w",
			err,
		)
	}

	defer func() {
		if err := application.Close(); err != nil {
			runErr = errors.Join(
				runErr,
				fmt.Errorf(
					"close application: %w",
					err,
				),
			)
		}
	}()

	return action(ctx, application)
}

func printHelp(output io.Writer) {
	fmt.Fprintln(
		output,
		"FINISHLINE - Personal Execution Intelligence System",
	)
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Usage:")
	fmt.Fprintln(output, "  finishline [global options] run")
	fmt.Fprintln(output, "  finishline [global options] version")
	fmt.Fprintln(output, "  finishline [global options] capture <command>")
	fmt.Fprintln(output, "  finishline [global options] project <command>")
	fmt.Fprintln(output, "  finishline [global options] next-action PROJECT_ID")
	fmt.Fprintln(output, "  finishline [global options] schedule-version <command>")
	fmt.Fprintln(output, "  finishline [global options] reschedule <command>")
	fmt.Fprintln(output, "  finishline [global options] life-area <command>")
	fmt.Fprintln(output, "  finishline [global options] goal <command>")
	fmt.Fprintln(output, "  finishline [global options] goal-metric <command>")
	fmt.Fprintln(output, "  finishline [global options] goal-project <command>")
	fmt.Fprintln(output, "  finishline [global options] milestone <command>")
	fmt.Fprintln(output, "  finishline [global options] deliverable <command>")
	fmt.Fprintln(output, "  finishline [global options] task <command>")
	fmt.Fprintln(output, "  finishline [global options] objective-draft <command>")
	fmt.Fprintln(output, "  finishline [global options] execution <command>")
	fmt.Fprintln(output, "  finishline [global options] tag <command>")
	fmt.Fprintln(output, "  finishline [global options] availability <command>")
	fmt.Fprintln(output, "  finishline [global options] calendar <command>")
	fmt.Fprintln(output, "  finishline [global options] recurrence <command>")
	fmt.Fprintln(output, "  finishline [global options] knowledge <command>")
	fmt.Fprintln(output, "  finishline [global options] history <command>")

	fmt.Fprintln(output, "  finishline [global options] jobs <list|tick>")
	fmt.Fprintln(output, "  finishline [global options] proposal <command>")
	fmt.Fprintln(output, "  finishline ai-preview fixture --provider fixture --action preview|decline|cancel")
	fmt.Fprintln(output, "  finishline [global options] ai-provider <command>")
	fmt.Fprintln(output, "  finishline help")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Global options:")
	fmt.Fprintln(output, "  --data-dir PATH    Application data directory")
	fmt.Fprintln(output, "  --log-level LEVEL  debug, info, warn or error")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Capture commands:")
	fmt.Fprintln(output, "  capture add")
	fmt.Fprintln(output, "  capture list")
	fmt.Fprintln(output, "  capture show ID")
	fmt.Fprintln(output, "  capture process ID")
	fmt.Fprintln(output, "  capture archive ID")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Project commands:")
	fmt.Fprintln(output, "  project create")
	fmt.Fprintln(output, "  project list")
	fmt.Fprintln(output, "  project show ID")
	fmt.Fprintln(output, "  project update ID")
	fmt.Fprintln(output, "  project status ID")
	fmt.Fprintln(output, "  project archive ID")
	fmt.Fprintln(output, "  project restore ID")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Life Area commands:")
	fmt.Fprintln(output, "  life-area create")
	fmt.Fprintln(output, "  life-area list")
	fmt.Fprintln(output, "  life-area show ID")
	fmt.Fprintln(output, "  life-area update ID")
	fmt.Fprintln(output, "  life-area archive ID")
	fmt.Fprintln(output, "  life-area restore ID")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Goal commands:")
	fmt.Fprintln(output, "  goal create")
	fmt.Fprintln(output, "  goal list")
	fmt.Fprintln(output, "  goal show ID")
	fmt.Fprintln(output, "  goal update ID")
	fmt.Fprintln(output, "  goal status ID")
	fmt.Fprintln(output, "  goal archive ID")
	fmt.Fprintln(output, "  goal restore ID")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Goal Metric commands:")
	fmt.Fprintln(output, "  goal-metric create")
	fmt.Fprintln(output, "  goal-metric list")
	fmt.Fprintln(output, "  goal-metric show ID")
	fmt.Fprintln(output, "  goal-metric update ID")
	fmt.Fprintln(output, "  goal-metric measure ID")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Goal-Project association commands:")
	fmt.Fprintln(output, "  goal-project link")
	fmt.Fprintln(output, "  goal-project unlink")
	fmt.Fprintln(output, "  goal-project set-weight")
	fmt.Fprintln(output, "  goal-project list-by-goal")
	fmt.Fprintln(output, "  goal-project list-by-project")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Milestone commands:")
	fmt.Fprintln(output, "  milestone create")
	fmt.Fprintln(output, "  milestone list")
	fmt.Fprintln(output, "  milestone show ID")
	fmt.Fprintln(output, "  milestone update ID")
	fmt.Fprintln(output, "  milestone status ID")
	fmt.Fprintln(output, "  milestone archive ID")
	fmt.Fprintln(output, "  milestone restore ID")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Deliverable commands:")
	fmt.Fprintln(output, "  deliverable create")
	fmt.Fprintln(output, "  deliverable list")
	fmt.Fprintln(output, "  deliverable show ID")
	fmt.Fprintln(output, "  deliverable update ID")
	fmt.Fprintln(output, "  deliverable status ID")
	fmt.Fprintln(output, "  deliverable archive ID")
	fmt.Fprintln(output, "  deliverable restore ID")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Task commands:")
	fmt.Fprintln(output, "  task create")
	fmt.Fprintln(output, "  task list")
	fmt.Fprintln(output, "  task show ID")
	fmt.Fprintln(output, "  task update ID")
	fmt.Fprintln(output, "  task status ID")
	fmt.Fprintln(output, "  task archive ID")
	fmt.Fprintln(output, "  task restore ID")
	fmt.Fprintln(output, "  task relationships ID")
	fmt.Fprintln(output, "  task goal <command>")
	fmt.Fprintln(output, "  task deliverable <command>")
	fmt.Fprintln(output, "  task dependency <command>")
	fmt.Fprintln(output, "  task definition <command>")
	fmt.Fprintln(output, "  task completion <command>")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Availability commands:")
	fmt.Fprintln(output, "  availability create")
	fmt.Fprintln(output, "  availability list")
	fmt.Fprintln(output, "  availability show RULE_ID")
	fmt.Fprintln(output, "  availability update RULE_ID")
	fmt.Fprintln(output, "  availability archive RULE_ID --revision N")
	fmt.Fprintln(output, "  availability restore RULE_ID --revision N")

	fmt.Fprintln(output)
	printCalendarHelp(output)

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Tag commands:")
	fmt.Fprintln(output, "  tag create")
	fmt.Fprintln(output, "  tag list")
	fmt.Fprintln(output, "  tag show ID")
	fmt.Fprintln(output, "  tag link")
	fmt.Fprintln(output, "  tag unlink")
	fmt.Fprintln(output, "  tag list-by-task")
	fmt.Fprintln(output, "  tag list-by-tag")

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Recurrence commands:")
	fmt.Fprintln(output, "  recurrence create")
	fmt.Fprintln(output, "  recurrence list")
	fmt.Fprintln(output, "  recurrence show SERIES_ID")
	fmt.Fprintln(output, "  recurrence pause SERIES_ID --revision N")
	fmt.Fprintln(output, "  recurrence resume SERIES_ID --revision N")
	fmt.Fprintln(output, "  recurrence stop SERIES_ID --revision N")
	fmt.Fprintln(output, "  recurrence generate --series-id ID --revision N")
	fmt.Fprintln(output, "  recurrence occurrences SERIES_ID")

	fmt.Fprintln(output)
	printKnowledgeHelp(output)

	fmt.Fprintln(output)
	printHistoryHelp(output)

	fmt.Fprintln(output)
	printSearchHelp(output)

	fmt.Fprintln(output)
	printProposalHelp(output)

	fmt.Fprintln(output)
	printScheduleVersionHelp(output)

	fmt.Fprintln(output)
	printRescheduleHelp(output)

	fmt.Fprintln(output)
	printAIProviderHelp(output)
}
