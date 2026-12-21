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
	calendarmodule "github.com/ashklucy5/finishline/backend/internal/features/calendar"
	calendardomain "github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultCalendarCLILimit = 50
	maximumCalendarCLILimit = 200
)

func executeCalendar(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printCalendarHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeCalendarCreate(args[1:], options, stdout, stderr)

	case "list":
		return executeCalendarList(args[1:], options, stdout, stderr)

	case "show":
		return executeCalendarShow(args[1:], options, stdout, stderr)

	case "update":
		return executeCalendarUpdate(args[1:], options, stdout, stderr)

	case "archive":
		return executeCalendarArchive(args[1:], options, stdout, stderr)

	case "restore":
		return executeCalendarRestore(args[1:], options, stdout, stderr)

	case "help", "--help", "-h":
		printCalendarHelp(stdout)
		return nil

	default:
		return fmt.Errorf("unknown calendar command %q", args[0])
	}
}

// ------------------------------------------------------------
// CREATE
// ------------------------------------------------------------

func executeCalendarCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newCalendarFlagSet("calendar create", stderr)

	title := fs.String("title", "", "Calendar block title (required)")
	description := fs.String("description", "", "Optional description")
	blockTypeValue := fs.String("type", "", "external_commitment, protected_time, break or unavailable")
	startValue := fs.String("start-at", "", "RFC3339 start timestamp with explicit offset (required)")
	endValue := fs.String("end-at", "", "RFC3339 end timestamp with explicit offset (required)")
	timeZone := fs.String("time-zone", "", "IANA timezone, e.g. Asia/Tokyo (required)")

	parsed, err := parseCalendarFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if err := requireCalendarString(fs, "title", *title); err != nil {
		return err
	}
	if err := requireCalendarString(fs, "type", *blockTypeValue); err != nil {
		return err
	}
	if err := requireCalendarString(fs, "start-at", *startValue); err != nil {
		return err
	}
	if err := requireCalendarString(fs, "end-at", *endValue); err != nil {
		return err
	}
	if err := requireCalendarString(fs, "time-zone", *timeZone); err != nil {
		return err
	}

	blockType, err := parseCalendarBlockType(*blockTypeValue)
	if err != nil {
		return err
	}

	startAt, err := parseCalendarTimestamp(*startValue)
	if err != nil {
		return fmt.Errorf("--start-at: %w", err)
	}

	endAt, err := parseCalendarTimestamp(*endValue)
	if err != nil {
		return fmt.Errorf("--end-at: %w", err)
	}

	if !endAt.After(startAt) {
		return calendardomain.ErrInvalidCalendarBlockWindow
	}

	zone := strings.TrimSpace(*timeZone)
	if _, err := time.LoadLocation(zone); err != nil {
		return fmt.Errorf(
			"%w: %s",
			calendardomain.ErrInvalidCalendarBlockTimeZone,
			zone,
		)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireCalendarService(application)
		if err != nil {
			return err
		}

		block, err := service.CreateCalendarBlock(
			ctx,
			calendarmodule.CreateBlockCommand{
				Title:       strings.TrimSpace(*title),
				Description: strings.TrimSpace(*description),
				BlockType:   blockType,
				Source:      calendardomain.CalendarBlockSourceManual,
				StartAt:     startAt,
				EndAt:       endAt,
				TimeZone:    zone,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(
			stdout,
			"Calendar block created successfully.",
		); err != nil {
			return err
		}

		return printCalendarBlock(stdout, block)
	})
}

// ------------------------------------------------------------
// LIST
// ------------------------------------------------------------

func executeCalendarList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newCalendarFlagSet("calendar list", stderr)

	fromValue := fs.String("from", "", "Optional RFC3339 window start")
	toValue := fs.String("to", "", "Optional RFC3339 window end")
	blockTypeValue := fs.String("type", "", "Optional block type filter")
	includeArchived := fs.Bool("include-archived", false, "Include archived blocks")
	limit := fs.Int("limit", defaultCalendarCLILimit, "Maximum blocks to return (1-200)")
	offset := fs.Int("offset", 0, "Number of blocks to skip")

	parsed, err := parseCalendarFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if *limit < 1 || *limit > maximumCalendarCLILimit {
		return fmt.Errorf(
			"--limit must be between 1 and %d",
			maximumCalendarCLILimit,
		)
	}
	if *offset < 0 {
		return errors.New("--offset cannot be negative")
	}

	if (*fromValue == "") != (*toValue == "") {
		return errors.New("--from and --to must be supplied together")
	}

	var windowStart *time.Time
	var windowEnd *time.Time

	if *fromValue != "" {
		start, err := parseCalendarTimestamp(*fromValue)
		if err != nil {
			return fmt.Errorf("--from: %w", err)
		}

		end, err := parseCalendarTimestamp(*toValue)
		if err != nil {
			return fmt.Errorf("--to: %w", err)
		}

		if !end.After(start) {
			return errors.New("--to must be after --from")
		}

		windowStart = &start
		windowEnd = &end
	}

	var blockType *calendardomain.CalendarBlockType

	if strings.TrimSpace(*blockTypeValue) != "" {
		value, err := parseCalendarBlockType(*blockTypeValue)
		if err != nil {
			return err
		}
		blockType = &value
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireCalendarService(application)
		if err != nil {
			return err
		}

		blocks, err := service.ListCalendarBlocks(
			ctx,
			calendarmodule.ListBlocksQuery{
				WindowStart:     windowStart,
				WindowEnd:       windowEnd,
				BlockType:       blockType,
				IncludeArchived: *includeArchived,
				Limit:           *limit,
				Offset:          *offset,
			},
		)
		if err != nil {
			return err
		}

		return printCalendarBlocks(stdout, blocks)
	})
}

// ------------------------------------------------------------
// SHOW
// ------------------------------------------------------------

func executeCalendarShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	blockID, parsed, err := parseCalendarEntityID(
		args,
		stderr,
		"calendar show",
	)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireCalendarService(application)
		if err != nil {
			return err
		}

		block, err := service.GetCalendarBlock(ctx, blockID)
		if err != nil {
			return err
		}

		return printCalendarBlock(stdout, block)
	})
}

// ------------------------------------------------------------
// UPDATE
// ------------------------------------------------------------

func executeCalendarUpdate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newCalendarFlagSet("calendar update", stderr)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current revision (required)",
	)
	title := fs.String("title", "", "New title")
	description := fs.String("description", "", "New description; an empty value clears it")
	blockTypeValue := fs.String("type", "", "New block type")
	startValue := fs.String("start-at", "", "New RFC3339 start timestamp")
	endValue := fs.String("end-at", "", "New RFC3339 end timestamp")
	timeZone := fs.String("time-zone", "", "New IANA timezone")

	blockID, parsed, err := parseCalendarEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if err := requireCalendarRevision(fs, *revision); err != nil {
		return err
	}

	hasChanges := false

	for _, name := range []string{
		"title",
		"description",
		"type",
		"start-at",
		"end-at",
		"time-zone",
	} {
		if calendarFlagWasSet(fs, name) {
			hasChanges = true
		}
	}

	if !hasChanges {
		return errors.New(
			"calendar update requires at least one mutable field",
		)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireCalendarService(application)
		if err != nil {
			return err
		}

		current, err := service.GetCalendarBlock(ctx, blockID)
		if err != nil {
			return err
		}

		params := calendarmodule.UpdateBlockCommand{
			BlockID:          blockID,
			ExpectedRevision: *revision,
			Title:            current.Title(),
			Description:      current.Description(),
			BlockType:        current.BlockType(),
			Source:           current.Source(),
			StartAt:          current.StartAt(),
			EndAt:            current.EndAt(),
			TimeZone:         current.TimeZone(),
		}

		if calendarFlagWasSet(fs, "title") {
			params.Title = *title
		}

		if calendarFlagWasSet(fs, "description") {
			params.Description = *description
		}

		if calendarFlagWasSet(fs, "type") {
			value, err := parseCalendarBlockType(*blockTypeValue)
			if err != nil {
				return err
			}
			params.BlockType = value
		}

		if calendarFlagWasSet(fs, "start-at") {
			value, err := parseCalendarTimestamp(*startValue)
			if err != nil {
				return fmt.Errorf("--start-at: %w", err)
			}
			params.StartAt = value
		}

		if calendarFlagWasSet(fs, "end-at") {
			value, err := parseCalendarTimestamp(*endValue)
			if err != nil {
				return fmt.Errorf("--end-at: %w", err)
			}
			params.EndAt = value
		}

		if calendarFlagWasSet(fs, "time-zone") {
			params.TimeZone = strings.TrimSpace(*timeZone)
		}

		if _, err := time.LoadLocation(params.TimeZone); err != nil {
			return fmt.Errorf(
				"%w: %s",
				calendardomain.ErrInvalidCalendarBlockTimeZone,
				params.TimeZone,
			)
		}

		if !params.EndAt.After(params.StartAt) {
			return calendardomain.ErrInvalidCalendarBlockWindow
		}

		block, err := service.UpdateCalendarBlock(ctx, params)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(
			stdout,
			"Calendar block updated successfully.",
		); err != nil {
			return err
		}

		return printCalendarBlock(stdout, block)
	})
}

// ------------------------------------------------------------
// ARCHIVE
// ------------------------------------------------------------

func executeCalendarArchive(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newCalendarFlagSet("calendar archive", stderr)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current revision (required)",
	)

	blockID, parsed, err := parseCalendarEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if err := requireCalendarRevision(fs, *revision); err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireCalendarService(application)
		if err != nil {
			return err
		}

		block, err := service.ArchiveCalendarBlock(
			ctx,
			calendarmodule.ArchiveBlockCommand{
				BlockID:          blockID,
				ExpectedRevision: *revision,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(
			stdout,
			"Calendar block archived successfully.",
		); err != nil {
			return err
		}

		return printCalendarBlock(stdout, block)
	})
}

// ------------------------------------------------------------
// RESTORE
// ------------------------------------------------------------

func executeCalendarRestore(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newCalendarFlagSet("calendar restore", stderr)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current revision (required)",
	)

	blockID, parsed, err := parseCalendarEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if err := requireCalendarRevision(fs, *revision); err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service, err := requireCalendarService(application)
		if err != nil {
			return err
		}

		block, err := service.RestoreCalendarBlock(
			ctx,
			calendarmodule.RestoreBlockCommand{
				BlockID:          blockID,
				ExpectedRevision: *revision,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(
			stdout,
			"Calendar block restored successfully.",
		); err != nil {
			return err
		}

		return printCalendarBlock(stdout, block)
	})
}

// ------------------------------------------------------------
// SHARED VALIDATION
// ------------------------------------------------------------

func requireCalendarService(
	application *app.Application,
) (calendarmodule.Service, error) {
	if application == nil {
		return nil, errors.New("application is required")
	}

	service := application.Calendar()
	if service == nil {
		return nil, errors.New("Calendar service is not initialized")
	}

	return service, nil
}

func newCalendarFlagSet(
	name string,
	output io.Writer,
) *flag.FlagSet {
	if output == nil {
		output = io.Discard
	}

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(output)
	fs.Usage = func() {
		fmt.Fprintf(
			output,
			"Usage: finishline %s [options]\n\nOptions:\n",
			name,
		)
		fs.PrintDefaults()
	}

	return fs
}

func parseCalendarFlags(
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
			"%s does not accept extra positional arguments",
			fs.Name(),
		)
	}

	return true, nil
}

func requireCalendarString(
	fs *flag.FlagSet,
	name string,
	value string,
) error {
	if !calendarFlagWasSet(fs, name) ||
		strings.TrimSpace(value) == "" {
		return fmt.Errorf("--%s is required", name)
	}

	return nil
}

func calendarFlagWasSet(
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

func requireCalendarRevision(
	fs *flag.FlagSet,
	revision int64,
) error {
	if !calendarFlagWasSet(fs, "revision") {
		return errors.New("--revision is required")
	}
	if revision < 1 {
		return errors.New("--revision must be positive")
	}

	return nil
}

func parseCalendarBlockType(
	value string,
) (calendardomain.CalendarBlockType, error) {
	blockType := calendardomain.CalendarBlockType(
		strings.TrimSpace(value),
	)

	if !blockType.IsValid() {
		return "", fmt.Errorf(
			"invalid calendar block type %q; use external_commitment, protected_time, break or unavailable",
			value,
		)
	}

	return blockType, nil
}

// Calendar CLI timestamps must contain an explicit UTC offset.
// The supplied IANA timezone is used for local display, not to guess
// an ambiguous or nonexistent local timestamp.
func parseCalendarTimestamp(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, errors.New("timestamp is required")
	}

	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf(
			"timestamp must use RFC3339 with an explicit UTC offset, e.g. 2026-12-10T09:00:00+09:00: %w",
			err,
		)
	}

	return parsed.UTC(), nil
}

func parseCalendarEntityID(
	args []string,
	output io.Writer,
	command string,
) (id.UUID, bool, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return id.UUID{}, false, fmt.Errorf(
			"%s requires a calendar block ID",
			command,
		)
	}

	blockID, err := id.Parse(strings.TrimSpace(args[0]))
	if err != nil {
		return id.UUID{}, false, fmt.Errorf(
			"invalid calendar block ID: %w",
			err,
		)
	}

	fs := newCalendarFlagSet(command, output)
	parsed, err := parseCalendarFlags(fs, args[1:])
	if err != nil || !parsed {
		return id.UUID{}, parsed, err
	}

	return blockID, true, nil
}

func parseCalendarEntityFlags(
	fs *flag.FlagSet,
	args []string,
) (id.UUID, bool, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return id.UUID{}, false, fmt.Errorf(
			"%s requires a calendar block ID",
			fs.Name(),
		)
	}

	blockID, err := id.Parse(strings.TrimSpace(args[0]))
	if err != nil {
		return id.UUID{}, false, fmt.Errorf(
			"invalid calendar block ID: %w",
			err,
		)
	}

	parsed, err := parseCalendarFlags(fs, args[1:])
	if err != nil || !parsed {
		return id.UUID{}, parsed, err
	}

	return blockID, true, nil
}

// ------------------------------------------------------------
// OUTPUT
// ------------------------------------------------------------

func calendarLocalTimestamp(
	value time.Time,
	timeZone string,
) (string, error) {
	location, err := time.LoadLocation(timeZone)
	if err != nil {
		return "", fmt.Errorf(
			"%w: %s",
			calendardomain.ErrInvalidCalendarBlockTimeZone,
			timeZone,
		)
	}

	return value.In(location).Format(time.RFC3339Nano), nil
}

func printCalendarBlock(
	output io.Writer,
	block *calendarmodule.Block,
) error {
	if block == nil {
		return errors.New("cannot print nil calendar block")
	}

	startLocal, err := calendarLocalTimestamp(
		block.StartAt(),
		block.TimeZone(),
	)
	if err != nil {
		return err
	}

	endLocal, err := calendarLocalTimestamp(
		block.EndAt(),
		block.TimeZone(),
	)
	if err != nil {
		return err
	}

	status := "active"
	if block.IsArchived() {
		status = "archived"
	}

	_, err = fmt.Fprintf(
		output,
		"\nID:               %s\n"+
			"Title:            %s\n"+
			"Description:      %s\n"+
			"Type:             %s\n"+
			"Source:           %s\n"+
			"Start (local):    %s\n"+
			"End (local):      %s\n"+
			"Time zone:        %s\n"+
			"Start (UTC):      %s\n"+
			"End (UTC):        %s\n"+
			"Duration:         %s\n"+
			"Status:           %s\n"+
			"Revision:         %d\n"+
			"Created:          %s\n"+
			"Updated:          %s\n\n",
		block.ID().String(),
		calendarSingleLine(block.Title()),
		calendarSingleLine(block.Description()),
		block.BlockType(),
		block.Source(),
		startLocal,
		endLocal,
		block.TimeZone(),
		block.StartAt().UTC().Format(time.RFC3339Nano),
		block.EndAt().UTC().Format(time.RFC3339Nano),
		block.Duration(),
		status,
		block.Revision(),
		block.CreatedAt().UTC().Format(time.RFC3339Nano),
		block.UpdatedAt().UTC().Format(time.RFC3339Nano),
	)

	return err
}

func printCalendarBlocks(
	output io.Writer,
	blocks []*calendarmodule.Block,
) error {
	if len(blocks) == 0 {
		_, err := fmt.Fprintln(output, "No calendar blocks found.")
		return err
	}

	writer := tabwriter.NewWriter(
		output,
		0,
		4,
		2,
		' ',
		0,
	)

	if _, err := fmt.Fprintln(
		writer,
		"BLOCK ID\tTYPE\tTITLE\tSTART (LOCAL)\tEND (LOCAL)\tTIME ZONE\tSTATUS\tREVISION",
	); err != nil {
		return err
	}

	for _, block := range blocks {
		if block == nil {
			return errors.New("Calendar service returned a nil block")
		}

		startLocal, err := calendarLocalTimestamp(
			block.StartAt(),
			block.TimeZone(),
		)
		if err != nil {
			return err
		}

		endLocal, err := calendarLocalTimestamp(
			block.EndAt(),
			block.TimeZone(),
		)
		if err != nil {
			return err
		}

		status := "active"
		if block.IsArchived() {
			status = "archived"
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\n",
			block.ID().String(),
			block.BlockType(),
			calendarSingleLine(block.Title()),
			startLocal,
			endLocal,
			block.TimeZone(),
			status,
			block.Revision(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func calendarSingleLine(value string) string {
	replacer := strings.NewReplacer(
		"\t", " ",
		"\r", " ",
		"\n", " ",
	)

	return replacer.Replace(value)
}

func printCalendarHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Calendar Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Create:")
	fmt.Fprintln(output, "  calendar create --title TITLE --type TYPE --start-at RFC3339 --end-at RFC3339 --time-zone IANA_ZONE [--description TEXT]")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "List:")
	fmt.Fprintln(output, "  calendar list [--from RFC3339 --to RFC3339] [--type TYPE] [--include-archived] [--limit N] [--offset N]")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Show:")
	fmt.Fprintln(output, "  calendar show BLOCK_ID")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Update:")
	fmt.Fprintln(output, "  calendar update BLOCK_ID --revision N [--title TITLE] [--description TEXT] [--type TYPE] [--start-at RFC3339] [--end-at RFC3339] [--time-zone IANA_ZONE]")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Archive:")
	fmt.Fprintln(output, "  calendar archive BLOCK_ID --revision N")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Restore:")
	fmt.Fprintln(output, "  calendar restore BLOCK_ID --revision N")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Supported types:")
	fmt.Fprintln(output, "  external_commitment")
	fmt.Fprintln(output, "  protected_time")
	fmt.Fprintln(output, "  break")
	fmt.Fprintln(output, "  unavailable")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Timestamps must use RFC3339 with an explicit UTC offset.")
	fmt.Fprintln(output, "Use an IANA timezone such as Asia/Tokyo for local display and daylight-saving rules.")
	fmt.Fprintln(output, "Intervals use [start, end) semantics; adjacent blocks do not overlap.")
	fmt.Fprintln(output, "Calendar blocks are independent of Tasks and Projects.")
	fmt.Fprintln(output, "Updates, archive and restore require the current revision.")
}
