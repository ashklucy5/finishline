package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/ashklucy5/finishline/backend/internal/app"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeTaskGoal(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printTaskGoalHelp(stdout)
		return nil
	}

	switch args[0] {
	case "link":
		return executeTaskGoalLink(args[1:], options, stdout, stderr)
	case "unlink":
		return executeTaskGoalUnlink(args[1:], options, stdout, stderr)
	case "list":
		return executeTaskGoalList(args[1:], options, stdout, stderr)
	case "list-by-goal":
		return executeTaskGoalListByGoal(args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printTaskGoalHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown task goal command %q", args[0])
	}
}

func executeTaskGoalLink(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task goal link", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")
	goalIDValue := fs.String("goal-id", "", "Goal UUID (required)")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}
	goalID, err := parseRequiredTaskID(*goalIDValue, "Goal")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		link, err := application.TaskRelationships().LinkTaskGoal(
			ctx,
			taskmodule.LinkTaskGoalCommand{
				TaskID: taskID,
				GoalID: goalID,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Task linked to Goal successfully."); err != nil {
			return err
		}

		return printTaskGoalLinks(stdout, []*taskmodule.TaskGoalLink{link})
	})
}

func executeTaskGoalUnlink(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task goal unlink", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")
	goalIDValue := fs.String("goal-id", "", "Goal UUID (required)")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}
	goalID, err := parseRequiredTaskID(*goalIDValue, "Goal")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		if err := application.TaskRelationships().UnlinkTaskGoal(
			ctx,
			taskmodule.UnlinkTaskGoalCommand{
				TaskID: taskID,
				GoalID: goalID,
			},
		); err != nil {
			return err
		}

		_, err := fmt.Fprintln(stdout, "Task unlinked from Goal successfully.")
		return err
	})
}

func executeTaskGoalList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task goal list", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		links, err := application.TaskRelationships().ListTaskGoals(ctx, taskID)
		if err != nil {
			return err
		}

		return printTaskGoalLinks(stdout, links)
	})
}

func executeTaskGoalListByGoal(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task goal list-by-goal", stderr)

	goalIDValue := fs.String("goal-id", "", "Goal UUID (required)")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	goalID, err := parseRequiredTaskID(*goalIDValue, "Goal")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		links, err := application.TaskRelationships().ListTasksByGoal(ctx, goalID)
		if err != nil {
			return err
		}

		return printTaskGoalLinks(stdout, links)
	})
}

func printTaskGoalLinks(
	output io.Writer,
	links []*taskmodule.TaskGoalLink,
) error {
	if len(links) == 0 {
		_, err := fmt.Fprintln(output, "No Task-Goal relationships found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(writer, "TASK ID\tGOAL ID"); err != nil {
		return err
	}

	for _, link := range links {
		if link == nil {
			return errors.New("Task-Goal repository returned nil relationship")
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\n",
			link.TaskID().String(),
			link.GoalID().String(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func executeTaskDeliverable(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printTaskDeliverableHelp(stdout)
		return nil
	}

	switch args[0] {
	case "link":
		return executeTaskDeliverableLink(args[1:], options, stdout, stderr)
	case "role":
		return executeTaskDeliverableRole(args[1:], options, stdout, stderr)
	case "unlink":
		return executeTaskDeliverableUnlink(args[1:], options, stdout, stderr)
	case "list":
		return executeTaskDeliverableList(args[1:], options, stdout, stderr)
	case "list-by-deliverable":
		return executeTaskDeliverableListByDeliverable(args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printTaskDeliverableHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown task deliverable command %q", args[0])
	}
}

func executeTaskDeliverableLink(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task deliverable link", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")
	deliverableIDValue := fs.String("deliverable-id", "", "Deliverable UUID (required)")
	roleValue := fs.String(
		"role",
		string(taskdomain.DeliverableContributionRequired),
		"required or supporting",
	)

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}
	deliverableID, err := parseRequiredTaskID(*deliverableIDValue, "Deliverable")
	if err != nil {
		return err
	}

	role := taskdomain.DeliverableContributionRole(*roleValue)
	if !role.IsValid() {
		return fmt.Errorf("invalid Deliverable contribution role %q", *roleValue)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		link, err := application.TaskRelationships().LinkTaskDeliverable(
			ctx,
			taskmodule.LinkTaskDeliverableCommand{
				TaskID:        taskID,
				DeliverableID: deliverableID,
				Role:          role,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Task linked to Deliverable successfully."); err != nil {
			return err
		}

		return printTaskDeliverableLinks(stdout, []*taskmodule.TaskDeliverableLink{link})
	})
}

func executeTaskDeliverableRole(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task deliverable role", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")
	deliverableIDValue := fs.String("deliverable-id", "", "Deliverable UUID (required)")
	roleValue := fs.String("role", "", "required or supporting (required)")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}
	deliverableID, err := parseRequiredTaskID(*deliverableIDValue, "Deliverable")
	if err != nil {
		return err
	}

	if *roleValue == "" {
		return errors.New("--role is required")
	}

	role := taskdomain.DeliverableContributionRole(*roleValue)
	if !role.IsValid() {
		return fmt.Errorf("invalid Deliverable contribution role %q", *roleValue)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		if err := application.TaskRelationships().UpdateTaskDeliverableRole(
			ctx,
			taskmodule.UpdateTaskDeliverableRoleCommand{
				TaskID:        taskID,
				DeliverableID: deliverableID,
				Role:          role,
			},
		); err != nil {
			return err
		}

		_, err := fmt.Fprintln(stdout, "Task-Deliverable contribution role updated successfully.")
		return err
	})
}

func executeTaskDeliverableUnlink(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task deliverable unlink", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")
	deliverableIDValue := fs.String("deliverable-id", "", "Deliverable UUID (required)")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}
	deliverableID, err := parseRequiredTaskID(*deliverableIDValue, "Deliverable")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		if err := application.TaskRelationships().UnlinkTaskDeliverable(
			ctx,
			taskmodule.UnlinkTaskDeliverableCommand{
				TaskID:        taskID,
				DeliverableID: deliverableID,
			},
		); err != nil {
			return err
		}

		_, err := fmt.Fprintln(stdout, "Task unlinked from Deliverable successfully.")
		return err
	})
}

func executeTaskDeliverableList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task deliverable list", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		links, err := application.TaskRelationships().ListTaskDeliverables(ctx, taskID)
		if err != nil {
			return err
		}

		return printTaskDeliverableLinks(stdout, links)
	})
}

func executeTaskDeliverableListByDeliverable(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task deliverable list-by-deliverable", stderr)

	deliverableIDValue := fs.String("deliverable-id", "", "Deliverable UUID (required)")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	deliverableID, err := parseRequiredTaskID(*deliverableIDValue, "Deliverable")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		links, err := application.TaskRelationships().ListTasksByDeliverable(ctx, deliverableID)
		if err != nil {
			return err
		}

		return printTaskDeliverableLinks(stdout, links)
	})
}

func printTaskDeliverableLinks(
	output io.Writer,
	links []*taskmodule.TaskDeliverableLink,
) error {
	if len(links) == 0 {
		_, err := fmt.Fprintln(output, "No Task-Deliverable relationships found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(writer, "TASK ID\tDELIVERABLE ID\tROLE"); err != nil {
		return err
	}

	for _, link := range links {
		if link == nil {
			return errors.New("Task-Deliverable repository returned nil relationship")
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\n",
			link.TaskID().String(),
			link.DeliverableID().String(),
			link.Role(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func executeTaskDependency(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printTaskDependencyHelp(stdout)
		return nil
	}

	switch args[0] {
	case "add":
		return executeTaskDependencyAdd(args[1:], options, stdout, stderr)
	case "remove":
		return executeTaskDependencyRemove(args[1:], options, stdout, stderr)
	case "list":
		return executeTaskDependencyList(args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printTaskDependencyHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown Task dependency command %q", args[0])
	}
}

func executeTaskDependencyAdd(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task dependency add", stderr)

	predecessorValue := fs.String("predecessor-id", "", "Predecessor Task UUID (required)")
	successorValue := fs.String("successor-id", "", "Successor Task UUID (required)")
	typeValue := fs.String(
		"type",
		string(taskdomain.DependencyFinishToStart),
		"finish_to_start, start_to_start, finish_to_finish or start_to_finish",
	)
	lag := fs.Int("lag-minutes", 0, "Non-negative lag in minutes")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	predecessorID, err := parseRequiredTaskID(*predecessorValue, "predecessor Task")
	if err != nil {
		return err
	}
	successorID, err := parseRequiredTaskID(*successorValue, "successor Task")
	if err != nil {
		return err
	}

	dependencyType := taskdomain.DependencyType(*typeValue)
	if !dependencyType.IsValid() {
		return fmt.Errorf("invalid dependency type %q", *typeValue)
	}
	if *lag < 0 {
		return errors.New("--lag-minutes cannot be negative")
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		dependency, err := application.TaskRelationships().AddTaskDependency(
			ctx,
			taskmodule.AddTaskDependencyCommand{
				PredecessorTaskID: predecessorID,
				SuccessorTaskID:   successorID,
				Type:              dependencyType,
				LagMinutes:        *lag,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Task dependency created successfully."); err != nil {
			return err
		}

		return printTaskDependencies(stdout, []*taskmodule.TaskDependency{dependency})
	})
}

func executeTaskDependencyRemove(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task dependency remove", stderr)

	predecessorValue := fs.String("predecessor-id", "", "Predecessor Task UUID (required)")
	successorValue := fs.String("successor-id", "", "Successor Task UUID (required)")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	predecessorID, err := parseRequiredTaskID(*predecessorValue, "predecessor Task")
	if err != nil {
		return err
	}
	successorID, err := parseRequiredTaskID(*successorValue, "successor Task")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		if err := application.TaskRelationships().RemoveTaskDependency(
			ctx,
			taskmodule.RemoveTaskDependencyCommand{
				PredecessorTaskID: predecessorID,
				SuccessorTaskID:   successorID,
			},
		); err != nil {
			return err
		}

		_, err := fmt.Fprintln(stdout, "Task dependency removed successfully.")
		return err
	})
}

func executeTaskDependencyList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task dependency list", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		dependencies, err := application.TaskRelationships().ListTaskDependencies(ctx, taskID)
		if err != nil {
			return err
		}

		return printTaskDependencies(stdout, dependencies)
	})
}

func printTaskDependencies(
	output io.Writer,
	dependencies []*taskmodule.TaskDependency,
) error {
	if len(dependencies) == 0 {
		_, err := fmt.Fprintln(output, "No Task dependencies found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"PREDECESSOR TASK\tSUCCESSOR TASK\tTYPE\tLAG MINUTES",
	); err != nil {
		return err
	}

	for _, dependency := range dependencies {
		if dependency == nil {
			return errors.New("Task dependency repository returned nil relationship")
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%d\n",
			dependency.PredecessorTaskID().String(),
			dependency.SuccessorTaskID().String(),
			dependency.Type(),
			dependency.LagMinutes(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func executeTaskRelationships(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task relationships", stderr)

	taskID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		if _, err := application.Tasks().GetTask(ctx, taskID); err != nil {
			return err
		}

		goals, err := application.TaskRelationships().ListTaskGoals(ctx, taskID)
		if err != nil {
			return err
		}

		deliverables, err := application.TaskRelationships().ListTaskDeliverables(ctx, taskID)
		if err != nil {
			return err
		}

		dependencies, err := application.TaskRelationships().ListTaskDependencies(ctx, taskID)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Task-Goal relationships:"); err != nil {
			return err
		}
		if err := printTaskGoalLinks(stdout, goals); err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Task-Deliverable relationships:"); err != nil {
			return err
		}
		if err := printTaskDeliverableLinks(stdout, deliverables); err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Task dependencies:"); err != nil {
			return err
		}

		return printTaskDependencies(stdout, dependencies)
	})
}

func parseRequiredTaskID(value, label string) (id.UUID, error) {
	if value == "" {
		return id.UUID{}, fmt.Errorf("--%s-id is required", taskFlagName(label))
	}

	parsed, err := id.Parse(value)
	if err != nil {
		return id.UUID{}, fmt.Errorf("invalid %s ID: %w", label, err)
	}

	return parsed, nil
}

func taskFlagName(label string) string {
	switch label {
	case "Life Area":
		return "life-area"
	case "predecessor Task":
		return "predecessor"
	case "successor Task":
		return "successor"
	default:
		return stringsToKebab(label)
	}
}

func stringsToKebab(value string) string {
	result := make([]rune, 0, len(value)+4)

	for index, current := range value {
		if current >= 'A' && current <= 'Z' {
			if index > 0 {
				result = append(result, '-')
			}
			current += 'a' - 'A'
		}
		result = append(result, current)
	}

	return string(result)
}

func printTaskGoalHelp(output io.Writer) {
	fmt.Fprintln(output, "Task-Goal commands:")
	fmt.Fprintln(output, "  task goal link --task-id ID --goal-id ID")
	fmt.Fprintln(output, "  task goal unlink --task-id ID --goal-id ID")
	fmt.Fprintln(output, "  task goal list --task-id ID")
	fmt.Fprintln(output, "  task goal list-by-goal --goal-id ID")
}

func printTaskDeliverableHelp(output io.Writer) {
	fmt.Fprintln(output, "Task-Deliverable commands:")
	fmt.Fprintln(output, "  task deliverable link --task-id ID --deliverable-id ID [--role required|supporting]")
	fmt.Fprintln(output, "  task deliverable role --task-id ID --deliverable-id ID --role ROLE")
	fmt.Fprintln(output, "  task deliverable unlink --task-id ID --deliverable-id ID")
	fmt.Fprintln(output, "  task deliverable list --task-id ID")
	fmt.Fprintln(output, "  task deliverable list-by-deliverable --deliverable-id ID")
}

func printTaskDependencyHelp(output io.Writer) {
	fmt.Fprintln(output, "Task dependency commands:")
	fmt.Fprintln(output, "  task dependency add --predecessor-id ID --successor-id ID [--type TYPE] [--lag-minutes N]")
	fmt.Fprintln(output, "  task dependency remove --predecessor-id ID --successor-id ID")
	fmt.Fprintln(output, "  task dependency list --task-id ID")
	fmt.Fprintln(output, "Dependency types: finish_to_start, start_to_start, finish_to_finish, start_to_finish")
}
