package semantic

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

const (
	EvaluationDiagnosticsDirEnv   = "FINISHLINE_AI_DIAGNOSTICS_DIR"
	EvaluationDiagnosticsPrintEnv = "FINISHLINE_AI_DIAGNOSTICS_PRINT"
)

type evaluationEvidenceMismatch struct {
	FindingNumber int                 `json:"finding_number"`
	Criterion     objective.Criterion `json:"criterion"`
	Coverage      objective.Coverage  `json:"coverage"`
	EvidenceRef   string              `json:"evidence_ref"`
	Reason        string              `json:"reason"`
}

type evaluationEvidenceDiagnosticReport struct {
	AllowedEvidenceRefs []string                     `json:"allowed_evidence_refs"`
	Unsupported         []evaluationEvidenceMismatch `json:"unsupported_references"`
	ResponseParseError  string                       `json:"response_parse_error,omitempty"`
}

type evaluationDiagnosticDocument struct {
	CreatedAt           time.Time                          `json:"created_at"`
	RequestDigest       string                             `json:"request_digest"`
	ValidationStage     string                             `json:"validation_stage"`
	ValidationCode      string                             `json:"validation_code"`
	ValidationError     string                             `json:"validation_error,omitempty"`
	SystemPrompt        string                             `json:"system_prompt"`
	RequestJSON         string                             `json:"request_json"`
	ModelMessageContent string                             `json:"model_message_content"`
	Evidence            evaluationEvidenceDiagnosticReport `json:"evidence_diagnostics"`
	CaptureNote         string                             `json:"capture_note"`
}

func writeEvaluationDiagnosticsIfEnabled(
	request EvaluationRequest,
	invocation JSONInvocation,
	rawResponse []byte,
	stage string,
	validationErr error,
) {
	baseDir := strings.TrimSpace(os.Getenv(EvaluationDiagnosticsDirEnv))
	if baseDir == "" {
		return
	}

	evidence := buildEvaluationEvidenceDiagnosticReport(request, rawResponse)

	document := evaluationDiagnosticDocument{
		CreatedAt:           time.Now().UTC(),
		RequestDigest:       invocation.RequestDigest,
		ValidationStage:     stage,
		ValidationCode:      evaluationDiagnosticErrorCode(validationErr),
		SystemPrompt:        invocation.Instructions,
		RequestJSON:         invocation.RequestJSON,
		ModelMessageContent: string(rawResponse),
		Evidence:            evidence,
		CaptureNote:         "Captures the system prompt, request JSON and model message content returned by the provider adapter. API keys, authorization headers and HTTP request headers are not captured. The adapter may trim surrounding whitespace from message content.",
	}

	if validationErr != nil {
		document.ValidationError = validationErr.Error()
	}

	encoded, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "FINISHLINE: could not encode AI diagnostics: %v\n", err)
		return
	}

	encoded = append(encoded, '\n')

	runDir, err := createEvaluationDiagnosticDirectory(baseDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FINISHLINE: could not create AI diagnostics directory: %v\n", err)
		return
	}

	path := filepath.Join(runDir, "evaluation-diagnostic.json")

	if err := os.WriteFile(path, encoded, 0600); err != nil {
		fmt.Fprintf(os.Stderr, "FINISHLINE: could not write AI diagnostics: %v\n", err)
		return
	}

	fmt.Fprintf(os.Stderr, "FINISHLINE AI diagnostics saved: %s\n", path)

	if strings.TrimSpace(os.Getenv(EvaluationDiagnosticsPrintEnv)) == "1" {
		printEvaluationDiagnosticsToTerminal(os.Stderr, document)
	}
}

func createEvaluationDiagnosticDirectory(baseDir string) (string, error) {
	absoluteBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(absoluteBase, 0700); err != nil {
		return "", err
	}

	stamp := time.Now().UTC().Format("20060102T150405.000000000Z")

	for attempt := 0; attempt < 20; attempt++ {
		name := "evaluation-" + stamp

		if attempt > 0 {
			name = fmt.Sprintf("evaluation-%s-%02d", stamp, attempt)
		}

		runDir := filepath.Join(absoluteBase, name)

		if err := os.Mkdir(runDir, 0700); err == nil {
			return runDir, nil
		} else if !os.IsExist(err) {
			return "", err
		}
	}

	return "", errors.New("could not allocate a unique diagnostic directory")
}

func buildEvaluationEvidenceDiagnosticReport(
	request EvaluationRequest,
	rawResponse []byte,
) evaluationEvidenceDiagnosticReport {
	report := evaluationEvidenceDiagnosticReport{
		AllowedEvidenceRefs: []string{},
		Unsupported:         []evaluationEvidenceMismatch{},
	}

	var requestDocument struct {
		EvidenceRefs []string `json:"evidence_refs"`
	}

	if err := json.Unmarshal([]byte(request.JSON()), &requestDocument); err == nil {
		report.AllowedEvidenceRefs = append(
			report.AllowedEvidenceRefs,
			requestDocument.EvidenceRefs...,
		)
	}

	var responseDocument struct {
		Findings []struct {
			Criterion   objective.Criterion `json:"criterion"`
			Coverage    objective.Coverage  `json:"coverage"`
			EvidenceRef string              `json:"evidence_ref"`
		} `json:"findings"`
	}

	if err := json.Unmarshal(rawResponse, &responseDocument); err != nil {
		if len(rawResponse) > 0 {
			report.ResponseParseError = err.Error()
		}

		return report
	}

	for index, finding := range responseDocument.Findings {
		if finding.Coverage == objective.Unassessed {
			if finding.EvidenceRef != "" {
				report.Unsupported = append(
					report.Unsupported,
					evaluationEvidenceMismatch{
						FindingNumber: index + 1,
						Criterion:     finding.Criterion,
						Coverage:      finding.Coverage,
						EvidenceRef:   finding.EvidenceRef,
						Reason:        "unassessed findings must use an empty evidence_ref",
					},
				)
			}

			continue
		}

		if _, ok := request.resolveEvidenceRef(finding.EvidenceRef); !ok {
			report.Unsupported = append(
				report.Unsupported,
				evaluationEvidenceMismatch{
					FindingNumber: index + 1,
					Criterion:     finding.Criterion,
					Coverage:      finding.Coverage,
					EvidenceRef:   finding.EvidenceRef,
					Reason:        "reference is not in the request evidence allowlist",
				},
			)
		}
	}

	return report
}

func evaluationDiagnosticErrorCode(err error) string {
	if err == nil {
		return "accepted"
	}

	switch {
	case errors.Is(err, ErrEvaluationEvidence):
		return "unsupported_evidence"

	case errors.Is(err, ErrEvaluationDigest):
		return "request_digest_mismatch"

	case errors.Is(err, ErrInvalidEvaluation):
		return "invalid_evaluation"

	case errors.Is(err, ErrInvalidResponse):
		return "invalid_provider_response"

	default:
		return "evaluation_error"
	}
}

func printEvaluationDiagnosticsToTerminal(
	output io.Writer,
	document evaluationDiagnosticDocument,
) {
	if output == nil {
		return
	}

	fmt.Fprintln(output, "\n========== FINISHLINE SYSTEM PROMPT ==========")
	fmt.Fprintln(output, document.SystemPrompt)

	fmt.Fprintln(output, "========== FINISHLINE REQUEST JSON ==========")
	fmt.Fprintln(output, document.RequestJSON)

	fmt.Fprintln(output, "========== GROQ MODEL MESSAGE CONTENT ==========")
	fmt.Fprintln(output, document.ModelMessageContent)

	fmt.Fprintln(output, "========== EVIDENCE DIAGNOSTICS ==========")
	fmt.Fprintf(output, "Allowed references: %v\n", document.Evidence.AllowedEvidenceRefs)

	if len(document.Evidence.Unsupported) == 0 {
		fmt.Fprintln(output, "Unsupported references: none")
	} else {
		for _, mismatch := range document.Evidence.Unsupported {
			fmt.Fprintf(
				output,
				"Finding %d | criterion=%s | coverage=%s | evidence_ref=%q | reason=%s\n",
				mismatch.FindingNumber,
				mismatch.Criterion,
				mismatch.Coverage,
				mismatch.EvidenceRef,
				mismatch.Reason,
			)
		}
	}

	fmt.Fprintln(output, "========== VALIDATION ==========")
	fmt.Fprintf(
		output,
		"Stage: %s\nCode: %s\nError: %s\n",
		document.ValidationStage,
		document.ValidationCode,
		document.ValidationError,
	)

	fmt.Fprintln(output, "========== END AI DIAGNOSTICS ==========")
}
