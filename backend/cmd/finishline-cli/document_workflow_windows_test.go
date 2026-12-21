package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPhase8DEncryptedDocumentWorkflow(t *testing.T) {
	dir := filepath.Join(
		t.TempDir(),
		"finishline-data",
	)

	project := runCLIWorkflow(
		t,
		dir,
		"project",
		"create",
		"--title",
		"Document workflow",
	)

	projectID := extractCLIValue(t, project, "ID:")

	note := runCLIWorkflow(
		t,
		dir,
		"knowledge",
		"note",
		"create",
		"--project-id",
		projectID,
		"--title",
		"Reference",
		"--body",
		"Stored attachment reference",
	)

	noteID := extractCLIValue(t, note, "Note ID:")

	file := filepath.Join(
		t.TempDir(),
		"reference.txt",
	)

	if err := os.WriteFile(
		file,
		[]byte(
			"Provenancetoken: verified local document passage.",
		),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	added := runCLIWorkflow(
		t,
		dir,
		"knowledge",
		"attachment",
		"add",
		"--note-id",
		noteID,
		"--file",
		file,
		"--mime-type",
		"text/plain",
	)

	attachmentID := extractCLIValue(
		t,
		added,
		"Attachment ID:",
	)

	type indexState struct {
		Status     string
		Revision   int64
		ChunkCount int
		Current    bool
	}

	readIndex := func(output string) indexState {
		t.Helper()

		var v indexState

		if err := json.Unmarshal(
			[]byte(output),
			&v,
		); err != nil {
			t.Fatalf(
				"invalid index output: %v\n%s",
				err,
				output,
			)
		}

		return v
	}

	before := readIndex(runCLIWorkflow(
		t,
		dir,
		"search", "documents", "status",
		"--id", attachmentID,
	))

	if before.Status != "not_indexed" {
		t.Fatalf("unexpected initial index: %+v", before)
	}

	batch := runCLIWorkflow(
		t,
		dir,
		"search", "documents", "index-pending",
		"--limit", "5",
	)

	var result struct {
		Results []indexState
	}

	if err := json.Unmarshal(
		[]byte(batch),
		&result,
	); err != nil ||
		len(result.Results) != 1 ||
		result.Results[0].Status != "indexed" {

		t.Fatalf("batch result: %s %v", batch, err)
	}

	// Repeated indexing should not advance the revision.
	indexed := readIndex(runCLIWorkflow(
		t,
		dir,
		"search", "documents", "index",
		"--id", attachmentID,
	))

	if indexed.Status != "indexed" ||
		!indexed.Current ||
		indexed.Revision != 1 ||
		indexed.ChunkCount != 1 {

		t.Fatalf("wrong index: %+v", indexed)
	}

	// Explicit reauthentication advances the derived revision.
	forced := readIndex(runCLIWorkflow(
		t,
		dir,
		"search", "documents", "index",
		"--id", attachmentID,
		"--force",
	))

	if forced.Revision != 2 || !forced.Current {
		t.Fatalf("force index: %+v", forced)
	}

	type documentReport struct {
		NoLexicalMatches bool

		Context struct {
			DocumentMatches struct {
				Items []struct {
					AttachmentID     string
					Body             string
					DocumentRevision int64
				}
			}
		}
	}

	find := func() documentReport {
		t.Helper()

		output := runCLIWorkflow(
			t,
			dir,
			"search", "context",
			"--project", projectID,
			"--text", "provenancetoken",
		)

		var report documentReport

		if err := json.Unmarshal(
			[]byte(output),
			&report,
		); err != nil {

			t.Fatal(err)
		}

		return report
	}

	report := find()

	if report.NoLexicalMatches ||
		len(report.Context.DocumentMatches.Items) != 1 ||
		report.Context.DocumentMatches.Items[0].AttachmentID != attachmentID ||
		report.Context.DocumentMatches.Items[0].DocumentRevision != 2 {

		t.Fatalf("missing document evidence: %+v", report)
	}

	// Exercise the real encrypted attachment deletion workflow.
	runCLIWorkflow(
		t,
		dir,
		"knowledge", "attachment", "delete",
		attachmentID,
	)

	report = find()

	if !report.NoLexicalMatches ||
		len(report.Context.DocumentMatches.Items) != 0 {

		t.Fatal("deleted document remained searchable")
	}

	t.Log("ENCRYPTED_DOCUMENT_CLI_WORKFLOW=PASS")
}
