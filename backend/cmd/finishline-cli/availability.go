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
	availabilitymodule "github.com/ashklucy5/finishline/backend/internal/features/availability"
	availabilitydomain "github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultAvailabilityPageSize = 50
	maximumAvailabilityPageSize = 200
)

func executeAvailability(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printAvailabilityHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeAvailabilityCreate(args[1:], options, stdout, stderr)
	case "list":
		return executeAvailabilityList(args[1:], options, stdout, stderr)
	case "show":
		return executeAvailabilityShow(args[1:], options, stdout, stderr)
	case "update":
		return executeAvailabilityUpdate(args[1:], options, stdout, stderr)
	case "archive":
		return executeAvailabilityArchive(args[1:], options, stdout, stderr)
	case "restore":
		return executeAvailabilityRestore(args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printAvailabilityHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown availability command %q", args[0])
	}
}

func executeAvailabilityCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newAvailabilityFlagSet("availability create", stderr)

	weekdayValue := fs.String("weekday", "", "Weekday: mon, tue, wed, thu, fri, sat or sun (required)")
	startTime := fs.String("start-time", "", "Local start time HH:MM (required)")
	endTime := fs.String("end-time", "", "Local end time HH:MM (required)")
	timeZone := fs.String("time-zone", "", "IANA time zone, e.g. Asia/Tokyo (required)")
	effectiveFrom := fs.String("effective-from", "", "First effective local date YYYY-MM-DD (required)")
	effectiveUntil := fs.String("effective-until", "", "Optional final effective local date YYYY-MM-DD")

	parsed, err := parseAvailabilityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	weekday, err := parseAvailabilityWeekday(*weekdayValue)
	if err != nil {
		return err
	}
	if strings.TrimSpace(*startTime) == "" {
		return errors.New("--start-time is required")
	}
	if strings.TrimSpace(*endTime) == "" {
		return errors.New("--end-time is required")
	}
	if strings.TrimSpace(*timeZone) == "" {
		return errors.New("--time-zone is required; use an IANA time zone")
	}
	if strings.TrimSpace(*effectiveFrom) == "" {
		return errors.New("--effective-from is required")
	}

	params := availabilitymodule.AvailabilityRuleParams{
		Weekday:        weekday,
		StartTime:      strings.TrimSpace(*startTime),
		EndTime:        strings.TrimSpace(*endTime),
		TimeZone:       strings.TrimSpace(*timeZone),
		EffectiveFrom:  strings.TrimSpace(*effectiveFrom),
		EffectiveUntil: optionalAvailabilityDate(*effectiveUntil),
	}

	if _, err := availabilitydomain.NewAvailabilityRule(params); err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireAvailabilityService(application)
		if err != nil {
			return err
		}

		rule, err := service.CreateAvailabilityRule(
			ctx,
			availabilitymodule.CreateAvailabilityRuleCommand{
				Weekday:        params.Weekday,
				StartTime:      params.StartTime,
				EndTime:        params.EndTime,
				TimeZone:       params.TimeZone,
				EffectiveFrom:  params.EffectiveFrom,
				EffectiveUntil: params.EffectiveUntil,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Availability rule created successfully."); err != nil {
			return err
		}

		return printAvailabilityRule(stdout, rule)
	})
}

func executeAvailabilityList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newAvailabilityFlagSet("availability list", stderr)

	weekdayValue := fs.String("weekday", "", "Optional weekday filter")
	includeArchived := fs.Bool("include-archived", false, "Include archived availability rules")
	limit := fs.Int("limit", defaultAvailabilityPageSize, "Maximum number of rules to return (1-200)")
	offset := fs.Int("offset", 0, "Number of rules to skip")

	parsed, err := parseAvailabilityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if *limit < 1 || *limit > maximumAvailabilityPageSize {
		return fmt.Errorf("--limit must be between 1 and %d", maximumAvailabilityPageSize)
	}
	if *offset < 0 {
		return errors.New("--offset cannot be negative")
	}

	var weekday *time.Weekday
	if strings.TrimSpace(*weekdayValue) != "" {
		value, err := parseAvailabilityWeekday(*weekdayValue)
		if err != nil {
			return err
		}
		weekday = &value
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireAvailabilityService(application)
		if err != nil {
			return err
		}

		rules, err := service.ListAvailabilityRules(
			ctx,
			availabilitymodule.ListAvailabilityRulesQuery{
				Weekday:         weekday,
				IncludeArchived: *includeArchived,
				Limit:           *limit,
				Offset:          *offset,
			},
		)
		if err != nil {
			return err
		}

		return printAvailabilityRules(stdout, rules)
	})
}

func executeAvailabilityShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	ruleID, parsed, err := parseAvailabilityEntityID(
		args,
		stderr,
		"availability show",
	)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireAvailabilityService(application)
		if err != nil {
			return err
		}

		rule, err := service.GetAvailabilityRule(ctx, ruleID)
		if err != nil {
			return err
		}

		return printAvailabilityRule(stdout, rule)
	})
}

func executeAvailabilityUpdate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newAvailabilityFlagSet("availability update", stderr)

	revision := fs.Int64("revision", 0, "Expected current rule revision (required)")
	weekdayValue := fs.String("weekday", "", "Weekday: mon, tue, wed, thu, fri, sat or sun (required)")
	startTime := fs.String("start-time", "", "Local start time HH:MM (required)")
	endTime := fs.String("end-time", "", "Local end time HH:MM (required)")
	timeZone := fs.String("time-zone", "", "IANA time zone (required)")
	effectiveFrom := fs.String("effective-from", "", "First effective local date YYYY-MM-DD (required)")
	effectiveUntil := fs.String("effective-until", "", "Optional final effective date; pass an empty value to clear")

	ruleID, parsed, err := parseAvailabilityEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireAvailabilityRevision(fs, *revision); err != nil {
		return err
	}

	weekday, err := parseAvailabilityWeekday(*weekdayValue)
	if err != nil {
		return err
	}
	if strings.TrimSpace(*startTime) == "" {
		return errors.New("--start-time is required")
	}
	if strings.TrimSpace(*endTime) == "" {
		return errors.New("--end-time is required")
	}
	if strings.TrimSpace(*timeZone) == "" {
		return errors.New("--time-zone is required")
	}
	if strings.TrimSpace(*effectiveFrom) == "" {
		return errors.New("--effective-from is required")
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireAvailabilityService(application)
		if err != nil {
			return err
		}

		current, err := service.GetAvailabilityRule(ctx, ruleID)
		if err != nil {
			return err
		}

		until := current.EffectiveUntil()
		if availabilityFlagWasSet(fs, "effective-until") {
			until = optionalAvailabilityDate(*effectiveUntil)
		}

		params := availabilitymodule.AvailabilityRuleParams{
			Weekday:        weekday,
			StartTime:      strings.TrimSpace(*startTime),
			EndTime:        strings.TrimSpace(*endTime),
			TimeZone:       strings.TrimSpace(*timeZone),
			EffectiveFrom:  strings.TrimSpace(*effectiveFrom),
			EffectiveUntil: until,
		}

		if _, err := availabilitydomain.NewAvailabilityRule(params); err != nil {
			return err
		}

		rule, err := service.UpdateAvailabilityRule(
			ctx,
			availabilitymodule.UpdateAvailabilityRuleCommand{
				RuleID:           ruleID,
				ExpectedRevision: *revision,
				Weekday:          params.Weekday,
				StartTime:        params.StartTime,
				EndTime:          params.EndTime,
				TimeZone:         params.TimeZone,
				EffectiveFrom:    params.EffectiveFrom,
				EffectiveUntil:   params.EffectiveUntil,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Availability rule updated successfully."); err != nil {
			return err
		}

		return printAvailabilityRule(stdout, rule)
	})
}

func executeAvailabilityArchive(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newAvailabilityFlagSet("availability archive", stderr)
	revision := fs.Int64("revision", 0, "Expected current rule revision (required)")

	ruleID, parsed, err := parseAvailabilityEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireAvailabilityRevision(fs, *revision); err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireAvailabilityService(application)
		if err != nil {
			return err
		}

		rule, err := service.ArchiveAvailabilityRule(
			ctx,
			availabilitymodule.ArchiveAvailabilityRuleCommand{
				RuleID:           ruleID,
				ExpectedRevision: *revision,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Availability rule archived successfully."); err != nil {
			return err
		}

		return printAvailabilityRule(stdout, rule)
	})
}

func executeAvailabilityRestore(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newAvailabilityFlagSet("availability restore", stderr)
	revision := fs.Int64("revision", 0, "Expected current rule revision (required)")

	ruleID, parsed, err := parseAvailabilityEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireAvailabilityRevision(fs, *revision); err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireAvailabilityService(application)
		if err != nil {
			return err
		}

		rule, err := service.RestoreAvailabilityRule(
			ctx,
			availabilitymodule.RestoreAvailabilityRuleCommand{
				RuleID:           ruleID,
				ExpectedRevision: *revision,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Availability rule restored successfully."); err != nil {
			return err
		}

		return printAvailabilityRule(stdout, rule)
	})
}

func requireAvailabilityService(
	application *app.Application,
) (availabilitymodule.Service, error) {
	if application == nil {
		return nil, errors.New("application is required")
	}

	service := application.Availability()
	if service == nil {
		return nil, errors.New("Availability service is not initialized")
	}

	return service, nil
}

func newAvailabilityFlagSet(
	name string,
	output io.Writer,
) *flag.FlagSet {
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

func parseAvailabilityFlags(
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

func parseAvailabilityEntityID(
	args []string,
	output io.Writer,
	command string,
) (id.UUID, bool, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return id.UUID{}, false, fmt.Errorf(
			"%s requires an availability rule ID as its first argument",
			command,
		)
	}

	ruleID, err := id.Parse(args[0])
	if err != nil {
		return id.UUID{}, false, fmt.Errorf("invalid availability rule ID: %w", err)
	}

	fs := newAvailabilityFlagSet(command, output)
	parsed, err := parseAvailabilityFlags(fs, args[1:])
	if err != nil || !parsed {
		return id.UUID{}, parsed, err
	}

	return ruleID, true, nil
}

func parseAvailabilityEntityFlags(
	fs *flag.FlagSet,
	args []string,
) (id.UUID, bool, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return id.UUID{}, false, fmt.Errorf(
			"%s requires an availability rule ID as its first argument",
			fs.Name(),
		)
	}

	ruleID, err := id.Parse(args[0])
	if err != nil {
		return id.UUID{}, false, fmt.Errorf("invalid availability rule ID: %w", err)
	}

	parsed, err := parseAvailabilityFlags(fs, args[1:])
	if err != nil || !parsed {
		return id.UUID{}, parsed, err
	}

	return ruleID, true, nil
}

func parseAvailabilityWeekday(value string) (time.Weekday, error) {
	weekdayMap := map[string]time.Weekday{
		"sun": time.Sunday, "sunday": time.Sunday,
		"mon": time.Monday, "monday": time.Monday,
		"tue": time.Tuesday, "tues": time.Tuesday, "tuesday": time.Tuesday,
		"wed": time.Wednesday, "wednesday": time.Wednesday,
		"thu": time.Thursday, "thur": time.Thursday, "thurs": time.Thursday, "thursday": time.Thursday,
		"fri": time.Friday, "friday": time.Friday,
		"sat": time.Saturday, "saturday": time.Saturday,
	}

	name := strings.ToLower(strings.TrimSpace(value))
	if name == "" {
		return time.Sunday, errors.New("--weekday is required")
	}

	weekday, ok := weekdayMap[name]
	if !ok {
		return time.Sunday, fmt.Errorf(
			"invalid weekday %q; use mon,tue,wed,thu,fri,sat,sun",
			value,
		)
	}

	return weekday, nil
}

func requireAvailabilityRevision(
	fs *flag.FlagSet,
	revision int64,
) error {
	if !availabilityFlagWasSet(fs, "revision") {
		return errors.New("--revision is required")
	}
	if revision < 1 {
		return errors.New("--revision must be positive")
	}

	return nil
}

func availabilityFlagWasSet(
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

func optionalAvailabilityDate(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func printAvailabilityRule(
	output io.Writer,
	rule *availabilitymodule.AvailabilityRule,
) error {
	if rule == nil {
		return errors.New("cannot print nil availability rule")
	}

	status := "active"
	if rule.IsArchived() {
		status = "archived"
	}

	_, err := fmt.Fprintf(
		output,
		"\nID:               %s\n"+
			"Weekday:          %s\n"+
			"Local window:     %s-%s\n"+
			"Time zone:        %s\n"+
			"Effective from:   %s\n"+
			"Effective until:  %s\n"+
			"Status:           %s\n"+
			"Revision:         %d\n"+
			"Created:          %s\n"+
			"Updated:          %s\n\n",
		rule.ID().String(),
		rule.Weekday().String(),
		rule.StartTime(),
		rule.EndTime(),
		rule.TimeZone(),
		rule.EffectiveFrom(),
		displayAvailabilityOptionalDate(rule.EffectiveUntil()),
		status,
		rule.Revision(),
		rule.CreatedAt().UTC().Format(time.RFC3339Nano),
		rule.UpdatedAt().UTC().Format(time.RFC3339Nano),
	)

	return err
}

func printAvailabilityRules(
	output io.Writer,
	rules []*availabilitymodule.AvailabilityRule,
) error {
	if len(rules) == 0 {
		_, err := fmt.Fprintln(output, "No availability rules found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"RULE ID\tWEEKDAY\tLOCAL WINDOW\tTIME ZONE\tEFFECTIVE FROM\tEFFECTIVE UNTIL\tSTATUS\tREVISION",
	); err != nil {
		return err
	}

	for _, rule := range rules {
		if rule == nil {
			return errors.New("Availability service returned nil rule")
		}

		status := "active"
		if rule.IsArchived() {
			status = "archived"
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s-%s\t%s\t%s\t%s\t%s\t%d\n",
			rule.ID().String(),
			rule.Weekday().String(),
			rule.StartTime(),
			rule.EndTime(),
			rule.TimeZone(),
			rule.EffectiveFrom(),
			displayAvailabilityOptionalDate(rule.EffectiveUntil()),
			status,
			rule.Revision(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func displayAvailabilityOptionalDate(value *string) string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return "-"
	}
	return *value
}

func printAvailabilityHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Availability Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  availability create --weekday mon --start-time 09:00 --end-time 17:00 --time-zone Asia/Tokyo --effective-from YYYY-MM-DD [--effective-until YYYY-MM-DD]")
	fmt.Fprintln(output, "  availability list [--weekday mon] [--include-archived] [--limit N] [--offset N]")
	fmt.Fprintln(output, "  availability show RULE_ID")
	fmt.Fprintln(output, "  availability update RULE_ID --revision N --weekday mon --start-time 10:00 --end-time 18:00 --time-zone Asia/Tokyo --effective-from YYYY-MM-DD [--effective-until YYYY-MM-DD]")
	fmt.Fprintln(output, "  availability archive RULE_ID --revision N")
	fmt.Fprintln(output, "  availability restore RULE_ID --revision N")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Weekdays accept three-letter or full English names.")
	fmt.Fprintln(output, "Time windows use local wall-clock time in the supplied IANA time zone.")
	fmt.Fprintln(output, "Effective dates are inclusive local calendar dates.")
	fmt.Fprintln(output, "Updates, archive and restore require the current revision.")
}
