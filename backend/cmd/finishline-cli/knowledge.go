package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/ashklucy5/finishline/backend/internal/app"
	knowledgemodule "github.com/ashklucy5/finishline/backend/internal/features/knowledge"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeKnowledge(args []string, options cliOptions, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printKnowledgeHelp(stdout)
		return nil
	}

	switch args[0] {
	case "note":
		return executeKnowledgeNote(args[1:], options, stdout, stderr)
	case "decision":
		return executeKnowledgeDecision(args[1:], options, stdout, stderr)
	case "attachment":
		return executeKnowledgeAttachment(args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printKnowledgeHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown knowledge command %q", args[0])
	}
}

func executeKnowledgeNote(args []string, options cliOptions, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printKnowledgeNoteHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		fs := newKnowledgeFlagSet("knowledge note create", stderr)
		projectIDValue := fs.String("project-id", "", "Project UUID; mutually exclusive with --task-id")
		taskIDValue := fs.String("task-id", "", "Task UUID; mutually exclusive with --project-id")
		title := fs.String("title", "", "Note title (required)")
		body := fs.String("body", "", "Note content (required)")

		if err := parseKnowledgeFlags(fs, args[1:]); err != nil {
			return err
		}

		projectID, err := parseOptionalKnowledgeID(*projectIDValue, "Project")
		if err != nil {
			return err
		}

		taskID, err := parseOptionalKnowledgeID(*taskIDValue, "Task")
		if err != nil {
			return err
		}

		if (projectID == nil) == (taskID == nil) {
			return errors.New("provide exactly one of --project-id or --task-id")
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			note, err := service.CreateNote(ctx, knowledgemodule.CreateNoteCommand{
				ProjectID: projectID,
				TaskID:    taskID,
				Title:     *title,
				Body:      *body,
			})
			if err != nil {
				return err
			}

			fmt.Fprintln(stdout, "Note created successfully.")
			return printKnowledgeNote(stdout, note)
		})

	case "list":
		fs := newKnowledgeFlagSet("knowledge note list", stderr)
		projectIDValue := fs.String("project-id", "", "Filter by Project UUID")
		taskIDValue := fs.String("task-id", "", "Filter by Task UUID")
		includeArchived := fs.Bool("include-archived", false, "Include archived Notes")
		limit := fs.Int("limit", 50, "Maximum number of results")
		offset := fs.Int("offset", 0, "Result offset")

		if err := parseKnowledgeFlags(fs, args[1:]); err != nil {
			return err
		}

		projectID, err := parseOptionalKnowledgeID(*projectIDValue, "Project")
		if err != nil {
			return err
		}

		taskID, err := parseOptionalKnowledgeID(*taskIDValue, "Task")
		if err != nil {
			return err
		}

		if projectID != nil && taskID != nil {
			return errors.New("--project-id and --task-id cannot be combined")
		}

		var ownerType *knowledgemodule.NoteOwnerType
		var ownerID *id.UUID

		if projectID != nil {
			value := knowledgemodule.NoteOwnerProject
			ownerType, ownerID = &value, projectID
		} else if taskID != nil {
			value := knowledgemodule.NoteOwnerTask
			ownerType, ownerID = &value, taskID
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			notes, err := service.ListNotes(ctx, knowledgemodule.ListNotesQuery{
				OwnerType:       ownerType,
				OwnerID:         ownerID,
				IncludeArchived: *includeArchived,
				Limit:           *limit,
				Offset:          *offset,
			})
			if err != nil {
				return err
			}

			return printKnowledgeNotes(stdout, notes)
		})

	case "show":
		if len(args) != 2 {
			return errors.New("usage: knowledge note show NOTE_ID")
		}

		noteID, err := id.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid Note ID: %w", err)
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			note, err := service.GetNote(ctx, noteID)
			if err != nil {
				return err
			}

			if err := printKnowledgeNote(stdout, note); err != nil {
				return err
			}

			attachments, err := service.ListAttachments(
				ctx,
				knowledgemodule.ListAttachmentsQuery{NoteID: noteID},
			)
			if err != nil {
				return err
			}

			return printKnowledgeAttachments(stdout, attachments)
		})

	case "update":
		if len(args) < 2 {
			return errors.New(
				"usage: knowledge note update NOTE_ID --revision N --title TEXT --body TEXT",
			)
		}

		noteID, err := id.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid Note ID: %w", err)
		}

		fs := newKnowledgeFlagSet("knowledge note update", stderr)
		revision := fs.Int64("revision", 0, "Expected current Note revision (required)")
		title := fs.String("title", "", "New Note title; omitted values are preserved")
		body := fs.String("body", "", "New Note content; omitted values are preserved")

		if err := parseKnowledgeFlags(fs, args[2:]); err != nil {
			return err
		}

		if *revision < 1 {
			return errors.New("--revision must be a positive integer")
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			current, err := service.GetNote(ctx, noteID)
			if err != nil {
				return err
			}

			nextTitle, nextBody := *title, *body

			if nextTitle == "" {
				nextTitle = current.Title()
			}
			if nextBody == "" {
				nextBody = current.Body()
			}

			note, err := service.UpdateNote(ctx, knowledgemodule.UpdateNoteCommand{
				NoteID:           noteID,
				ExpectedRevision: *revision,
				Title:            nextTitle,
				Body:             nextBody,
			})
			if err != nil {
				return err
			}

			fmt.Fprintln(stdout, "Note updated successfully.")
			return printKnowledgeNote(stdout, note)
		})

	case "archive", "restore":
		if len(args) != 2 {
			return fmt.Errorf("usage: knowledge note %s NOTE_ID", args[0])
		}

		noteID, err := id.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid Note ID: %w", err)
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			var note *knowledgemodule.Note

			if args[0] == "archive" {
				note, err = service.ArchiveNote(
					ctx,
					knowledgemodule.NoteIDQuery{NoteID: noteID},
				)
			} else {
				note, err = service.RestoreNote(
					ctx,
					knowledgemodule.NoteIDQuery{NoteID: noteID},
				)
			}

			if err != nil {
				return err
			}

			fmt.Fprintf(stdout, "Note %s successfully.\n", args[0]+"d")
			return printKnowledgeNote(stdout, note)
		})

	default:
		return fmt.Errorf("unknown knowledge note command %q", args[0])
	}
}

func executeKnowledgeDecision(args []string, options cliOptions, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printKnowledgeDecisionHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		fs := newKnowledgeFlagSet("knowledge decision create", stderr)
		projectIDValue := fs.String("project-id", "", "Project UUID (required)")
		title := fs.String("title", "", "Decision title (required)")
		contextText := fs.String("context", "", "Background context")
		decisionText := fs.String("decision", "", "Decision made (required)")
		rationale := fs.String("rationale", "", "Reasoning behind the decision (required)")
		consequences := fs.String("consequences", "", "Expected consequences")

		if err := parseKnowledgeFlags(fs, args[1:]); err != nil {
			return err
		}

		projectID, err := parseRequiredKnowledgeID(*projectIDValue, "Project")
		if err != nil {
			return err
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			decision, err := service.CreateProjectDecision(
				ctx,
				knowledgemodule.CreateProjectDecisionCommand{
					ProjectID:    projectID,
					Title:        *title,
					Context:      *contextText,
					Decision:     *decisionText,
					Rationale:    *rationale,
					Consequences: *consequences,
				},
			)
			if err != nil {
				return err
			}

			fmt.Fprintln(stdout, "Project decision created successfully.")
			return printProjectDecision(stdout, decision)
		})

	case "list":
		fs := newKnowledgeFlagSet("knowledge decision list", stderr)
		projectIDValue := fs.String("project-id", "", "Project UUID (required)")
		includeArchived := fs.Bool("include-archived", false, "Include archived decisions")
		limit := fs.Int("limit", 50, "Maximum number of results")
		offset := fs.Int("offset", 0, "Result offset")

		if err := parseKnowledgeFlags(fs, args[1:]); err != nil {
			return err
		}

		projectID, err := parseRequiredKnowledgeID(*projectIDValue, "Project")
		if err != nil {
			return err
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			decisions, err := service.ListProjectDecisions(
				ctx,
				knowledgemodule.ListProjectDecisionsQuery{
					ProjectID:       projectID,
					IncludeArchived: *includeArchived,
					Limit:           *limit,
					Offset:          *offset,
				},
			)
			if err != nil {
				return err
			}

			return printProjectDecisions(stdout, decisions)
		})

	case "show":
		if len(args) != 2 {
			return errors.New("usage: knowledge decision show DECISION_ID")
		}

		decisionID, err := id.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid Project decision ID: %w", err)
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			decision, err := service.GetProjectDecision(ctx, decisionID)
			if err != nil {
				return err
			}

			return printProjectDecision(stdout, decision)
		})

	case "update":
		if len(args) < 2 {
			return errors.New(
				"usage: knowledge decision update DECISION_ID --revision N --title TEXT --decision TEXT --rationale TEXT",
			)
		}

		decisionID, err := id.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid Project decision ID: %w", err)
		}

		fs := newKnowledgeFlagSet("knowledge decision update", stderr)
		revision := fs.Int64("revision", 0, "Expected current decision revision (required)")
		title := fs.String("title", "", "New title")
		contextText := fs.String("context", "", "New context")
		decisionText := fs.String("decision", "", "New decision")
		rationale := fs.String("rationale", "", "New rationale")
		consequences := fs.String("consequences", "", "New consequences")

		if err := parseKnowledgeFlags(fs, args[2:]); err != nil {
			return err
		}

		if *revision < 1 {
			return errors.New("--revision must be a positive integer")
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			current, err := service.GetProjectDecision(ctx, decisionID)
			if err != nil {
				return err
			}

			next := knowledgemodule.UpdateProjectDecisionCommand{
				DecisionID:       decisionID,
				ExpectedRevision: *revision,
				Title:            firstNonEmpty(*title, current.Title()),
				Context:          *contextText,
				Decision:         firstNonEmpty(*decisionText, current.Decision()),
				Rationale:        firstNonEmpty(*rationale, current.Rationale()),
				Consequences:     *consequences,
			}

			if next.Context == "" {
				next.Context = current.Context()
			}
			if next.Consequences == "" {
				next.Consequences = current.Consequences()
			}

			decision, err := service.UpdateProjectDecision(ctx, next)
			if err != nil {
				return err
			}

			fmt.Fprintln(stdout, "Project decision updated successfully.")
			return printProjectDecision(stdout, decision)
		})

	case "archive", "restore":
		if len(args) != 2 {
			return fmt.Errorf("usage: knowledge decision %s DECISION_ID", args[0])
		}

		decisionID, err := id.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid Project decision ID: %w", err)
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			var decision *knowledgemodule.ProjectDecision

			if args[0] == "archive" {
				decision, err = service.ArchiveProjectDecision(
					ctx,
					knowledgemodule.ProjectDecisionIDQuery{DecisionID: decisionID},
				)
			} else {
				decision, err = service.RestoreProjectDecision(
					ctx,
					knowledgemodule.ProjectDecisionIDQuery{DecisionID: decisionID},
				)
			}

			if err != nil {
				return err
			}

			fmt.Fprintf(stdout, "Project decision %sd successfully.\n", args[0])
			return printProjectDecision(stdout, decision)
		})

	default:
		return fmt.Errorf("unknown knowledge decision command %q", args[0])
	}
}

func executeKnowledgeAttachment(args []string, options cliOptions, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printKnowledgeAttachmentHelp(stdout)
		return nil
	}

	switch args[0] {
	case "add":
		fs := newKnowledgeFlagSet("knowledge attachment add", stderr)
		noteIDValue := fs.String("note-id", "", "Note UUID (required)")
		filePath := fs.String("file", "", "Source file path (required)")
		mimeType := fs.String("mime-type", "", "Optional MIME type; inferred from filename when omitted")

		if err := parseKnowledgeFlags(fs, args[1:]); err != nil {
			return err
		}

		noteID, err := parseRequiredKnowledgeID(*noteIDValue, "Note")
		if err != nil {
			return err
		}

		if strings.TrimSpace(*filePath) == "" {
			return errors.New("--file is required")
		}

		file, err := os.Open(*filePath)
		if err != nil {
			return fmt.Errorf("open attachment source: %w", err)
		}
		defer file.Close()

		info, err := file.Stat()
		if err != nil {
			return fmt.Errorf("inspect attachment source: %w", err)
		}
		if !info.Mode().IsRegular() {
			return errors.New("attachment source must be a regular file")
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			attachment, err := service.AddAttachment(
				ctx,
				knowledgemodule.AddAttachmentCommand{
					NoteID:    noteID,
					FileName:  filepath.Base(*filePath),
					MIMEType:  *mimeType,
					SizeBytes: info.Size(),
					Source:    file,
				},
			)
			if err != nil {
				return err
			}

			fmt.Fprintln(stdout, "Encrypted attachment stored successfully.")
			return printKnowledgeAttachment(stdout, attachment)
		})

	case "list":
		fs := newKnowledgeFlagSet("knowledge attachment list", stderr)
		noteIDValue := fs.String("note-id", "", "Note UUID (required)")

		if err := parseKnowledgeFlags(fs, args[1:]); err != nil {
			return err
		}

		noteID, err := parseRequiredKnowledgeID(*noteIDValue, "Note")
		if err != nil {
			return err
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			attachments, err := service.ListAttachments(
				ctx,
				knowledgemodule.ListAttachmentsQuery{NoteID: noteID},
			)
			if err != nil {
				return err
			}

			return printKnowledgeAttachments(stdout, attachments)
		})

	case "delete":
		if len(args) != 2 {
			return errors.New("usage: knowledge attachment delete ATTACHMENT_ID")
		}

		attachmentID, err := id.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid attachment ID: %w", err)
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			if err := service.DeleteAttachment(
				ctx,
				knowledgemodule.AttachmentIDQuery{AttachmentID: attachmentID},
			); err != nil {
				return err
			}

			fmt.Fprintln(stdout, "Encrypted attachment and metadata deleted successfully.")
			return nil
		})

	case "export":
		if len(args) < 2 {
			return errors.New(
				"usage: knowledge attachment export ATTACHMENT_ID --output PATH",
			)
		}

		attachmentID, err := id.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid attachment ID: %w", err)
		}

		fs := newKnowledgeFlagSet("knowledge attachment export", stderr)
		outputPath := fs.String("output", "", "Destination file path (required)")

		if err := parseKnowledgeFlags(fs, args[2:]); err != nil {
			return err
		}

		if strings.TrimSpace(*outputPath) == "" {
			return errors.New("--output is required")
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			if _, err := os.Lstat(*outputPath); err == nil {
				return errors.New("destination already exists; choose a new output path")
			} else if !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("inspect attachment destination: %w", err)
			}

			directory := filepath.Dir(*outputPath)
			if err := os.MkdirAll(directory, 0700); err != nil {
				return fmt.Errorf("create export directory: %w", err)
			}

			temporary, err := os.CreateTemp(directory, ".finishline-attachment-*")
			if err != nil {
				return fmt.Errorf("create temporary attachment export: %w", err)
			}

			temporaryPath := temporary.Name()
			defer os.Remove(temporaryPath)

			if err := temporary.Chmod(0600); err != nil {
				_ = temporary.Close()
				return err
			}

			if err := service.ExportAttachment(
				ctx,
				knowledgemodule.AttachmentIDQuery{AttachmentID: attachmentID},
				temporary,
			); err != nil {
				_ = temporary.Close()
				return err
			}

			if err := temporary.Sync(); err != nil {
				_ = temporary.Close()
				return fmt.Errorf("synchronize exported attachment: %w", err)
			}

			if err := temporary.Close(); err != nil {
				return fmt.Errorf("close exported attachment: %w", err)
			}

			if err := os.Rename(temporaryPath, *outputPath); err != nil {
				return fmt.Errorf("publish exported attachment: %w", err)
			}

			fmt.Fprintf(
				stdout,
				"Attachment exported and checksum verified: %s\n",
				*outputPath,
			)

			return nil
		})

	case "verify":
		if len(args) != 2 {
			return errors.New("usage: knowledge attachment verify ATTACHMENT_ID")
		}

		attachmentID, err := id.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid attachment ID: %w", err)
		}

		return withApplication(options, func(ctx context.Context, application *app.Application) error {
			service, err := requireKnowledge(application)
			if err != nil {
				return err
			}

			if err := service.VerifyAttachment(
				ctx,
				knowledgemodule.AttachmentIDQuery{AttachmentID: attachmentID},
			); err != nil {
				return err
			}

			fmt.Fprintln(
				stdout,
				"Encrypted attachment authentication and SHA-256 verification: PASS",
			)

			return nil
		})

	default:
		return fmt.Errorf("unknown knowledge attachment command %q", args[0])
	}
}

func requireKnowledge(application *app.Application) (knowledgemodule.Service, error) {
	if application == nil || application.Knowledge() == nil {
		return nil, errors.New("Knowledge Management is unavailable")
	}
	return application.Knowledge(), nil
}

func newKnowledgeFlagSet(name string, output io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(output)
	return fs
}

func parseKnowledgeFlags(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if fs.NArg() != 0 {
		return fmt.Errorf(
			"unexpected positional arguments: %s",
			strings.Join(fs.Args(), " "),
		)
	}

	return nil
}

func parseOptionalKnowledgeID(value, label string) (*id.UUID, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	parsed, err := id.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("invalid %s ID: %w", label, err)
	}

	return &parsed, nil
}

func parseRequiredKnowledgeID(value, label string) (id.UUID, error) {
	parsed, err := parseOptionalKnowledgeID(value, label)
	if err != nil {
		return id.UUID{}, err
	}

	if parsed == nil {
		return id.UUID{}, fmt.Errorf(
			"--%s-id is required",
			strings.ToLower(label),
		)
	}

	return *parsed, nil
}

func firstNonEmpty(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func printKnowledgeNote(output io.Writer, note *knowledgemodule.Note) error {
	if note == nil {
		return errors.New("Note is required")
	}

	snapshot := note.Snapshot()

	fmt.Fprintf(output, "Note ID: %s\n", snapshot.ID.String())
	fmt.Fprintf(output, "Owner: %s\n", snapshot.OwnerType)

	if snapshot.ProjectID != nil {
		fmt.Fprintf(output, "Project ID: %s\n", snapshot.ProjectID.String())
	}
	if snapshot.TaskID != nil {
		fmt.Fprintf(output, "Task ID: %s\n", snapshot.TaskID.String())
	}

	fmt.Fprintf(output, "Title: %s\n", snapshot.Title)
	fmt.Fprintf(output, "Revision: %d\n", snapshot.Revision)
	fmt.Fprintf(
		output,
		"Created: %s\n",
		snapshot.CreatedAt.Format("2006-01-02 15:04:05 UTC"),
	)
	fmt.Fprintf(
		output,
		"Updated: %s\n",
		snapshot.UpdatedAt.Format("2006-01-02 15:04:05 UTC"),
	)

	if snapshot.ArchivedAt != nil {
		fmt.Fprintf(
			output,
			"Archived: %s\n",
			snapshot.ArchivedAt.Format("2006-01-02 15:04:05 UTC"),
		)
	}

	fmt.Fprintln(output, "Content:")
	fmt.Fprintln(output, snapshot.Body)

	return nil
}

func printKnowledgeNotes(output io.Writer, notes []*knowledgemodule.Note) error {
	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	fmt.Fprintln(writer, "ID\tOWNER\tOWNER ID\tTITLE\tREVISION\tUPDATED")

	for _, note := range notes {
		ownerID := ""

		if note.ProjectID() != nil {
			ownerID = note.ProjectID().String()
		} else if note.TaskID() != nil {
			ownerID = note.TaskID().String()
		}

		fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%d\t%s\n",
			note.ID().String(),
			note.OwnerType(),
			ownerID,
			note.Title(),
			note.Revision(),
			note.UpdatedAt().Format("2006-01-02 15:04"),
		)
	}

	return writer.Flush()
}

func printProjectDecision(output io.Writer, decision *knowledgemodule.ProjectDecision) error {
	if decision == nil {
		return errors.New("Project decision is required")
	}

	snapshot := decision.Snapshot()

	fmt.Fprintf(output, "Decision ID: %s\n", snapshot.ID.String())
	fmt.Fprintf(output, "Project ID: %s\n", snapshot.ProjectID.String())
	fmt.Fprintf(output, "Title: %s\n", snapshot.Title)
	fmt.Fprintf(output, "Revision: %d\n", snapshot.Revision)
	fmt.Fprintf(output, "Context: %s\n", snapshot.Context)
	fmt.Fprintf(output, "Decision: %s\n", snapshot.Decision)
	fmt.Fprintf(output, "Rationale: %s\n", snapshot.Rationale)
	fmt.Fprintf(output, "Consequences: %s\n", snapshot.Consequences)

	if snapshot.ArchivedAt != nil {
		fmt.Fprintf(
			output,
			"Archived: %s\n",
			snapshot.ArchivedAt.Format("2006-01-02 15:04:05 UTC"),
		)
	}

	return nil
}

func printProjectDecisions(
	output io.Writer,
	decisions []*knowledgemodule.ProjectDecision,
) error {
	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	fmt.Fprintln(writer, "ID\tTITLE\tREVISION\tUPDATED")

	for _, decision := range decisions {
		fmt.Fprintf(
			writer,
			"%s\t%s\t%d\t%s\n",
			decision.ID().String(),
			decision.Title(),
			decision.Revision(),
			decision.UpdatedAt().Format("2006-01-02 15:04"),
		)
	}

	return writer.Flush()
}

func printKnowledgeAttachment(
	output io.Writer,
	attachment *knowledgemodule.Attachment,
) error {
	if attachment == nil {
		return errors.New("attachment is required")
	}

	fmt.Fprintf(output, "Attachment ID: %s\n", attachment.ID().String())
	fmt.Fprintf(output, "Note ID: %s\n", attachment.NoteID().String())
	fmt.Fprintf(output, "File: %s\n", attachment.FileName())
	fmt.Fprintf(output, "Relative path: %s\n", attachment.RelativePath())
	fmt.Fprintf(output, "MIME type: %s\n", attachment.MIMEType())
	fmt.Fprintf(output, "Size: %d bytes\n", attachment.SizeBytes())
	fmt.Fprintf(output, "SHA-256: %s\n", attachment.SHA256())
	fmt.Fprintf(output, "Encryption version: %d\n", attachment.EncryptionVersion())
	fmt.Fprintf(output, "Lifecycle state: %s\n", attachment.LifecycleState())
	fmt.Fprintf(output, "Revision: %d\n", attachment.Revision())

	return nil
}

func printKnowledgeAttachments(
	output io.Writer,
	attachments []*knowledgemodule.Attachment,
) error {
	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	fmt.Fprintln(writer, "ID\tFILE\tSTATE\tMIME TYPE\tSIZE\tSHA-256")

	for _, attachment := range attachments {
		fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%d\t%s\n",
			attachment.ID().String(),
			attachment.FileName(),
			attachment.LifecycleState(),
			attachment.MIMEType(),
			attachment.SizeBytes(),
			attachment.SHA256(),
		)
	}

	return writer.Flush()
}

func printKnowledgeHelp(output io.Writer) {
	fmt.Fprintln(output, "Knowledge commands:")
	fmt.Fprintln(output, "  knowledge note <create|list|show|update|archive|restore>")
	fmt.Fprintln(output, "  knowledge decision <create|list|show|update|archive|restore>")
	fmt.Fprintln(output, "  knowledge attachment <add|list|export|verify|delete>")
}

func printKnowledgeNoteHelp(output io.Writer) {
	fmt.Fprintln(output, "Note commands:")
	fmt.Fprintln(output, "  knowledge note create --project-id ID|--task-id ID --title TEXT --body TEXT")
	fmt.Fprintln(output, "  knowledge note list [--project-id ID|--task-id ID] [--include-archived]")
	fmt.Fprintln(output, "  knowledge note show NOTE_ID")
	fmt.Fprintln(output, "  knowledge note update NOTE_ID --revision N [--title TEXT] [--body TEXT]")
	fmt.Fprintln(output, "  knowledge note archive NOTE_ID")
	fmt.Fprintln(output, "  knowledge note restore NOTE_ID")
}

func printKnowledgeDecisionHelp(output io.Writer) {
	fmt.Fprintln(output, "Project decision commands:")
	fmt.Fprintln(output, "  knowledge decision create --project-id ID --title TEXT --decision TEXT --rationale TEXT")
	fmt.Fprintln(output, "  knowledge decision list --project-id ID")
	fmt.Fprintln(output, "  knowledge decision show DECISION_ID")
	fmt.Fprintln(output, "  knowledge decision update DECISION_ID --revision N [decision fields]")
	fmt.Fprintln(output, "  knowledge decision archive DECISION_ID")
	fmt.Fprintln(output, "  knowledge decision restore DECISION_ID")
}

func printKnowledgeAttachmentHelp(output io.Writer) {
	fmt.Fprintln(output, "Encrypted attachment commands:")
	fmt.Fprintln(output, "  knowledge attachment add --note-id ID --file PATH [--mime-type TYPE]")
	fmt.Fprintln(output, "  knowledge attachment list --note-id ID")
	fmt.Fprintln(output, "  knowledge attachment export ATTACHMENT_ID --output PATH")
	fmt.Fprintln(output, "  knowledge attachment verify ATTACHMENT_ID")
	fmt.Fprintln(output, "  knowledge attachment delete ATTACHMENT_ID")
}
