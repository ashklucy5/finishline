package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeTask(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printTaskHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeTaskCreate(args[1:], options, stdout, stderr)
	case "list":
		return executeTaskList(args[1:], options, stdout, stderr)
	case "show":
		return executeTaskShow(args[1:], options, stdout, stderr)
	case "update":
		return executeTaskUpdate(args[1:], options, stdout, stderr)
	case "status":
		return executeTaskStatus(args[1:], options, stdout, stderr)
	case "archive":
		return executeTaskArchive(args[1:], options, stdout, stderr)
	case "restore":
		return executeTaskRestore(args[1:], options, stdout, stderr)
	case "relationships":
		return executeTaskRelationships(args[1:], options, stdout, stderr)
	case "goal":
		return executeTaskGoal(args[1:], options, stdout, stderr)
	case "deliverable":
		return executeTaskDeliverable(args[1:], options, stdout, stderr)
	case "dependency":
		return executeTaskDependency(args[1:], options, stdout, stderr)
	case "definition":
		return executeTaskDefinition(args[1:], options, stdout, stderr)
	case "completion":
		return executeTaskCompletion(args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printTaskHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown task command %q", args[0])
	}
}

func executeTaskCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task create", stderr)

	title := fs.String("title", "", "Task title (required)")
	description := fs.String("description", "", "Task description")
	typeValue := fs.String("type", string(taskdomain.TaskTypeTask), "task, habit or event")
	priority := fs.Int("priority", int(taskdomain.TaskPriority3), "Priority from 1 to 5")
	projectIDValue := fs.String("project-id", "", "Optional Project UUID")
	lifeAreaIDValue := fs.String("life-area-id", "", "Optional Life Area UUID")
	milestoneIDValue := fs.String("milestone-id", "", "Optional Milestone UUID")
	parentTaskIDValue := fs.String("parent-task-id", "", "Optional parent Task UUID")

	estimateMinutes := fs.Int("estimate-minutes", 0, "Likely duration in minutes (single-point estimate)")
	estimateMin := fs.Int("estimate-min", 0, "Minimum duration in minutes")
	estimateLikely := fs.Int("estimate-likely", 0, "Likely duration in minutes")
	estimateMax := fs.Int("estimate-max", 0, "Maximum duration in minutes")

	deadlineKind := fs.String("deadline-kind", string(taskdomain.DeadlineFlexible), "hard or flexible")
	dueAtValue := fs.String("due-at", "", "Deadline timestamp in RFC3339 format")
	dueDateValue := fs.String("due-date", "", "Date-only deadline in YYYY-MM-DD format")
	flexibleUntilValue := fs.String("flexible-until", "", "Latest flexible date in RFC3339 or YYYY-MM-DD format")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if *title == "" {
		return errors.New("--title is required")
	}

	taskType := taskdomain.TaskType(*typeValue)
	if !taskType.IsValid() {
		return fmt.Errorf("invalid task type %q", *typeValue)
	}
	if *priority < 1 || *priority > 5 {
		return errors.New("--priority must be between 1 and 5")
	}

	projectID, err := parseOptionalTaskID(*projectIDValue, "project")
	if err != nil {
		return err
	}
	lifeAreaID, err := parseOptionalTaskID(*lifeAreaIDValue, "Life Area")
	if err != nil {
		return err
	}
	milestoneID, err := parseOptionalTaskID(*milestoneIDValue, "milestone")
	if err != nil {
		return err
	}
	parentTaskID, err := parseOptionalTaskID(*parentTaskIDValue, "parent Task")
	if err != nil {
		return err
	}

	estimate, err := parseTaskEstimateFlags(
		fs,
		*estimateMinutes,
		*estimateMin,
		*estimateLikely,
		*estimateMax,
		false,
	)
	if err != nil {
		return err
	}

	deadline, err := parseTaskDeadlineFlags(
		fs,
		*deadlineKind,
		*dueAtValue,
		*dueDateValue,
		*flexibleUntilValue,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		task, err := application.Tasks().CreateTask(
			ctx,
			taskmodule.CreateTaskCommand{
				ProjectID:    projectID,
				LifeAreaID:   lifeAreaID,
				MilestoneID:  milestoneID,
				ParentTaskID: parentTaskID,
				Title:        *title,
				Description:  *description,
				Type:         taskType,
				Priority:     taskdomain.TaskPriority(*priority),
				Estimate:     estimate,
				Deadline:     deadline,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Task created successfully."); err != nil {
			return err
		}

		return printTask(stdout, task)
	})
}

func executeTaskList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task list", stderr)

	statusValue := fs.String("status", "", "Filter by Task status")
	typeValue := fs.String("type", "", "Filter by Task type")
	projectIDValue := fs.String("project-id", "", "Filter by Project UUID")
	lifeAreaIDValue := fs.String("life-area-id", "", "Filter by Life Area UUID")
	parentTaskIDValue := fs.String("parent-task-id", "", "Filter by parent Task UUID")
	includeArchived := fs.Bool("include-archived", false, "Include archived Tasks")
	limit := fs.Int("limit", 50, "Maximum number of results (1-200)")
	offset := fs.Int("offset", 0, "Result offset")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	var status *taskdomain.TaskStatus
	if *statusValue != "" {
		value := taskdomain.TaskStatus(*statusValue)
		if !value.IsValid() {
			return fmt.Errorf("invalid Task status %q", *statusValue)
		}
		status = &value
	}

	var taskType *taskdomain.TaskType
	if *typeValue != "" {
		value := taskdomain.TaskType(*typeValue)
		if !value.IsValid() {
			return fmt.Errorf("invalid Task type %q", *typeValue)
		}
		taskType = &value
	}

	projectID, err := parseOptionalTaskID(*projectIDValue, "project")
	if err != nil {
		return err
	}
	lifeAreaID, err := parseOptionalTaskID(*lifeAreaIDValue, "Life Area")
	if err != nil {
		return err
	}
	parentTaskID, err := parseOptionalTaskID(*parentTaskIDValue, "parent Task")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		tasks, err := application.Tasks().ListTasks(
			ctx,
			taskmodule.ListTasksQuery{
				ProjectID:       projectID,
				LifeAreaID:      lifeAreaID,
				ParentTaskID:    parentTaskID,
				Status:          status,
				Type:            taskType,
				IncludeArchived: *includeArchived,
				Limit:           *limit,
				Offset:          *offset,
			},
		)
		if err != nil {
			return err
		}

		return printTasks(stdout, tasks)
	})
}

func executeTaskShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task show", stderr)

	taskID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		task, err := application.Tasks().GetTask(ctx, taskID)
		if err != nil {
			return err
		}

		return printTask(stdout, task)
	})
}

func executeTaskUpdate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task update", stderr)

	revision := fs.Int64("revision", 0, "Expected current revision (required)")
	title := fs.String("title", "", "Updated Task title")
	description := fs.String("description", "", "Updated Task description")
	typeValue := fs.String("type", "", "task, habit or event")
	priority := fs.Int("priority", 0, "Priority from 1 to 5")

	projectIDValue := fs.String("project-id", "", "Set Project UUID")
	clearProject := fs.Bool("clear-project", false, "Remove Project association")
	lifeAreaIDValue := fs.String("life-area-id", "", "Set Life Area UUID")
	clearLifeArea := fs.Bool("clear-life-area", false, "Remove Life Area association")
	milestoneIDValue := fs.String("milestone-id", "", "Set Milestone UUID")
	clearMilestone := fs.Bool("clear-milestone", false, "Remove Milestone association")
	parentTaskIDValue := fs.String("parent-task-id", "", "Set parent Task UUID")
	clearParentTask := fs.Bool("clear-parent-task", false, "Remove parent Task association")

	estimateMinutes := fs.Int("estimate-minutes", 0, "Set likely duration in minutes")
	estimateMin := fs.Int("estimate-min", 0, "Set minimum duration in minutes")
	estimateLikely := fs.Int("estimate-likely", 0, "Set likely duration in minutes")
	estimateMax := fs.Int("estimate-max", 0, "Set maximum duration in minutes")
	clearEstimate := fs.Bool("clear-estimate", false, "Remove duration estimate")

	deadlineKind := fs.String("deadline-kind", "", "hard or flexible")
	dueAtValue := fs.String("due-at", "", "Deadline timestamp in RFC3339 format")
	dueDateValue := fs.String("due-date", "", "Date-only deadline in YYYY-MM-DD format")
	flexibleUntilValue := fs.String("flexible-until", "", "Latest flexible date in RFC3339 or YYYY-MM-DD format")
	clearDeadline := fs.Bool("clear-deadline", false, "Remove deadline")

	taskID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireTaskRevision(fs, *revision); err != nil {
		return err
	}

	command := taskmodule.UpdateTaskCommand{
		TaskID:           taskID,
		ExpectedRevision: *revision,
	}

	if taskFlagWasSet(fs, "title") {
		command.Title = title
	}
	if taskFlagWasSet(fs, "description") {
		command.Description = description
	}
	if taskFlagWasSet(fs, "type") {
		value := taskdomain.TaskType(*typeValue)
		if !value.IsValid() {
			return fmt.Errorf("invalid Task type %q", *typeValue)
		}
		command.Type = &value
	}
	if taskFlagWasSet(fs, "priority") {
		if *priority < 1 || *priority > 5 {
			return errors.New("--priority must be between 1 and 5")
		}
		value := taskdomain.TaskPriority(*priority)
		command.Priority = &value
	}

	command.ProjectID, err = parseOptionalTaskID(*projectIDValue, "project")
	if err != nil {
		return err
	}
	command.ClearProject = *clearProject

	command.LifeAreaID, err = parseOptionalTaskID(*lifeAreaIDValue, "Life Area")
	if err != nil {
		return err
	}
	command.ClearLifeArea = *clearLifeArea

	command.MilestoneID, err = parseOptionalTaskID(*milestoneIDValue, "milestone")
	if err != nil {
		return err
	}
	command.ClearMilestone = *clearMilestone

	command.ParentTaskID, err = parseOptionalTaskID(*parentTaskIDValue, "parent Task")
	if err != nil {
		return err
	}
	command.ClearParentTask = *clearParentTask

	if *clearEstimate &&
		(taskFlagWasSet(fs, "estimate-minutes") ||
			taskFlagWasSet(fs, "estimate-min") ||
			taskFlagWasSet(fs, "estimate-likely") ||
			taskFlagWasSet(fs, "estimate-max")) {
		return errors.New("--clear-estimate cannot be combined with estimate values")
	}

	if *clearEstimate {
		command.ClearEstimate = true
	} else if taskFlagWasSet(fs, "estimate-minutes") ||
		taskFlagWasSet(fs, "estimate-min") ||
		taskFlagWasSet(fs, "estimate-likely") ||
		taskFlagWasSet(fs, "estimate-max") {
		command.Estimate, err = parseTaskEstimateFlags(
			fs,
			*estimateMinutes,
			*estimateMin,
			*estimateLikely,
			*estimateMax,
			true,
		)
		if err != nil {
			return err
		}
	}

	deadlineChanged := taskFlagWasSet(fs, "deadline-kind") ||
		taskFlagWasSet(fs, "due-at") ||
		taskFlagWasSet(fs, "due-date") ||
		taskFlagWasSet(fs, "flexible-until")

	if *clearDeadline && deadlineChanged {
		return errors.New("--clear-deadline cannot be combined with deadline values")
	}
	if *clearDeadline {
		command.ClearDeadline = true
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		if deadlineChanged {
			current, err := application.Tasks().GetTask(ctx, taskID)
			if err != nil {
				return err
			}

			command.Deadline, err = parseTaskDeadlineFlags(
				fs,
				*deadlineKind,
				*dueAtValue,
				*dueDateValue,
				*flexibleUntilValue,
				true,
				current.Deadline(),
			)
			if err != nil {
				return err
			}
		}

		if !taskUpdateHasChanges(command) {
			return errors.New("task update requires at least one change")
		}

		updated, err := application.Tasks().UpdateTask(ctx, command)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Task updated successfully."); err != nil {
			return err
		}

		return printTask(stdout, updated)
	})
}

func executeTaskStatus(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task status", stderr)

	revision := fs.Int64("revision", 0, "Expected current revision (required)")
	statusValue := fs.String("to", "", "Target status: ready, in_progress, on_hold, completed or cancelled")

	taskID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireTaskRevision(fs, *revision); err != nil {
		return err
	}
	if *statusValue == "" {
		return errors.New("--to is required")
	}

	status := taskdomain.TaskStatus(*statusValue)
	if !status.IsValid() {
		return fmt.Errorf("invalid Task status %q", *statusValue)
	}
	if status == taskdomain.TaskStatusCompleted {
		return errors.New("use 'task completion complete' so Definition of Done is reviewed")
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		updated, err := application.Tasks().ChangeTaskStatus(
			ctx,
			taskmodule.ChangeTaskStatusCommand{
				TaskID:           taskID,
				ExpectedRevision: *revision,
				Status:           status,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Task status updated successfully."); err != nil {
			return err
		}

		return printTask(stdout, updated)
	})
}

func executeTaskArchive(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	return executeTaskArchiveRestore(args, options, stdout, stderr, true)
}

func executeTaskRestore(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	return executeTaskArchiveRestore(args, options, stdout, stderr, false)
}

func executeTaskArchiveRestore(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
	archive bool,
) error {
	name := "task restore"
	if archive {
		name = "task archive"
	}

	fs := newTaskFlagSet(name, stderr)
	revision := fs.Int64("revision", 0, "Expected current revision (required)")

	taskID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireTaskRevision(fs, *revision); err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		var updated *taskmodule.Task

		if archive {
			updated, err = application.Tasks().ArchiveTask(
				ctx,
				taskmodule.ArchiveTaskCommand{
					TaskID:           taskID,
					ExpectedRevision: *revision,
				},
			)
		} else {
			updated, err = application.Tasks().RestoreTask(
				ctx,
				taskmodule.RestoreTaskCommand{
					TaskID:           taskID,
					ExpectedRevision: *revision,
				},
			)
		}

		if err != nil {
			return err
		}

		if archive {
			if _, err := fmt.Fprintln(stdout, "Task archived successfully."); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintln(stdout, "Task restored successfully."); err != nil {
				return err
			}
		}

		return printTask(stdout, updated)
	})
}

func newTaskFlagSet(name string, output io.Writer) *flag.FlagSet {
	if output == nil {
		output = io.Discard
	}

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(output)

	fs.Usage = func() {
		fmt.Fprintf(output, "Usage: finishline %s [options]\n\nOptions:\n", name)
		fs.PrintDefaults()
	}

	return fs
}

func parseTaskFlags(
	fs *flag.FlagSet,
	args []string,
) (bool, error) {
	err := fs.Parse(args)

	if errors.Is(err, flag.ErrHelp) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if fs.NArg() != 0 {
		return false, fmt.Errorf("%s does not accept positional arguments", fs.Name())
	}

	return true, nil
}

func parseTaskEntityFlags(
	fs *flag.FlagSet,
	args []string,
) (id.UUID, bool, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return id.UUID{}, false, fmt.Errorf("%s requires a Task ID as its first argument", fs.Name())
	}

	taskID, err := id.Parse(args[0])
	if err != nil {
		return id.UUID{}, false, fmt.Errorf("invalid Task ID: %w", err)
	}

	parsed, err := parseTaskFlags(fs, args[1:])
	if err != nil || !parsed {
		return id.UUID{}, parsed, err
	}

	return taskID, true, nil
}

func taskFlagWasSet(fs *flag.FlagSet, name string) bool {
	found := false

	fs.Visit(func(current *flag.Flag) {
		if current.Name == name {
			found = true
		}
	})

	return found
}

func requireTaskRevision(fs *flag.FlagSet, revision int64) error {
	if !taskFlagWasSet(fs, "revision") {
		return errors.New("--revision is required")
	}
	if revision < 1 {
		return errors.New("--revision must be positive")
	}
	return nil
}

func parseOptionalTaskID(value, label string) (*id.UUID, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	parsed, err := id.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("invalid %s ID: %w", label, err)
	}

	return &parsed, nil
}

func parseTaskEstimateFlags(
	fs *flag.FlagSet,
	minutes, minimum, likely, maximum int,
	allowEmpty bool,
) (*taskdomain.DurationEstimate, error) {
	singleSet := taskFlagWasSet(fs, "estimate-minutes")

	tripleSet := taskFlagWasSet(fs, "estimate-min") ||
		taskFlagWasSet(fs, "estimate-likely") ||
		taskFlagWasSet(fs, "estimate-max")

	if singleSet && tripleSet {
		return nil, errors.New("use either --estimate-minutes or all three range values")
	}

	if singleSet {
		if minutes < 0 {
			return nil, errors.New("--estimate-minutes cannot be negative")
		}
		return taskdomain.NewLikelyDurationEstimate(minutes)
	}

	if tripleSet {
		if !taskFlagWasSet(fs, "estimate-min") ||
			!taskFlagWasSet(fs, "estimate-likely") ||
			!taskFlagWasSet(fs, "estimate-max") {
			return nil, errors.New("--estimate-min, --estimate-likely and --estimate-max must be supplied together")
		}

		return taskdomain.NewDurationEstimate(minimum, likely, maximum)
	}

	if allowEmpty {
		return nil, nil
	}

	return nil, nil
}

func parseTaskDeadlineFlags(
	fs *flag.FlagSet,
	kindValue, dueAtValue, dueDateValue, flexibleUntilValue string,
	allowExisting bool,
	existing *taskdomain.Deadline,
) (*taskdomain.Deadline, error) {
	kindSet := taskFlagWasSet(fs, "deadline-kind")
	dueAtSet := taskFlagWasSet(fs, "due-at")
	dueDateSet := taskFlagWasSet(fs, "due-date")
	flexibleSet := taskFlagWasSet(fs, "flexible-until")

	if !allowExisting && !kindSet && !dueAtSet && !dueDateSet && !flexibleSet {
		return nil, nil
	}

	if dueAtSet && dueDateSet {
		return nil, errors.New("use either --due-at or --due-date, not both")
	}

	var deadline *taskdomain.Deadline

	if allowExisting && existing != nil {
		deadline = existing.Clone()
	} else {
		deadline = &taskdomain.Deadline{
			Kind: taskdomain.DeadlineFlexible,
		}
	}

	if kindSet || !allowExisting {
		deadline.Kind = taskdomain.DeadlineKind(kindValue)
	}

	if dueAtSet {
		parsed, err := time.Parse(time.RFC3339, dueAtValue)
		if err != nil {
			return nil, fmt.Errorf("--due-at must be RFC3339: %w", err)
		}

		parsed = parsed.UTC()
		deadline.DueAt = &parsed
		deadline.DueDate = nil
	}

	if dueDateSet {
		if _, err := time.Parse("2006-01-02", dueDateValue); err != nil {
			return nil, fmt.Errorf("--due-date must use YYYY-MM-DD: %w", err)
		}

		value := dueDateValue
		deadline.DueDate = &value
		deadline.DueAt = nil
	}

	if flexibleSet {
		parsed, err := parseTaskTimestamp(flexibleUntilValue)
		if err != nil {
			return nil, fmt.Errorf("--flexible-until: %w", err)
		}
		deadline.FlexibleUntil = parsed
	}

	if deadline.Kind == taskdomain.DeadlineHard && kindSet && !flexibleSet {
		deadline.FlexibleUntil = nil
	}

	if err := deadline.Validate(); err != nil {
		return nil, err
	}

	return deadline, nil
}

func parseTaskTimestamp(value string) (*time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err == nil {
		parsed = parsed.UTC()
		return &parsed, nil
	}

	date, dateErr := time.Parse("2006-01-02", value)
	if dateErr == nil {
		date = date.UTC()
		return &date, nil
	}

	return nil, errors.New("use RFC3339 or YYYY-MM-DD")
}

func taskUpdateHasChanges(command taskmodule.UpdateTaskCommand) bool {
	return command.Title != nil ||
		command.Description != nil ||
		command.Type != nil ||
		command.Priority != nil ||
		command.ProjectID != nil ||
		command.ClearProject ||
		command.LifeAreaID != nil ||
		command.ClearLifeArea ||
		command.MilestoneID != nil ||
		command.ClearMilestone ||
		command.ParentTaskID != nil ||
		command.ClearParentTask ||
		command.Estimate != nil ||
		command.ClearEstimate ||
		command.Deadline != nil ||
		command.ClearDeadline
}

func printTask(output io.Writer, task *taskmodule.Task) error {
	if task == nil {
		return errors.New("cannot print nil Task")
	}

	snapshot := task.Snapshot()

	_, err := fmt.Fprintf(
		output,
		"\nID:           %s\n"+
			"Title:        %s\n"+
			"Description:  %s\n"+
			"Type:         %s\n"+
			"Status:       %s\n"+
			"Priority:     %d\n"+
			"Project ID:   %s\n"+
			"Life Area ID: %s\n"+
			"Milestone ID: %s\n"+
			"Parent Task:  %s\n"+
			"Estimate:     %s\n"+
			"Deadline:     %s\n"+
			"Revision:     %d\n"+
			"Created:      %s\n"+
			"Updated:      %s\n"+
			"Archived:     %t\n"+
			"Archived at:  %s\n\n",
		task.ID().String(),
		task.Title(),
		displayTaskText(task.Description()),
		task.Type(),
		task.Status(),
		task.Priority(),
		formatTaskID(snapshot.ProjectID),
		formatTaskID(snapshot.LifeAreaID),
		formatTaskID(snapshot.MilestoneID),
		formatTaskID(snapshot.ParentTaskID),
		formatTaskEstimate(snapshot.Estimate),
		formatTaskDeadline(snapshot.Deadline),
		task.Revision(),
		task.CreatedAt().Format(time.RFC3339),
		task.UpdatedAt().Format(time.RFC3339),
		task.IsArchived(),
		formatTaskTimestamp(snapshot.DeletedAt),
	)

	return err
}

func printTasks(output io.Writer, tasks []*taskmodule.Task) error {
	if len(tasks) == 0 {
		_, err := fmt.Fprintln(output, "No Tasks found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"ID\tSTATUS\tTYPE\tPRIORITY\tTITLE\tDEADLINE\tREVISION",
	); err != nil {
		return err
	}

	for _, task := range tasks {
		if task == nil {
			return errors.New("Task repository returned nil entry")
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%d\t%s\t%s\t%d\n",
			task.ID().String(),
			task.Status(),
			task.Type(),
			task.Priority(),
			task.Title(),
			formatTaskDeadline(task.Deadline()),
			task.Revision(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func formatTaskID(value *id.UUID) string {
	if value == nil {
		return "-"
	}
	return value.String()
}

func formatTaskTimestamp(value *time.Time) string {
	if value == nil {
		return "-"
	}
	return value.UTC().Format(time.RFC3339)
}

func formatTaskEstimate(value *taskdomain.DurationEstimate) string {
	if value == nil {
		return "-"
	}

	if value.MinimumMinutes != nil &&
		value.LikelyMinutes != nil &&
		value.MaximumMinutes != nil {
		return fmt.Sprintf(
			"%d-%d-%d min",
			*value.MinimumMinutes,
			*value.LikelyMinutes,
			*value.MaximumMinutes,
		)
	}

	if value.LikelyMinutes != nil {
		return fmt.Sprintf("%d min likely", *value.LikelyMinutes)
	}

	return "-"
}

func formatTaskDeadline(value *taskdomain.Deadline) string {
	if value == nil {
		return "-"
	}

	target := "-"

	if value.DueAt != nil {
		target = value.DueAt.UTC().Format(time.RFC3339)
	} else if value.DueDate != nil {
		target = *value.DueDate
	}

	if value.FlexibleUntil != nil {
		return fmt.Sprintf(
			"%s (%s; until %s)",
			value.Kind,
			target,
			value.FlexibleUntil.UTC().Format(time.RFC3339),
		)
	}

	return fmt.Sprintf("%s (%s)", value.Kind, target)
}

func displayTaskText(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func printTaskHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Task Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  task create --title TITLE [options]")
	fmt.Fprintln(output, "  task list [options]")
	fmt.Fprintln(output, "  task show ID")
	fmt.Fprintln(output, "  task update ID --revision N [options]")
	fmt.Fprintln(output, "  task status ID --revision N --to STATUS")
	fmt.Fprintln(output, "  task archive ID --revision N")
	fmt.Fprintln(output, "  task restore ID --revision N")
	fmt.Fprintln(output, "  task relationships ID")
	fmt.Fprintln(output, "  task goal <link|unlink|list|list-by-goal>")
	fmt.Fprintln(output, "  task deliverable <link|role|unlink|list|list-by-deliverable>")
	fmt.Fprintln(output, "  task dependency <add|remove|list>")
	fmt.Fprintln(output, "  task definition <create|list|update|complete|waive|reopen>")
	fmt.Fprintln(output, "  task completion <review|complete|history>")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Task types: task, habit, event")
	fmt.Fprintln(output, "Task statuses: ready, in_progress, on_hold, completed, cancelled")
	fmt.Fprintln(output, "Priority: 1 (highest) through 5 (lowest)")
	fmt.Fprintln(output, "Duration estimates use minutes; range estimates use min/likely/max")
	fmt.Fprintln(output, "Hard deadlines must be explicitly selected with --deadline-kind hard")
}
