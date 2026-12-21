package semantic

import (
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

func TestBuildEvaluationEvidenceDiagnosticReport(t *testing.T) {
	request := EvaluationRequest{
		raw: `{"evidence_refs":["objective.what","objective.why","objective.how","objective.answer.1"]}`,
		evidenceRefs: map[string]string{
			"objective.what":     "local-what",
			"objective.why":      "local-why",
			"objective.how":      "local-how",
			"objective.answer.1": "local-answer",
		},
	}

	response := []byte(`{"findings":[{"criterion":"outcome","coverage":"resolved","evidence_ref":"objective.what"},{"criterion":"method","coverage":"partial","evidence_ref":"objective.unsupplied"},{"criterion":"resources_and_constraints","coverage":"unassessed","evidence_ref":"objective.how"}]}`)

	report := buildEvaluationEvidenceDiagnosticReport(request, response)

	if len(report.AllowedEvidenceRefs) != 4 {
		t.Fatalf("allowed refs = %v, want 4", report.AllowedEvidenceRefs)
	}

	if len(report.Unsupported) != 2 {
		t.Fatalf("unsupported refs = %v, want 2", report.Unsupported)
	}

	if report.Unsupported[0].FindingNumber != 2 ||
		report.Unsupported[0].EvidenceRef != "objective.unsupplied" {
		t.Fatalf("unexpected unsupported reference: %+v", report.Unsupported[0])
	}

	if report.Unsupported[1].FindingNumber != 3 ||
		report.Unsupported[1].Coverage != objective.Unassessed {
		t.Fatalf("unexpected unassessed reference: %+v", report.Unsupported[1])
	}
}

func TestBuildEvaluationEvidenceDiagnosticReportAllowsAnsweredAlias(t *testing.T) {
	request := EvaluationRequest{
		raw: `{"evidence_refs":["objective.what","objective.answer.1"]}`,
		evidenceRefs: map[string]string{
			"objective.what":     "local-what",
			"objective.answer.1": "local-answer",
		},
	}

	response := []byte(`{"findings":[{"criterion":"method","coverage":"resolved","evidence_ref":"objective.answer.1"}]}`)

	report := buildEvaluationEvidenceDiagnosticReport(request, response)

	if len(report.Unsupported) != 0 {
		t.Fatalf("answered clarification alias was rejected: %+v", report.Unsupported)
	}
}
