package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	goalmetricsmodule "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics"
	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeGoalMetric(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printGoalMetricHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeGoalMetricCreate(args[1:], options, stdout, stderr)
	case "list":
		return executeGoalMetricList(args[1:], options, stdout, stderr)
	case "show":
		return executeGoalMetricShow(args[1:], options, stdout)
	case "update":
		return executeGoalMetricUpdate(args[1:], options, stdout, stderr)
	case "measure":
		return executeGoalMetricMeasure(args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printGoalMetricHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown goal-metric command %q", args[0])
	}
}

func executeGoalMetricCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newGoalMetricFlagSet("goal-metric create", stderr)

	goalIDValue := fs.String("goal-id", "", "Owning goal UUID (required)")
	name := fs.String("name", "", "Metric name (required)")
	target := fs.Float64("target", 0, "Target value (required)")
	current := fs.Float64("current", 0, "Initial current measurement")
	baseline := fs.Float64("baseline", 0, "Starting baseline for increase/decrease metrics")
	unit := fs.String("unit", "", "Measurement unit")
	directionValue := fs.String("direction", "", "increase, decrease or maintain (required)")
	maintainMin := fs.Float64("maintain-min", 0, "Inclusive minimum acceptable value for maintain metrics")
	maintainMax := fs.Float64("maintain-max", 0, "Inclusive maximum acceptable value for maintain metrics")

	parsed, err := parseGoalMetricFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("goal-metric create does not accept positional arguments")
	}
	if *goalIDValue == "" {
		return errors.New("--goal-id is required")
	}
	if *name == "" {
		return errors.New("--name is required")
	}
	if !goalMetricFlagWasSet(fs, "target") {
		return errors.New("--target is required")
	}
	if *directionValue == "" {
		return errors.New("--direction is required")
	}

	goalID, err := id.Parse(*goalIDValue)
	if err != nil {
		return fmt.Errorf("invalid goal ID: %w", err)
	}
	direction, err := parseGoalMetricDirection(*directionValue)
	if err != nil {
		return err
	}

	var currentValue *float64
	if goalMetricFlagWasSet(fs, "current") {
		currentValue = float64Pointer(*current)
	}

	var baselineValue *float64
	if goalMetricFlagWasSet(fs, "baseline") {
		baselineValue = float64Pointer(*baseline)
	}

	var minimumValue *float64
	if goalMetricFlagWasSet(fs, "maintain-min") {
		minimumValue = float64Pointer(*maintainMin)
	}

	var maximumValue *float64
	if goalMetricFlagWasSet(fs, "maintain-max") {
		maximumValue = float64Pointer(*maintainMax)
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		metric, err := application.GoalMetrics().CreateGoalMetric(
			ctx,
			goalmetricsmodule.CreateGoalMetricCommand{
				GoalID:           goalID,
				Name:             *name,
				TargetValue:      *target,
				CurrentValue:     currentValue,
				BaselineValue:    baselineValue,
				Unit:             *unit,
				Direction:        direction,
				MaintainMinValue: minimumValue,
				MaintainMaxValue: maximumValue,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Goal metric created successfully."); err != nil {
			return err
		}

		return printGoalMetric(stdout, metric)
	})
}

func executeGoalMetricList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newGoalMetricFlagSet("goal-metric list", stderr)
	goalIDValue := fs.String("goal-id", "", "Owning goal UUID (required)")
	limit := fs.Int("limit", 50, "Maximum number of results (1-200)")
	offset := fs.Int("offset", 0, "Result offset")

	parsed, err := parseGoalMetricFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("goal-metric list does not accept positional arguments")
	}
	if *goalIDValue == "" {
		return errors.New("--goal-id is required")
	}

	goalID, err := id.Parse(*goalIDValue)
	if err != nil {
		return fmt.Errorf("invalid goal ID: %w", err)
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		metrics, err := application.GoalMetrics().ListGoalMetrics(
			ctx,
			goalmetricsmodule.ListGoalMetricsQuery{
				GoalID: goalID,
				Limit:  *limit,
				Offset: *offset,
			},
		)
		if err != nil {
			return err
		}

		return printGoalMetricList(stdout, metrics)
	})
}

func executeGoalMetricShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
) error {
	if len(args) != 1 {
		return errors.New("usage: finishline goal-metric show <metric-id>")
	}

	metricID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid goal metric ID: %w", err)
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		metric, err := application.GoalMetrics().GetGoalMetric(ctx, metricID)
		if err != nil {
			return err
		}

		return printGoalMetric(stdout, metric)
	})
}

func executeGoalMetricUpdate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		return errors.New("usage: finishline goal-metric update <metric-id> --revision N [options]")
	}

	metricID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid goal metric ID: %w", err)
	}

	fs := newGoalMetricFlagSet("goal-metric update", stderr)
	revision := fs.Int64("revision", 0, "Expected current metric revision (required)")
	name := fs.String("name", "", "New metric name")
	target := fs.Float64("target", 0, "New target value")
	unit := fs.String("unit", "", "New measurement unit")
	directionValue := fs.String("direction", "", "New direction: increase, decrease or maintain")
	baseline := fs.Float64("baseline", 0, "New baseline for increase/decrease metrics")
	clearBaseline := fs.Bool("clear-baseline", false, "Clear the baseline")
	maintainMin := fs.Float64("maintain-min", 0, "New inclusive minimum acceptable value")
	clearMaintainMin := fs.Bool("clear-maintain-min", false, "Clear the maintain minimum")
	maintainMax := fs.Float64("maintain-max", 0, "New inclusive maximum acceptable value")
	clearMaintainMax := fs.Bool("clear-maintain-max", false, "Clear the maintain maximum")

	parsed, err := parseGoalMetricFlags(fs, args[1:])
	if err != nil || !parsed {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("goal-metric update does not accept extra positional arguments")
	}
	if *revision < 1 {
		return errors.New("--revision must be positive")
	}
	if goalMetricFlagWasSet(fs, "baseline") && *clearBaseline {
		return errors.New("cannot combine --baseline and --clear-baseline")
	}
	if goalMetricFlagWasSet(fs, "maintain-min") && *clearMaintainMin {
		return errors.New("cannot combine --maintain-min and --clear-maintain-min")
	}
	if goalMetricFlagWasSet(fs, "maintain-max") && *clearMaintainMax {
		return errors.New("cannot combine --maintain-max and --clear-maintain-max")
	}
	if !hasGoalMetricDefinitionUpdate(fs) {
		return errors.New("provide at least one metric definition field to update")
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		service := application.GoalMetrics()
		current, err := service.GetGoalMetric(ctx, metricID)
		if err != nil {
			return err
		}
		if current.Revision() != *revision {
			return fmt.Errorf("revision conflict: expected %d, actual %d", *revision, current.Revision())
		}

		nextName := current.Name()
		if goalMetricFlagWasSet(fs, "name") {
			nextName = *name
		}

		nextTarget := current.TargetValue()
		if goalMetricFlagWasSet(fs, "target") {
			nextTarget = *target
		}

		nextUnit := current.Unit()
		if goalMetricFlagWasSet(fs, "unit") {
			nextUnit = *unit
		}

		nextDirection := current.Direction()
		if goalMetricFlagWasSet(fs, "direction") {
			nextDirection, err = parseGoalMetricDirection(*directionValue)
			if err != nil {
				return err
			}
		}

		nextBaseline := cloneMetricFloat(current.BaselineValue())
		if goalMetricFlagWasSet(fs, "baseline") {
			nextBaseline = float64Pointer(*baseline)
		}
		if *clearBaseline {
			nextBaseline = nil
		}

		nextMaintainMin := cloneMetricFloat(current.MaintainMinValue())
		if goalMetricFlagWasSet(fs, "maintain-min") {
			nextMaintainMin = float64Pointer(*maintainMin)
		}
		if *clearMaintainMin {
			nextMaintainMin = nil
		}

		nextMaintainMax := cloneMetricFloat(current.MaintainMaxValue())
		if goalMetricFlagWasSet(fs, "maintain-max") {
			nextMaintainMax = float64Pointer(*maintainMax)
		}
		if *clearMaintainMax {
			nextMaintainMax = nil
		}

		updated, err := service.UpdateGoalMetric(
			ctx,
			goalmetricsmodule.UpdateGoalMetricCommand{
				MetricID:         metricID,
				ExpectedRevision: *revision,
				Name:             nextName,
				TargetValue:      nextTarget,
				BaselineValue:    nextBaseline,
				Unit:             nextUnit,
				Direction:        nextDirection,
				MaintainMinValue: nextMaintainMin,
				MaintainMaxValue: nextMaintainMax,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Goal metric updated successfully."); err != nil {
			return err
		}

		return printGoalMetric(stdout, updated)
	})
}

func executeGoalMetricMeasure(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		return errors.New("usage: finishline goal-metric measure <metric-id> --revision N --value VALUE")
	}

	metricID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid goal metric ID: %w", err)
	}

	fs := newGoalMetricFlagSet("goal-metric measure", stderr)
	revision := fs.Int64("revision", 0, "Expected current metric revision (required)")
	value := fs.Float64("value", 0, "New measurement value (required)")

	parsed, err := parseGoalMetricFlags(fs, args[1:])
	if err != nil || !parsed {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("goal-metric measure does not accept extra positional arguments")
	}
	if *revision < 1 {
		return errors.New("--revision must be positive")
	}
	if !goalMetricFlagWasSet(fs, "value") {
		return errors.New("--value is required")
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		metric, err := application.GoalMetrics().RecordGoalMetricMeasurement(
			ctx,
			goalmetricsmodule.RecordGoalMetricMeasurementCommand{
				MetricID:         metricID,
				ExpectedRevision: *revision,
				Value:            *value,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Goal metric measurement recorded successfully."); err != nil {
			return err
		}

		return printGoalMetric(stdout, metric)
	})
}

func newGoalMetricFlagSet(name string, output io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(output)
	fs.Usage = func() {
		fmt.Fprintf(output, "Usage: finishline %s [options]\n\nOptions:\n", name)
		fs.PrintDefaults()
	}
	return fs
}

func parseGoalMetricFlags(fs *flag.FlagSet, args []string) (bool, error) {
	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func goalMetricFlagWasSet(fs *flag.FlagSet, name string) bool {
	found := false
	fs.Visit(func(current *flag.Flag) {
		if current.Name == name {
			found = true
		}
	})
	return found
}

func hasGoalMetricDefinitionUpdate(fs *flag.FlagSet) bool {
	for _, name := range []string{
		"name", "target", "unit", "direction", "baseline", "clear-baseline",
		"maintain-min", "clear-maintain-min", "maintain-max", "clear-maintain-max",
	} {
		if goalMetricFlagWasSet(fs, name) {
			return true
		}
	}
	return false
}

func parseGoalMetricDirection(value string) (domain.Direction, error) {
	direction := domain.Direction(value)
	if !direction.IsValid() {
		return "", fmt.Errorf("invalid metric direction %q; use increase, decrease or maintain", value)
	}
	return direction, nil
}

func float64Pointer(value float64) *float64 {
	return &value
}

func cloneMetricFloat(value *float64) *float64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func formatMetricFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func formatOptionalMetricFloat(value *float64) string {
	if value == nil {
		return "not configured"
	}
	return formatMetricFloat(*value)
}

func goalMetricProgressText(metric *goalmetricsmodule.GoalMetric) string {
	progress := metric.Progress()

	if progress.NeedsConfiguration {
		return "needs configuration"
	}
	if progress.Percentage != nil {
		if progress.Satisfied {
			return fmt.Sprintf("%.1f%% (target met)", *progress.Percentage)
		}
		return fmt.Sprintf("%.1f%%", *progress.Percentage)
	}

	switch progress.MaintainState {
	case domain.MaintainStateWithinRange:
		return "within range"
	case domain.MaintainStateBelowRange:
		return "below range"
	case domain.MaintainStateAboveRange:
		return "above range"
	case domain.MaintainStateNeedsConfiguration:
		return "needs configuration"
	default:
		return "not available"
	}
}

func printGoalMetricList(output io.Writer, metrics []*goalmetricsmodule.GoalMetric) error {
	if len(metrics) == 0 {
		_, err := fmt.Fprintln(output, "No goal metrics found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"ID\tNAME\tDIRECTION\tCURRENT\tTARGET\tUNIT\tPROGRESS\tREVISION",
	); err != nil {
		return err
	}

	for _, metric := range metrics {
		if metric == nil {
			return errors.New("cannot print nil goal metric")
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\n",
			metric.ID().String(),
			metric.Name(),
			metric.Direction(),
			formatMetricFloat(metric.CurrentValue()),
			formatMetricFloat(metric.TargetValue()),
			metric.Unit(),
			goalMetricProgressText(metric),
			metric.Revision(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printGoalMetric(output io.Writer, metric *goalmetricsmodule.GoalMetric) error {
	if metric == nil {
		return errors.New("cannot print nil goal metric")
	}

	progress := metric.Progress()

	_, err := fmt.Fprintf(
		output,
		"\nID:                 %s\n"+
			"Goal ID:            %s\n"+
			"Name:               %s\n"+
			"Direction:          %s\n"+
			"Baseline:           %s\n"+
			"Current value:      %s\n"+
			"Target value:       %s\n"+
			"Unit:               %s\n"+
			"Maintain minimum:   %s\n"+
			"Maintain maximum:   %s\n"+
			"Progress:           %s\n"+
			"Target satisfied:   %t\n"+
			"Revision:           %d\n"+
			"Created:            %s\n"+
			"Updated:            %s\n\n",
		metric.ID().String(),
		metric.GoalID().String(),
		metric.Name(),
		metric.Direction(),
		formatOptionalMetricFloat(metric.BaselineValue()),
		formatMetricFloat(metric.CurrentValue()),
		formatMetricFloat(metric.TargetValue()),
		metric.Unit(),
		formatOptionalMetricFloat(metric.MaintainMinValue()),
		formatOptionalMetricFloat(metric.MaintainMaxValue()),
		goalMetricProgressText(metric),
		progress.Satisfied,
		metric.Revision(),
		metric.CreatedAt().Format(time.RFC3339),
		metric.UpdatedAt().Format(time.RFC3339),
	)

	return err
}

func printGoalMetricHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Goal Metric Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  goal-metric create --goal-id ID --name NAME --target VALUE --direction DIRECTION [options]")
	fmt.Fprintln(output, "  goal-metric list --goal-id ID [--limit N --offset N]")
	fmt.Fprintln(output, "  goal-metric show ID")
	fmt.Fprintln(output, "  goal-metric update ID --revision N [options]")
	fmt.Fprintln(output, "  goal-metric measure ID --revision N --value VALUE")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Directions:")
	fmt.Fprintln(output, "  increase, decrease, maintain")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Create options:")
	fmt.Fprintln(output, "  --baseline VALUE       Required for increase/decrease metrics")
	fmt.Fprintln(output, "  --current VALUE        Initial measurement; required for maintain metrics")
	fmt.Fprintln(output, "  --maintain-min VALUE   Inclusive lower bound for maintain metrics")
	fmt.Fprintln(output, "  --maintain-max VALUE   Inclusive upper bound for maintain metrics")
	fmt.Fprintln(output, "  --unit TEXT            Measurement unit")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Update options:")
	fmt.Fprintln(output, "  --revision N           Expected current revision (required)")
	fmt.Fprintln(output, "  --baseline VALUE       Set a new baseline")
	fmt.Fprintln(output, "  --clear-baseline       Clear the baseline")
	fmt.Fprintln(output, "  --maintain-min VALUE   Set the lower maintain bound")
	fmt.Fprintln(output, "  --clear-maintain-min   Clear the lower maintain bound")
	fmt.Fprintln(output, "  --maintain-max VALUE   Set the upper maintain bound")
	fmt.Fprintln(output, "  --clear-maintain-max   Clear the upper maintain bound")
}
