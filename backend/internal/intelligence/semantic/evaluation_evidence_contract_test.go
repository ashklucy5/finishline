package semantic

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

func encodeEvidenceContractResponse(
	t *testing.T,
	request EvaluationRequest,
	findings []evaluationFindingWire,
) []byte {
	t.Helper()

	digest := request.Digest()

	wire := evaluationResponseWire{
		Version:       EvaluationProtocolVersion,
		RequestDigest: hex.EncodeToString(digest[:]),
		Findings:      findings,
		Questions:     []evaluationQuestionWire{},
		Plan:          combinedEvaluationPlan(),
	}

	raw, err := json.Marshal(wire)
	if err != nil {
		t.Fatalf("marshal evaluation response: %v", err)
	}

	return raw
}

func TestEvaluationPromptDefinesEvidenceContract(t *testing.T) {
	required := []string{
		"Every finding must follow these rules:",
		"evidence_ref MUST be an empty string.",
		"evidence_ref MUST be one exact supplied evidence alias.",
		"Never return unresolved, partial, resolved or not_applicable with an empty evidence_ref.",
		"If you cannot cite a supplied evidence reference for a finding, use unassessed with an empty evidence_ref.",
		"Absence of information is not proof that a dependency or prerequisite does not exist.",
		"Prioritize:",
	}

	for _, phrase := range required {
		if !strings.Contains(evaluationInstructions, phrase) {
			t.Errorf(
				"evaluation instructions are missing required evidence rule: %q",
				phrase,
			)
		}
	}
}

func TestDecodeEvaluationAcceptsUnassessedAndEvidenceBackedPartialFindings(
	t *testing.T,
) {
	state := rootFixture(
		t,
		"Produce a one-page PDF poster",
		"The organizer will print it for visitors",
		"Use approved artwork and copy, export the PDF and inspect it. Print size is undecided.",
	)

	request, err := newEvaluationRequest(state)
	if err != nil {
		t.Fatalf("create evaluation request: %v", err)
	}

	findings := combinedEvaluationFindings("clear")

	for i := range findings {
		switch findings[i].Criterion {
		case objective.Prerequisites, objective.Dependencies:
			findings[i].Coverage = objective.Unassessed
			findings[i].CriticalGap = false
			findings[i].EvidenceRef = ""
			findings[i].Reason = "The supplied objective does not establish this criterion."

		case objective.Resources:
			findings[i].Coverage = objective.Partial
			findings[i].CriticalGap = false
			findings[i].EvidenceRef = objective.HowFactKey
			findings[i].Reason = "Approved artwork and copy are specified, but print dimensions remain undecided."

		case objective.Verification:
			findings[i].Coverage = objective.Partial
			findings[i].CriticalGap = false
			findings[i].EvidenceRef = objective.HowFactKey
			findings[i].Reason = "PDF inspection is specified, but acceptance criteria are not fully established."
		}
	}

	raw := encodeEvidenceContractResponse(t, request, findings)

	response, err := DecodeEvaluation(request, raw)
	if err != nil {
		t.Fatalf("valid evidence-backed evaluation was rejected: %v", err)
	}

	if len(response.Findings) != len(objective.Rubric()) {
		t.Fatalf(
			"decoded findings = %d, want %d",
			len(response.Findings),
			len(objective.Rubric()),
		)
	}

	for _, finding := range response.Findings {
		switch finding.Criterion {
		case objective.Prerequisites, objective.Dependencies:
			if finding.Coverage != objective.Unassessed ||
				finding.EvidenceRef != "" {
				t.Errorf(
					"%s should remain unassessed without evidence: %+v",
					finding.Criterion,
					finding,
				)
			}

		case objective.Resources, objective.Verification:
			if finding.Coverage != objective.Partial ||
				finding.EvidenceRef != objective.HowFactKey {
				t.Errorf(
					"%s should retain its supported partial finding: %+v",
					finding.Criterion,
					finding,
				)
			}
		}
	}
}

func TestDecodeEvaluationRejectsEmptyEvidenceForAssessedFinding(
	t *testing.T,
) {
	state := rootFixture(
		t,
		"Complete a report",
		"Submit the report",
		"Write and review the report",
	)

	request, err := newEvaluationRequest(state)
	if err != nil {
		t.Fatalf("create evaluation request: %v", err)
	}

	findings := combinedEvaluationFindings("clear")

	for i := range findings {
		if findings[i].Criterion == objective.Resources {
			findings[i].Coverage = objective.Partial
			findings[i].EvidenceRef = ""
			break
		}
	}

	raw := encodeEvidenceContractResponse(t, request, findings)

	_, err = DecodeEvaluation(request, raw)

	if !errors.Is(err, ErrEvaluationEvidence) {
		t.Fatalf(
			"assessed finding without evidence error = %v, want ErrEvaluationEvidence",
			err,
		)
	}
}

func TestDecodeEvaluationRejectsInventedEvidenceAfterPromptCorrection(
	t *testing.T,
) {
	state := rootFixture(
		t,
		"Complete a report",
		"Submit the report",
		"Write and review the report",
	)

	request, err := newEvaluationRequest(state)
	if err != nil {
		t.Fatalf("create evaluation request: %v", err)
	}

	findings := combinedEvaluationFindings("clear")

	findings[0].EvidenceRef = "objective.private_record"

	raw := encodeEvidenceContractResponse(t, request, findings)

	_, err = DecodeEvaluation(request, raw)

	if !errors.Is(err, ErrEvaluationEvidence) {
		t.Fatalf(
			"invented evidence reference error = %v, want ErrEvaluationEvidence",
			err,
		)
	}
}
