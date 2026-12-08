package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newPlanningFlagSet(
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

func parsePlanningFlags(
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

// parsePlanningEntityFlags supports the existing CLI convention:
//
// milestone show ID
// milestone update ID --revision N
//
// The entity ID is extracted before parsing the remaining flags.
func parsePlanningEntityFlags(
	fs *flag.FlagSet,
	args []string,
) (id.UUID, bool, error) {
	if len(args) == 0 {
		return id.UUID{}, false, fmt.Errorf(
			"%s requires an entity ID",
			fs.Name(),
		)
	}

	if strings.HasPrefix(args[0], "-") {
		return id.UUID{}, false, fmt.Errorf(
			"%s requires an entity ID as its first argument",
			fs.Name(),
		)
	}

	entityID, err := id.Parse(args[0])
	if err != nil {
		return id.UUID{}, false, fmt.Errorf(
			"invalid entity ID: %w",
			err,
		)
	}

	parsed, err := parsePlanningFlags(
		fs,
		args[1:],
	)
	if err != nil {
		return id.UUID{}, false, err
	}

	return entityID, parsed, nil
}

func planningFlagWasSet(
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

func parsePlanningDate(
	value string,
) (*time.Time, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, nil
	}

	// Full RFC3339 timestamps are preferred.
	parsed, err := time.Parse(time.RFC3339, value)
	if err == nil {
		result := parsed.UTC()
		return &result, nil
	}

	// Date-only input is interpreted as midnight UTC.
	parsed, dateErr := time.Parse("2006-01-02", value)
	if dateErr == nil {
		result := parsed.UTC()
		return &result, nil
	}

	return nil, fmt.Errorf(
		"invalid date %q: use RFC3339 or YYYY-MM-DD",
		value,
	)
}

func formatPlanningDate(value *time.Time) string {
	if value == nil {
		return "-"
	}

	return value.UTC().Format(time.RFC3339)
}

func formatPlanningDeletedAt(value *time.Time) string {
	if value == nil {
		return "false"
	}

	return value.UTC().Format(time.RFC3339)
}

func printMilestone(
	output io.Writer,
	milestone *projectmodule.Milestone,
) error {
	if milestone == nil {
		return errors.New("cannot print nil milestone")
	}

	snapshot := milestone.Snapshot()

	_, err := fmt.Fprintf(
		output,
		"\nID:          %s\n"+
			"Project ID:  %s\n"+
			"Title:       %s\n"+
			"Description: %s\n"+
			"Target date: %s\n"+
			"Sequence:    %d\n"+
			"Status:      %s\n"+
			"Revision:    %d\n"+
			"Created:     %s\n"+
			"Updated:     %s\n"+
			"Archived:    %t\n"+
			"Archived at: %s\n\n",
		milestone.ID().String(),
		milestone.ProjectID().String(),
		milestone.Title(),
		displayPlanningText(milestone.Description()),
		formatPlanningDate(milestone.TargetAt()),
		milestone.Sequence(),
		milestone.Status(),
		milestone.Revision(),
		milestone.CreatedAt().Format(time.RFC3339),
		milestone.UpdatedAt().Format(time.RFC3339),
		milestone.IsArchived(),
		formatPlanningDeletedAt(snapshot.DeletedAt),
	)

	return err
}

func printMilestones(
	output io.Writer,
	milestones []*projectmodule.Milestone,
) error {
	if len(milestones) == 0 {
		_, err := fmt.Fprintln(output, "No milestones found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"ID\tSEQUENCE\tSTATUS\tTITLE\tTARGET DATE\tREVISION",
	); err != nil {
		return err
	}

	for _, milestone := range milestones {
		if milestone == nil {
			return errors.New("milestone repository returned nil entry")
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%d\t%s\t%s\t%s\t%d\n",
			milestone.ID().String(),
			milestone.Sequence(),
			milestone.Status(),
			milestone.Title(),
			formatPlanningDate(milestone.TargetAt()),
			milestone.Revision(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printDeliverable(
	output io.Writer,
	deliverable *projectmodule.Deliverable,
) error {
	if deliverable == nil {
		return errors.New("cannot print nil deliverable")
	}

	snapshot := deliverable.Snapshot()

	milestoneID := "-"
	if deliverable.MilestoneID() != nil {
		milestoneID = deliverable.MilestoneID().String()
	}

	_, err := fmt.Fprintf(
		output,
		"\nID:                  %s\n"+
			"Project ID:          %s\n"+
			"Milestone ID:        %s\n"+
			"Title:               %s\n"+
			"Acceptance criteria: %s\n"+
			"Status:              %s\n"+
			"Revision:            %d\n"+
			"Created:             %s\n"+
			"Updated:             %s\n"+
			"Archived:            %t\n"+
			"Archived at:         %s\n\n",
		deliverable.ID().String(),
		deliverable.ProjectID().String(),
		milestoneID,
		deliverable.Title(),
		displayPlanningText(deliverable.AcceptanceCriteria()),
		deliverable.Status(),
		deliverable.Revision(),
		deliverable.CreatedAt().Format(time.RFC3339),
		deliverable.UpdatedAt().Format(time.RFC3339),
		deliverable.IsArchived(),
		formatPlanningDeletedAt(snapshot.DeletedAt),
	)

	return err
}

func printDeliverables(
	output io.Writer,
	deliverables []*projectmodule.Deliverable,
) error {
	if len(deliverables) == 0 {
		_, err := fmt.Fprintln(output, "No deliverables found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"ID\tMILESTONE ID\tSTATUS\tTITLE\tREVISION",
	); err != nil {
		return err
	}

	for _, deliverable := range deliverables {
		if deliverable == nil {
			return errors.New("deliverable repository returned nil entry")
		}

		milestoneID := "-"
		if value := deliverable.MilestoneID(); value != nil {
			milestoneID = value.String()
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%d\n",
			deliverable.ID().String(),
			milestoneID,
			deliverable.Status(),
			deliverable.Title(),
			deliverable.Revision(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func displayPlanningText(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}

	return value
}

func requirePlanningRevision(
	fs *flag.FlagSet,
	revision int64,
) error {
	if !planningFlagWasSet(fs, "revision") {
		return errors.New("--revision is required")
	}

	if revision < 1 {
		return errors.New("--revision must be positive")
	}

	return nil
}
