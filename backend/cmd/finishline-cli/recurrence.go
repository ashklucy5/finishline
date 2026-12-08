package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	recurrencymodule "github.com/ashklucy5/finishline/backend/internal/features/recurrence"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeRecurrence(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printRecurrenceHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeRecurrenceCreate(args[1:], options, stdout, stderr)
	case "list":
		return executeRecurrenceList(args[1:], options, stdout, stderr)
	case "show":
		return executeRecurrenceShow(args[1:], options, stdout, stderr)
	case "pause":
		return executeRecurrenceStatus(args[1:], options, stdout, stderr, "pause")
	case "resume":
		return executeRecurrenceStatus(args[1:], options, stdout, stderr, "resume")
	case "stop":
		return executeRecurrenceStatus(args[1:], options, stdout, stderr, "stop")
	case "generate":
		return executeRecurrenceGenerate(args[1:], options, stdout, stderr)
	case "occurrences":
		return executeRecurrenceOccurrences(args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printRecurrenceHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown recurrence command %q", args[0])
	}
}

func executeRecurrenceCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newRecurrenceFlagSet("recurrence create", stderr)

	templateTaskIDValue := fs.String("template-task-id", "", "Template Task UUID (required)")
	frequencyValue := fs.String("frequency", "", "daily, weekly or monthly (required)")
	intervalValue := fs.Int("interval", 1, "Recurrence interval")
	weekdaysValue := fs.String("weekdays", "", "Weekly weekdays, e.g. mon,wed,fri")
	dayOfMonthValue := fs.Int("day-of-month", 0, "Monthly day of month, 1-31")
	startDateValue := fs.String("start-date", "", "First local calendar date YYYY-MM-DD (required)")
	localTimeValue := fs.String("local-time", "", "Local wall-clock time HH:MM (required)")
	timeZoneValue := fs.String("time-zone", "", "IANA time zone, e.g. Asia/Tokyo (required)")
	endDateValue := fs.String("end-date", "", "Optional final local date YYYY-MM-DD")
	maxOccurrencesValue := fs.Int("max-occurrences", 0, "Optional maximum number of occurrences")

	parsed, err := parseRecurrenceFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	templateTaskID, err := parseRecurrenceRequiredID(*templateTaskIDValue, "template-task")
	if err != nil {
		return err
	}

	if strings.TrimSpace(*frequencyValue) == "" {
		return errors.New("--frequency is required")
	}
	if strings.TrimSpace(*startDateValue) == "" {
		return errors.New("--start-date is required")
	}
	if strings.TrimSpace(*localTimeValue) == "" {
		return errors.New("--local-time is required")
	}
	if strings.TrimSpace(*timeZoneValue) == "" {
		return errors.New("--time-zone is required; use an IANA time zone")
	}

	weekdays, err := parseRecurrenceWeekdays(*weekdaysValue)
	if err != nil {
		return err
	}

	var endDate *string
	if strings.TrimSpace(*endDateValue) != "" {
		value := strings.TrimSpace(*endDateValue)
		endDate = &value
	}

	var maxOccurrences *int
	if recurrenceFlagWasSet(fs, "max-occurrences") {
		value := *maxOccurrencesValue
		maxOccurrences = &value
	}

	rule := domain.RecurrenceRule{
		Frequency:  domain.RecurrenceFrequency(strings.ToLower(strings.TrimSpace(*frequencyValue))),
		Interval:   *intervalValue,
		Weekdays:   weekdays,
		DayOfMonth: *dayOfMonthValue,
	}

	schedule := domain.RecurrenceSchedule{
		StartDate:      strings.TrimSpace(*startDateValue),
		LocalTime:      strings.TrimSpace(*localTimeValue),
		TimeZone:       strings.TrimSpace(*timeZoneValue),
		EndDate:        endDate,
		MaxOccurrences: maxOccurrences,
	}

	if err := schedule.Validate(rule); err != nil {
		return err
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		series, err := application.Recurrence().CreateSeries(
			ctx,
			recurrencymodule.CreateSeriesCommand{
				TemplateTaskID: templateTaskID,
				Rule:           rule,
				Schedule:       schedule,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Recurrence series created successfully."); err != nil {
			return err
		}

		return printRecurrenceSeries(stdout, series)
	})
}

func executeRecurrenceList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newRecurrenceFlagSet("recurrence list", stderr)

	parsed, err := parseRecurrenceFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		series, err := application.Recurrence().ListSeries(ctx)
		if err != nil {
			return err
		}

		return printRecurrenceSeriesList(stdout, series)
	})
}

func executeRecurrenceShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	seriesID, parsed, err := parseRecurrenceEntityID(
		args,
		stderr,
		"recurrence show",
	)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		series, err := application.Recurrence().GetSeries(ctx, seriesID)
		if err != nil {
			return err
		}

		return printRecurrenceSeries(stdout, series)
	})
}

func executeRecurrenceStatus(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
	action string,
) error {
	fs := newRecurrenceFlagSet("recurrence "+action, stderr)
	revision := fs.Int64("revision", 0, "Expected series revision (required)")

	seriesID, parsed, err := parseRecurrenceEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if err := requireRecurrenceRevision(fs, *revision); err != nil {
		return err
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		command := recurrencymodule.SeriesCommand{
			SeriesID:         seriesID,
			ExpectedRevision: *revision,
		}

		var series *recurrencymodule.Series

		switch action {
		case "pause":
			series, err = application.Recurrence().PauseSeries(ctx, command)
		case "resume":
			series, err = application.Recurrence().ResumeSeries(ctx, command)
		case "stop":
			series, err = application.Recurrence().StopSeries(ctx, command)
		}

		if err != nil {
			return err
		}

		statusLabel := map[string]string{
			"pause":  "paused",
			"resume": "resumed",
			"stop":   "stopped",
		}[action]

		if _, err := fmt.Fprintf(stdout, "Recurrence series %s successfully.\n", statusLabel); err != nil {
			return err
		}

		return printRecurrenceSeries(stdout, series)
	})
}

func executeRecurrenceGenerate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newRecurrenceFlagSet("recurrence generate", stderr)

	seriesIDValue := fs.String("series-id", "", "Recurrence series UUID (required)")
	revision := fs.Int64("revision", 0, "Expected series revision (required)")
	occurrenceKey := fs.String("occurrence-key", "", "Optional intended local occurrence key YYYY-MM-DDTHH:MM; defaults to the next occurrence")

	parsed, err := parseRecurrenceFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	seriesID, err := parseRecurrenceRequiredID(*seriesIDValue, "series")
	if err != nil {
		return err
	}

	if err := requireRecurrenceRevision(fs, *revision); err != nil {
		return err
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		service := application.Recurrence()

		series, err := service.GetSeries(ctx, seriesID)
		if err != nil {
			return err
		}

		key := strings.TrimSpace(*occurrenceKey)
		if key == "" {
			key = series.NextOccurrenceKey()
		}
		if key == "" {
			return domain.ErrSeriesExhausted
		}

		occurrence, created, err := service.GenerateOccurrence(
			ctx,
			recurrencymodule.GenerateOccurrenceCommand{
				SeriesID:         seriesID,
				OccurrenceKey:    key,
				ExpectedRevision: *revision,
			},
		)
		if err != nil {
			return err
		}

		if created {
			if _, err := fmt.Fprintln(stdout, "Recurrence occurrence generated successfully."); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintln(stdout, "Occurrence already exists; returning the original Task."); err != nil {
				return err
			}
		}

		return printRecurrenceOccurrence(stdout, occurrence)
	})
}

func executeRecurrenceOccurrences(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	seriesID, parsed, err := parseRecurrenceEntityID(
		args,
		stderr,
		"recurrence occurrences",
	)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		occurrences, err := application.Recurrence().ListOccurrences(ctx, seriesID)
		if err != nil {
			return err
		}

		return printRecurrenceOccurrences(stdout, occurrences)
	})
}

// ------------------------------------------------------------
// Flag and argument helpers
// ------------------------------------------------------------

func newRecurrenceFlagSet(name string, output io.Writer) *flag.FlagSet {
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

func parseRecurrenceFlags(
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
		return false, fmt.Errorf(
			"%s does not accept positional arguments",
			fs.Name(),
		)
	}

	return true, nil
}

func parseRecurrenceEntityID(
	args []string,
	output io.Writer,
	command string,
) (id.UUID, bool, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return id.UUID{}, false, fmt.Errorf(
			"%s requires a series ID as its first argument",
			command,
		)
	}

	seriesID, err := id.Parse(args[0])
	if err != nil {
		return id.UUID{}, false, fmt.Errorf(
			"invalid recurrence series ID: %w",
			err,
		)
	}

	fs := newRecurrenceFlagSet(command, output)

	parsed, err := parseRecurrenceFlags(fs, args[1:])
	if err != nil || !parsed {
		return id.UUID{}, parsed, err
	}

	return seriesID, true, nil
}

func parseRecurrenceEntityFlags(
	fs *flag.FlagSet,
	args []string,
) (id.UUID, bool, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return id.UUID{}, false, fmt.Errorf(
			"%s requires a series ID as its first argument",
			fs.Name(),
		)
	}

	seriesID, err := id.Parse(args[0])
	if err != nil {
		return id.UUID{}, false, fmt.Errorf(
			"invalid recurrence series ID: %w",
			err,
		)
	}

	parsed, err := parseRecurrenceFlags(fs, args[1:])
	if err != nil || !parsed {
		return id.UUID{}, parsed, err
	}

	return seriesID, true, nil
}

func parseRecurrenceRequiredID(
	value string,
	label string,
) (id.UUID, error) {
	if strings.TrimSpace(value) == "" {
		return id.UUID{}, fmt.Errorf("--%s-id is required", label)
	}

	parsed, err := id.Parse(strings.TrimSpace(value))
	if err != nil {
		return id.UUID{}, fmt.Errorf("invalid %s ID: %w", label, err)
	}

	return parsed, nil
}

func requireRecurrenceRevision(
	fs *flag.FlagSet,
	revision int64,
) error {
	if !recurrenceFlagWasSet(fs, "revision") {
		return errors.New("--revision is required")
	}
	if revision < 1 {
		return errors.New("--revision must be positive")
	}

	return nil
}

func recurrenceFlagWasSet(
	fs *flag.FlagSet,
	name string,
) bool {
	found := false

	fs.Visit(func(current *flag.Flag) {
		if current.Name == name {
			found = true
		}
	})

	return found
}

func parseRecurrenceWeekdays(
	value string,
) ([]time.Weekday, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	weekdayMap := map[string]time.Weekday{
		"sun":       time.Sunday,
		"sunday":    time.Sunday,
		"mon":       time.Monday,
		"monday":    time.Monday,
		"tue":       time.Tuesday,
		"tues":      time.Tuesday,
		"tuesday":   time.Tuesday,
		"wed":       time.Wednesday,
		"wednesday": time.Wednesday,
		"thu":       time.Thursday,
		"thur":      time.Thursday,
		"thurs":     time.Thursday,
		"thursday":  time.Thursday,
		"fri":       time.Friday,
		"friday":    time.Friday,
		"sat":       time.Saturday,
		"saturday":  time.Saturday,
	}

	parts := strings.Split(value, ",")
	weekdays := make([]time.Weekday, 0, len(parts))

	for _, part := range parts {
		name := strings.ToLower(strings.TrimSpace(part))

		weekday, ok := weekdayMap[name]
		if !ok {
			return nil, fmt.Errorf(
				"invalid weekday %q; use mon,tue,wed,thu,fri,sat,sun",
				part,
			)
		}

		weekdays = append(weekdays, weekday)
	}

	return weekdays, nil
}

// ------------------------------------------------------------
// Output helpers
// ------------------------------------------------------------

func printRecurrenceSeries(
	output io.Writer,
	series *recurrencymodule.Series,
) error {
	if series == nil {
		return errors.New("cannot print nil recurrence series")
	}

	s := series.Snapshot()

	weekdays := make([]string, 0, len(s.Rule.Weekdays))
	for _, weekday := range s.Rule.Weekdays {
		weekdays = append(weekdays, weekday.String())
	}

	_, err := fmt.Fprintf(
		output,
		"\nID:                  %s\n"+
			"Template Task ID:    %s\n"+
			"Status:              %s\n"+
			"Frequency:           %s\n"+
			"Interval:            %d\n"+
			"Weekdays:            %s\n"+
			"Day of month:        %s\n"+
			"Start date:          %s\n"+
			"Local time:          %s\n"+
			"Time zone:           %s\n"+
			"End date:            %s\n"+
			"Maximum occurrences: %s\n"+
			"Last occurrence:     %s\n"+
			"Next occurrence:     %s\n"+
			"Next generation:     %s\n"+
			"Generated count:     %d\n"+
			"Revision:            %d\n"+
			"Created:             %s\n"+
			"Updated:             %s\n\n",
		s.ID.String(),
		s.TemplateTaskID.String(),
		s.Status,
		s.Rule.Frequency,
		s.Rule.Interval,
		displayRecurrenceValue(strings.Join(weekdays, ", ")),
		displayRecurrenceInt(s.Rule.DayOfMonth),
		s.Schedule.StartDate,
		s.Schedule.LocalTime,
		s.Schedule.TimeZone,
		displayRecurrencePointer(s.Schedule.EndDate),
		displayRecurrenceIntPointer(s.Schedule.MaxOccurrences),
		displayRecurrenceValue(s.LastOccurrenceKey),
		displayRecurrenceValue(s.NextOccurrenceKey),
		displayRecurrenceTime(s.NextGenerationAt),
		s.GeneratedCount,
		s.Revision,
		s.CreatedAt.UTC().Format(time.RFC3339),
		s.UpdatedAt.UTC().Format(time.RFC3339),
	)

	return err
}

func printRecurrenceSeriesList(
	output io.Writer,
	series []*recurrencymodule.Series,
) error {
	if len(series) == 0 {
		_, err := fmt.Fprintln(output, "No recurrence series found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"SERIES ID\tSTATUS\tFREQUENCY\tINTERVAL\tNEXT OCCURRENCE\tGENERATED\tREVISION",
	); err != nil {
		return err
	}

	for _, item := range series {
		if item == nil {
			return errors.New("recurrence service returned nil series")
		}

		s := item.Snapshot()

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%d\t%s\t%d\t%d\n",
			s.ID.String(),
			s.Status,
			s.Rule.Frequency,
			s.Rule.Interval,
			displayRecurrenceValue(s.NextOccurrenceKey),
			s.GeneratedCount,
			s.Revision,
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printRecurrenceOccurrence(
	output io.Writer,
	occurrence *recurrencymodule.Occurrence,
) error {
	if occurrence == nil {
		return errors.New("cannot print nil recurrence occurrence")
	}

	_, err := fmt.Fprintf(
		output,
		"\nSeries ID:    %s\n"+
			"Occurrence:   %s\n"+
			"Task ID:      %s\n"+
			"Sequence:     %d\n"+
			"Scheduled at: %s\n"+
			"Generated at: %s\n\n",
		occurrence.SeriesID.String(),
		occurrence.Key,
		occurrence.TaskID.String(),
		occurrence.Sequence,
		occurrence.ScheduledAt.UTC().Format(time.RFC3339),
		occurrence.GeneratedAt.UTC().Format(time.RFC3339),
	)

	return err
}

func printRecurrenceOccurrences(
	output io.Writer,
	occurrences []*recurrencymodule.Occurrence,
) error {
	if len(occurrences) == 0 {
		_, err := fmt.Fprintln(output, "No occurrences found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"SEQUENCE\tOCCURRENCE KEY\tTASK ID\tSCHEDULED AT\tGENERATED AT",
	); err != nil {
		return err
	}

	for _, occurrence := range occurrences {
		if occurrence == nil {
			return errors.New("recurrence service returned nil occurrence")
		}

		if _, err := fmt.Fprintf(
			writer,
			"%d\t%s\t%s\t%s\t%s\n",
			occurrence.Sequence,
			occurrence.Key,
			occurrence.TaskID.String(),
			occurrence.ScheduledAt.UTC().Format(time.RFC3339),
			occurrence.GeneratedAt.UTC().Format(time.RFC3339),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func displayRecurrenceValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func displayRecurrenceInt(value int) string {
	if value == 0 {
		return "-"
	}
	return strconv.Itoa(value)
}

func displayRecurrencePointer(value *string) string {
	if value == nil {
		return "-"
	}
	return displayRecurrenceValue(*value)
}

func displayRecurrenceIntPointer(value *int) string {
	if value == nil {
		return "-"
	}
	return strconv.Itoa(*value)
}

func displayRecurrenceTime(value *time.Time) string {
	if value == nil {
		return "-"
	}
	return value.UTC().Format(time.RFC3339)
}

func printRecurrenceHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Recurrence Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  recurrence create --template-task-id ID --frequency daily|weekly|monthly --start-date YYYY-MM-DD --local-time HH:MM --time-zone IANA [options]")
	fmt.Fprintln(output, "  recurrence list")
	fmt.Fprintln(output, "  recurrence show SERIES_ID")
	fmt.Fprintln(output, "  recurrence pause SERIES_ID --revision N")
	fmt.Fprintln(output, "  recurrence resume SERIES_ID --revision N")
	fmt.Fprintln(output, "  recurrence stop SERIES_ID --revision N")
	fmt.Fprintln(output, "  recurrence generate --series-id ID --revision N [--occurrence-key YYYY-MM-DDTHH:MM]")
	fmt.Fprintln(output, "  recurrence occurrences SERIES_ID")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Create options:")
	fmt.Fprintln(output, "  --interval N             Repeat every N frequency units (default 1)")
	fmt.Fprintln(output, "  --weekdays mon,wed,fri   Required for weekly recurrence")
	fmt.Fprintln(output, "  --day-of-month N         Required for monthly recurrence (1-31)")
	fmt.Fprintln(output, "  --end-date YYYY-MM-DD    Optional final local date")
	fmt.Fprintln(output, "  --max-occurrences N      Optional maximum occurrence count")
}
