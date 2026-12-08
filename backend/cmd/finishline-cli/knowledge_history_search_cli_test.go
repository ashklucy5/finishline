package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	historymodule "github.com/ashklucy5/finishline/backend/internal/features/history"
	historydomain "github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	knowledgemodule "github.com/ashklucy5/finishline/backend/internal/features/knowledge"
	knowledgedomain "github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	searchmodule "github.com/ashklucy5/finishline/backend/internal/features/search"
	searchdomain "github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeCLIForTest(
	args ...string,
) (string, string, error) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(args, &stdout, &stderr)

	return stdout.String(), stderr.String(), err
}

func newCLITestUUID(t *testing.T) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7()
	if err != nil {
		t.Fatalf("generate test UUID: %v", err)
	}

	return value
}

func assertContains(
	t *testing.T,
	output string,
	expected string,
) {
	t.Helper()

	if !strings.Contains(output, expected) {
		t.Fatalf(
			"output does not contain %q:\n%s",
			expected,
			output,
		)
	}
}

func TestExecuteNewDomainHelp(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected []string
	}{
		{
			name: "Knowledge",
			args: []string{"knowledge"},
			expected: []string{
				"Knowledge commands:",
				"knowledge note",
				"knowledge decision",
				"knowledge attachment",
				"delete",
			},
		},
		{
			name: "Knowledge Notes",
			args: []string{"knowledge", "note"},
			expected: []string{
				"Note commands:",
				"note create",
				"note list",
				"note update",
				"note archive",
				"note restore",
			},
		},
		{
			name: "Knowledge Decisions",
			args: []string{"knowledge", "decision"},
			expected: []string{
				"Project decision commands:",
				"decision create",
				"decision list",
				"decision update",
				"decision archive",
				"decision restore",
			},
		},
		{
			name: "Knowledge Attachments",
			args: []string{"knowledge", "attachment"},
			expected: []string{
				"Encrypted attachment commands:",
				"attachment add",
				"attachment list",
				"attachment export",
				"attachment verify",
				"attachment delete",
			},
		},
		{
			name: "History",
			args: []string{"history"},
			expected: []string{
				"History commands:",
				"history task",
				"history project",
				"Project history includes events from Tasks",
			},
		},
		{
			name: "Search",
			args: []string{"search"},
			expected: []string{
				"Search commands:",
				"search query",
				"search duplicates",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			output, _, err := executeCLIForTest(test.args...)
			if err != nil {
				t.Fatalf("execute help: %v", err)
			}

			for _, expected := range test.expected {
				assertContains(t, output, expected)
			}
		})
	}
}

func TestExecuteKnowledgeValidation(t *testing.T) {
	projectID := newCLITestUUID(t).String()
	taskID := newCLITestUUID(t).String()
	noteID := newCLITestUUID(t).String()

	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name: "Note requires exactly one owner",
			args: []string{
				"knowledge", "note", "create",
				"--title", "Test",
				"--body", "Test content",
			},
			expected: "provide exactly one",
		},
		{
			name: "Note rejects both owners",
			args: []string{
				"knowledge", "note", "create",
				"--project-id", projectID,
				"--task-id", taskID,
				"--title", "Test",
				"--body", "Test content",
			},
			expected: "provide exactly one",
		},
		{
			name: "Note list rejects both owner filters",
			args: []string{
				"knowledge", "note", "list",
				"--project-id", projectID,
				"--task-id", taskID,
			},
			expected: "cannot be combined",
		},
		{
			name: "Note update requires revision",
			args: []string{
				"knowledge", "note", "update", noteID,
				"--title", "Updated",
			},
			expected: "--revision must be a positive integer",
		},
		{
			name: "Decision requires Project ID",
			args: []string{
				"knowledge", "decision", "create",
				"--title", "Test",
				"--decision", "Test decision",
				"--rationale", "Test rationale",
			},
			expected: "--project-id is required",
		},
		{
			name: "Attachment add requires Note ID",
			args: []string{
				"knowledge", "attachment", "add",
				"--file", "test.txt",
			},
			expected: "--note-id is required",
		},
		{
			name: "Attachment delete rejects invalid ID",
			args: []string{
				"knowledge", "attachment", "delete",
				"invalid-id",
			},
			expected: "invalid attachment ID",
		},
		{
			name: "Attachment export requires output",
			args: []string{
				"knowledge", "attachment", "export",
				noteID,
			},
			expected: "--output is required",
		},
		{
			name: "Unknown Knowledge command",
			args: []string{
				"knowledge", "unknown",
			},
			expected: "unknown knowledge command",
		},
		{
			name: "Unknown Note command",
			args: []string{
				"knowledge", "note", "unknown",
			},
			expected: "unknown knowledge note command",
		},
		{
			name: "Unknown Decision command",
			args: []string{
				"knowledge", "decision", "unknown",
			},
			expected: "unknown knowledge decision command",
		},
		{
			name: "Unknown Attachment command",
			args: []string{
				"knowledge", "attachment", "unknown",
			},
			expected: "unknown knowledge attachment command",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, err := executeCLIForTest(test.args...)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if !strings.Contains(err.Error(), test.expected) {
				t.Fatalf(
					"error = %q, want containing %q",
					err,
					test.expected,
				)
			}
		})
	}
}

func TestExecuteHistoryValidation(t *testing.T) {
	validID := newCLITestUUID(t).String()

	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name: "Unknown aggregate",
			args: []string{
				"history", "unknown", validID,
			},
			expected: "unknown history aggregate",
		},
		{
			name: "Missing aggregate ID",
			args: []string{
				"history", "task",
			},
			expected: "usage: history",
		},
		{
			name: "Invalid aggregate ID",
			args: []string{
				"history", "task", "invalid-id",
			},
			expected: "invalid aggregate ID",
		},
		{
			name: "Unexpected positional argument",
			args: []string{
				"history", "project", validID, "unexpected",
			},
			expected: "unexpected positional arguments",
		},
		{
			name: "Invalid pagination",
			args: []string{
				"history", "task", validID,
				"--limit", "invalid",
			},
			expected: "invalid value",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, err := executeCLIForTest(test.args...)

			if err == nil ||
				!strings.Contains(err.Error(), test.expected) {
				t.Fatalf(
					"error = %v, want containing %q",
					err,
					test.expected,
				)
			}
		})
	}
}

func TestExecuteSearchValidation(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name: "Missing query",
			args: []string{
				"search", "query",
			},
			expected: "usage: search query",
		},
		{
			name: "Missing duplicate query",
			args: []string{
				"search", "duplicates",
			},
			expected: "usage: search duplicates",
		},
		{
			name: "Unexpected query argument",
			args: []string{
				"search", "query", "project", "unexpected",
			},
			expected: "unexpected positional arguments",
		},
		{
			name: "Unexpected duplicate argument",
			args: []string{
				"search", "duplicates", "project", "unexpected",
			},
			expected: "unexpected positional arguments",
		},
		{
			name: "Invalid limit",
			args: []string{
				"search", "query", "project",
				"--limit", "invalid",
			},
			expected: "invalid value",
		},
		{
			name: "Unknown search command",
			args: []string{
				"search", "unknown",
			},
			expected: "unknown search command",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, err := executeCLIForTest(test.args...)

			if err == nil ||
				!strings.Contains(err.Error(), test.expected) {
				t.Fatalf(
					"error = %v, want containing %q",
					err,
					test.expected,
				)
			}
		})
	}
}

func TestPrintHistoryEvents(t *testing.T) {
	eventID := newCLITestUUID(t)
	projectID := newCLITestUUID(t)
	now := time.Date(2026, 12, 7, 10, 30, 0, 0, time.UTC)

	event, err := historydomain.Reconstitute(
		historydomain.Snapshot{
			ID:             eventID,
			AggregateType:  historydomain.AggregateProject,
			AggregateID:    projectID,
			EventType:      "project.created",
			EventVersion:   1,
			SourceRevision: 1,
			Payload: json.RawMessage(
				`{"schema_version":1,"title":"CLI test project"}`,
			),
			OccurredAt: now,
		},
	)
	if err != nil {
		t.Fatalf("create History event: %v", err)
	}

	var output bytes.Buffer

	if err := printHistoryEvents(
		&output,
		[]*historymodule.Event{event},
	); err != nil {
		t.Fatalf("printHistoryEvents(): %v", err)
	}

	for _, expected := range []string{
		"OCCURRED AT",
		"EVENT",
		"AGGREGATE",
		"REVISION",
		"project.created",
		projectID.String(),
		"cli test project",
	} {
		if !strings.Contains(
			strings.ToLower(output.String()),
			strings.ToLower(expected),
		) {
			t.Errorf("History output missing %q", expected)
		}
	}
}

func TestPrintSearchResultsAndDuplicates(t *testing.T) {
	projectID := newCLITestUUID(t)
	taskID := newCLITestUUID(t)

	result, err := searchdomain.NewSearchResult(
		searchdomain.EntityTask,
		taskID,
		&projectID,
		"CLI search test Task",
		"CLI search preview",
		"CLI search full content",
		-1.25,
	)
	if err != nil {
		t.Fatalf("NewSearchResult(): %v", err)
	}

	var searchOutput bytes.Buffer

	if err := printSearchResults(
		&searchOutput,
		[]searchmodule.SearchResult{result},
	); err != nil {
		t.Fatalf("printSearchResults(): %v", err)
	}

	for _, expected := range []string{
		"TYPE",
		"ID",
		"TITLE",
		"PREVIEW",
		"task",
		taskID.String(),
		"CLI search test Task",
	} {
		assertContains(t, searchOutput.String(), expected)
	}

	var duplicateOutput bytes.Buffer

	if err := printDuplicateSuggestions(
		&duplicateOutput,
		[]searchmodule.DuplicateSuggestion{
			{
				Result:     result,
				Similarity: 0.875,
			},
		},
	); err != nil {
		t.Fatalf("printDuplicateSuggestions(): %v", err)
	}

	for _, expected := range []string{
		"SIMILARITY",
		"87.5%",
		"CLI search test Task",
	} {
		assertContains(t, duplicateOutput.String(), expected)
	}
}

func TestPrintKnowledgeRecords(t *testing.T) {
	projectID := newCLITestUUID(t)
	noteID := newCLITestUUID(t)
	decisionID := newCLITestUUID(t)
	attachmentID := newCLITestUUID(t)

	now := time.Date(2026, 12, 7, 11, 0, 0, 0, time.UTC)

	note, err := knowledgedomain.NewNote(
		noteID,
		knowledgedomain.NoteCreateParams{
			ProjectID: &projectID,
			Title:     "CLI test Note",
			Body:      "CLI test content",
		},
		now,
	)
	if err != nil {
		t.Fatalf("NewNote(): %v", err)
	}

	decision, err := knowledgedomain.NewProjectDecision(
		decisionID,
		knowledgedomain.ProjectDecisionCreateParams{
			ProjectID:    projectID,
			Title:        "CLI test Decision",
			Context:      "Project context",
			Decision:     "Use modular architecture",
			Rationale:    "Maintainability",
			Consequences: "Clear boundaries",
		},
		now,
	)
	if err != nil {
		t.Fatalf("NewProjectDecision(): %v", err)
	}

	attachment, err := knowledgedomain.NewAttachment(
		attachmentID,
		knowledgedomain.AttachmentCreateParams{
			NoteID:            noteID,
			FileName:          "cli-test.txt",
			RelativePath:      "attachments/" + attachmentID.String() + ".flatt",
			MIMEType:          "text/plain",
			SizeBytes:         128,
			SHA256:            strings.Repeat("a", 64),
			EncryptionVersion: 1,
			LifecycleState:    knowledgedomain.AttachmentStateActive,
		},
		now,
	)
	if err != nil {
		t.Fatalf("NewAttachment(): %v", err)
	}

	tests := []struct {
		name string
		run  func(*bytes.Buffer) error
		want []string
	}{
		{
			name: "Note",
			run: func(output *bytes.Buffer) error {
				return printKnowledgeNote(output, note)
			},
			want: []string{
				"Note ID:",
				noteID.String(),
				"CLI test Note",
				"CLI test content",
				projectID.String(),
			},
		},
		{
			name: "Notes list",
			run: func(output *bytes.Buffer) error {
				return printKnowledgeNotes(
					output,
					[]*knowledgemodule.Note{note},
				)
			},
			want: []string{
				"OWNER",
				"TITLE",
				"REVISION",
				"CLI test Note",
			},
		},
		{
			name: "Project Decision",
			run: func(output *bytes.Buffer) error {
				return printProjectDecision(output, decision)
			},
			want: []string{
				"Decision ID:",
				decisionID.String(),
				"CLI test Decision",
				"Use modular architecture",
				"Maintainability",
			},
		},
		{
			name: "Project Decisions list",
			run: func(output *bytes.Buffer) error {
				return printProjectDecisions(
					output,
					[]*knowledgemodule.ProjectDecision{decision},
				)
			},
			want: []string{
				"TITLE",
				"REVISION",
				"CLI test Decision",
			},
		},
		{
			name: "Attachment",
			run: func(output *bytes.Buffer) error {
				return printKnowledgeAttachment(output, attachment)
			},
			want: []string{
				"Attachment ID:",
				attachmentID.String(),
				"cli-test.txt",
				"active",
				"128 bytes",
			},
		},
		{
			name: "Attachments list",
			run: func(output *bytes.Buffer) error {
				return printKnowledgeAttachments(
					output,
					[]*knowledgemodule.Attachment{attachment},
				)
			},
			want: []string{
				"FILE",
				"STATE",
				"cli-test.txt",
				"active",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer

			if err := test.run(&output); err != nil {
				t.Fatalf("print: %v", err)
			}

			for _, expected := range test.want {
				assertContains(t, output.String(), expected)
			}
		})
	}
}

func TestPrintKnowledgeRejectsNilRecords(t *testing.T) {
	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "nil Note",
			run: func() error {
				return printKnowledgeNote(nil, nil)
			},
		},
		{
			name: "nil Project Decision",
			run: func() error {
				return printProjectDecision(nil, nil)
			},
		},
		{
			name: "nil Attachment",
			run: func() error {
				return printKnowledgeAttachment(nil, nil)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.run(); err == nil {
				t.Fatal("expected nil-record error")
			}
		})
	}
}
