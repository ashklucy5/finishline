package proposals

import "github.com/ashklucy5/finishline/backend/internal/intelligence/clarification"

func cloneDocument(document ProposalDocument) ProposalDocument {
	cloned := document
	if document.Source.TemplateVersion != nil {
		version := *document.Source.TemplateVersion
		cloned.Source.TemplateVersion = &version
	}
	cloned.Milestones = append([]Milestone(nil), document.Milestones...)
	cloned.Tasks = append([]Task(nil), document.Tasks...)
	for i := range cloned.Tasks {
		cloned.Tasks[i].FactKeys = append([]string(nil), document.Tasks[i].FactKeys...)
	}
	cloned.FactReferences = append([]FactReference(nil), document.FactReferences...)
	for i := range cloned.FactReferences {
		cloned.FactReferences[i].Evidence = cloneEvidenceReferences(document.FactReferences[i].Evidence)
	}
	cloned.FactGaps = append([]FactGap(nil), document.FactGaps...)
	cloned.Assumptions = append([]Assumption(nil), document.Assumptions...)
	for i := range cloned.Assumptions {
		cloned.Assumptions[i].FactKeys = append([]string(nil), document.Assumptions[i].FactKeys...)
	}
	cloned.Uncertainties = append([]Uncertainty(nil), document.Uncertainties...)
	cloned.RuleEvaluations = append([]RuleEvaluation(nil), document.RuleEvaluations...)
	for i := range cloned.RuleEvaluations {
		cloned.RuleEvaluations[i].Outputs = append([]RuleOutput(nil), document.RuleEvaluations[i].Outputs...)
		cloned.RuleEvaluations[i].Reasons = append([]RuleReason(nil), document.RuleEvaluations[i].Reasons...)
		for j := range cloned.RuleEvaluations[i].Reasons {
			cloned.RuleEvaluations[i].Reasons[j].FactKeys = append([]string(nil), document.RuleEvaluations[i].Reasons[j].FactKeys...)
		}
		cloned.RuleEvaluations[i].InputSources = append([]RuleInputReference(nil), document.RuleEvaluations[i].InputSources...)
		for j := range cloned.RuleEvaluations[i].InputSources {
			cloned.RuleEvaluations[i].InputSources[j].Evidence = cloneEvidenceReferences(document.RuleEvaluations[i].InputSources[j].Evidence)
		}
	}
	cloned.Clarification.Questions = append([]clarification.Question(nil), document.Clarification.Questions...)
	cloned.Clarification.Scopes = append([]clarification.ScopeAssessment(nil), document.Clarification.Scopes...)
	for i := range cloned.Clarification.Scopes {
		cloned.Clarification.Scopes[i].MissingFactKeys = append([]string(nil), document.Clarification.Scopes[i].MissingFactKeys...)
	}
	cloned.SourceRevisions = append([]SourceRevision(nil), document.SourceRevisions...)
	for i := range cloned.SourceRevisions {
		cloned.SourceRevisions[i].Fields = append([]string(nil), document.SourceRevisions[i].Fields...)
	}
	cloned.ReasonCodes = append([]string(nil), document.ReasonCodes...)
	return cloned
}

func cloneEvidenceReferences(values []EvidenceReference) []EvidenceReference {
	result := append([]EvidenceReference(nil), values...)
	for i := range result {
		if values[i].ObservedAt != nil {
			observedAt := values[i].ObservedAt.UTC()
			result[i].ObservedAt = &observedAt
		}
	}
	return result
}
