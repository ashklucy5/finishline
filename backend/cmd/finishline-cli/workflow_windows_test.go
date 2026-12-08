package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLIWorkflow(
	t *testing.T,
	dataDir string,
	args ...string,
) string {
	t.Helper()

	fullArgs := []string{
		"--data-dir",
		dataDir,
		"--log-level",
		"error",
	}
	fullArgs = append(fullArgs, args...)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(fullArgs, &stdout, &stderr)
	if err != nil {
		t.Fatalf(
			"CLI command failed: %v\nArguments: %v\nStdout:\n%s\nStderr:\n%s",
			err,
			args,
			stdout.String(),
			stderr.String(),
		)
	}

	return stdout.String()
}

func runCLIWorkflowExpectError(
	t *testing.T,
	dataDir string,
	args ...string,
) error {
	t.Helper()

	fullArgs := []string{
		"--data-dir",
		dataDir,
		"--log-level",
		"error",
	}
	fullArgs = append(fullArgs, args...)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(fullArgs, &stdout, &stderr)
	if err == nil {
		t.Fatalf(
			"expected CLI command to fail: %v\nStdout:\n%s",
			args,
			stdout.String(),
		)
	}

	return err
}

func extractCLIValue(
	t *testing.T,
	output string,
	label string,
) string {
	t.Helper()

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, label) {
			value := strings.TrimSpace(
				strings.TrimPrefix(line, label),
			)
			if value != "" {
				return value
			}
		}
	}

	t.Fatalf(
		"could not find %q in CLI output:\n%s",
		label,
		output,
	)

	return ""
}

func TestCLIKnowledgeHistorySearchEndToEnd(t *testing.T) {
	// Every CLI invocation uses this isolated temporary database.
	// The user's normal FINISHLINE database is never accessed.
	dataDir := filepath.Join(t.TempDir(), "finishline-data")

	// 1. Create Project.
	projectOutput := runCLIWorkflow(
		t, dataDir,
		"project", "create",
		"--title", "CLI Workflow Project",
		"--description", "Workflow integration test project",
	)

	projectID := extractCLIValue(t, projectOutput, "ID:")

	// 2. Create Task.
	taskOutput := runCLIWorkflow(
		t, dataDir,
		"task", "create",
		"--title", "CLI Workflow Task",
		"--description", "Workflow integration task",
		"--project-id", projectID,
	)

	taskID := extractCLIValue(t, taskOutput, "ID:")

	// 3. Change Task status.
	statusOutput := runCLIWorkflow(
		t, dataDir,
		"task", "status", taskID,
		"--revision", "1",
		"--to", "in_progress",
	)

	if !strings.Contains(statusOutput, "Task status updated successfully.") {
		t.Fatalf("Task status update failed:\n%s", statusOutput)
	}

	// 4. Create Project Note.
	noteOutput := runCLIWorkflow(
		t, dataDir,
		"knowledge", "note", "create",
		"--project-id", projectID,
		"--title", "Zinnia Research Note",
		"--body", "Zinnia project research content",
	)

	noteID := extractCLIValue(t, noteOutput, "Note ID:")

	// 5. Create Project Decision.
	decisionOutput := runCLIWorkflow(
		t, dataDir,
		"knowledge", "decision", "create",
		"--project-id", projectID,
		"--title", "Decisiontoken Architecture Decision",
		"--context", "Architecture review",
		"--decision", "Use modular architecture",
		"--rationale", "Maintainability and separation of concerns",
		"--consequences", "Clear component boundaries",
	)

	decisionID := extractCLIValue(t, decisionOutput, "Decision ID:")

	// 6. Retrieve Project Decision.
	decisionShow := runCLIWorkflow(
		t, dataDir,
		"knowledge", "decision", "show", decisionID,
	)

	if !strings.Contains(decisionShow, "Decisiontoken Architecture Decision") {
		t.Fatalf("Project Decision retrieval failed:\n%s", decisionShow)
	}

	decisionList := runCLIWorkflow(
		t, dataDir,
		"knowledge", "decision", "list",
		"--project-id", projectID,
	)

	if !strings.Contains(decisionList, "Decisiontoken Architecture Decision") {
		t.Fatalf("Project Decision listing failed:\n%s", decisionList)
	}

	// 7. Search Project Decision.
	decisionSearch := runCLIWorkflow(
		t, dataDir,
		"search", "query", "decisiontoken",
	)

	if !strings.Contains(decisionSearch, "Decisiontoken Architecture Decision") {
		t.Fatalf("Project Decision was not searchable:\n%s", decisionSearch)
	}

	// 8. Search Project and Task.
	workflowSearch := runCLIWorkflow(
		t, dataDir,
		"search", "query", "workflow",
	)

	if !strings.Contains(workflowSearch, "CLI Workflow Project") ||
		!strings.Contains(workflowSearch, "CLI Workflow Task") {
		t.Fatalf("Project/Task Search failed:\n%s", workflowSearch)
	}

	// 9. Duplicate suggestions.
	duplicateOutput := runCLIWorkflow(
		t, dataDir,
		"search", "duplicates", "zinnia",
	)

	if !strings.Contains(duplicateOutput, "Zinnia Research Note") {
		t.Fatalf("Note duplicate suggestion missing:\n%s", duplicateOutput)
	}

	// 10. Project History.
	projectHistory := runCLIWorkflow(
		t, dataDir,
		"history", "project", projectID,
	)

	for _, expected := range []string{
		"project.created",
		"task.created",
		"task.status_changed",
	} {
		if !strings.Contains(projectHistory, expected) {
			t.Errorf("Project History missing %q:\n%s", expected, projectHistory)
		}
	}

	// 11. Task History.
	taskHistory := runCLIWorkflow(
		t, dataDir,
		"history", "task", taskID,
	)

	if !strings.Contains(taskHistory, "task.status_changed") {
		t.Fatalf("Task History missing status change:\n%s", taskHistory)
	}

	// 12. Update Note with revision control.
	updateOutput := runCLIWorkflow(
		t, dataDir,
		"knowledge", "note", "update", noteID,
		"--revision", "1",
		"--title", "Clover Research Note",
		"--body", "Clover project research content",
	)

	if !strings.Contains(updateOutput, "Revision: 2") {
		t.Fatalf("Note revision did not advance:\n%s", updateOutput)
	}

	oldSearch := runCLIWorkflow(
		t, dataDir,
		"search", "query", "zinnia",
	)

	if strings.Contains(oldSearch, "Zinnia Research Note") {
		t.Fatal("old Note content remains searchable after update")
	}

	newSearch := runCLIWorkflow(
		t, dataDir,
		"search", "query", "clover",
	)

	if !strings.Contains(newSearch, "Clover Research Note") {
		t.Fatalf("updated Note is not searchable:\n%s", newSearch)
	}

	// 13. Archive Note.
	runCLIWorkflow(
		t, dataDir,
		"knowledge", "note", "archive", noteID,
	)

	archivedSearch := runCLIWorkflow(
		t, dataDir,
		"search", "query", "clover",
	)

	if strings.Contains(archivedSearch, "Clover Research Note") {
		t.Fatal("archived Note remains searchable")
	}

	// 14. Restore Note.
	runCLIWorkflow(
		t, dataDir,
		"knowledge", "note", "restore", noteID,
	)

	restoredSearch := runCLIWorkflow(
		t, dataDir,
		"search", "query", "clover",
	)

	if !strings.Contains(restoredSearch, "Clover Research Note") {
		t.Fatalf("restored Note is not searchable:\n%s", restoredSearch)
	}

	// 15. Duplicate suggestions after restoration.
	restoredDuplicates := runCLIWorkflow(
		t, dataDir,
		"search", "duplicates", "clover",
	)

	if !strings.Contains(restoredDuplicates, "Clover Research Note") {
		t.Fatalf("restored Note missing from duplicate suggestions:\n%s", restoredDuplicates)
	}

	// 16. Create an attachment source file.
	sourcePath := filepath.Join(t.TempDir(), "reference.txt")

	originalContent := []byte(
		"FINISHLINE encrypted attachment integration test.",
	)

	if err := os.WriteFile(sourcePath, originalContent, 0600); err != nil {
		t.Fatalf("create attachment source file: %v", err)
	}

	// 17. Upload encrypted attachment.
	attachmentOutput := runCLIWorkflow(
		t, dataDir,
		"knowledge", "attachment", "add",
		"--note-id", noteID,
		"--file", sourcePath,
		"--mime-type", "text/plain",
	)

	attachmentID := extractCLIValue(t, attachmentOutput, "Attachment ID:")

	if !strings.Contains(attachmentOutput, "Lifecycle state: active") {
		t.Fatalf("attachment did not enter active state:\n%s", attachmentOutput)
	}

	// 18. Verify attachment listing.
	attachmentList := runCLIWorkflow(
		t, dataDir,
		"knowledge", "attachment", "list",
		"--note-id", noteID,
	)

	if !strings.Contains(attachmentList, "reference.txt") {
		t.Fatalf("uploaded attachment missing from list:\n%s", attachmentList)
	}

	// 19. Verify Note retrieval includes attachment metadata.
	noteShow := runCLIWorkflow(
		t, dataDir,
		"knowledge", "note", "show", noteID,
	)

	if !strings.Contains(noteShow, "Clover Research Note") ||
		!strings.Contains(noteShow, "reference.txt") {
		t.Fatalf("Note retrieval did not include attachment:\n%s", noteShow)
	}

	// 20. Verify encrypted attachment authentication.
	verifyOutput := runCLIWorkflow(
		t, dataDir,
		"knowledge", "attachment", "verify", attachmentID,
	)

	if !strings.Contains(verifyOutput, "verification: PASS") {
		t.Fatalf("attachment verification failed:\n%s", verifyOutput)
	}

	// 21. Export and compare plaintext.
	exportPath := filepath.Join(t.TempDir(), "exports", "reference.txt")

	runCLIWorkflow(
		t, dataDir,
		"knowledge", "attachment", "export",
		attachmentID,
		"--output", exportPath,
	)

	exportedContent, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatalf("read exported attachment: %v", err)
	}

	if !bytes.Equal(exportedContent, originalContent) {
		t.Fatal("exported attachment content does not match source")
	}

	// 22. Delete encrypted attachment and metadata.
	deleteOutput := runCLIWorkflow(
		t, dataDir,
		"knowledge", "attachment", "delete", attachmentID,
	)

	if !strings.Contains(deleteOutput, "deleted successfully") {
		t.Fatalf("attachment deletion confirmation missing:\n%s", deleteOutput)
	}

	remainingAttachments := runCLIWorkflow(
		t, dataDir,
		"knowledge", "attachment", "list",
		"--note-id", noteID,
	)

	if strings.Contains(remainingAttachments, "reference.txt") {
		t.Fatal("deleted attachment remains in metadata listing")
	}

	// A deleted attachment must no longer be verifiable.
	err = runCLIWorkflowExpectError(
		t, dataDir,
		"knowledge", "attachment", "verify", attachmentID,
	)

	if err == nil {
		t.Fatal("deleted attachment verification unexpectedly succeeded")
	}

	// 23. Confirm the application remains usable.
	finalProjectList := runCLIWorkflow(
		t, dataDir,
		"project", "list",
	)

	if !strings.Contains(finalProjectList, "CLI Workflow Project") {
		t.Fatal("Project disappeared after attachment deletion")
	}

	finalTaskList := runCLIWorkflow(
		t, dataDir,
		"task", "list",
		"--project-id", projectID,
	)

	if !strings.Contains(finalTaskList, "CLI Workflow Task") {
		t.Fatal("Task disappeared after attachment deletion")
	}
}
