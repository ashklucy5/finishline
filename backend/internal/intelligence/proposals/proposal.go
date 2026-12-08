package proposals

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/clarification"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
)

// NewProposal validates and snapshots a decomposition draft and its
// supporting metadata. It performs no persistence and creates no canonical
// Project, Milestone or Task records.
func NewProposal(params ProposalParams) (*Proposal, error) {
	if params.ID.IsZero() {
		return nil, ErrInvalidProposalID
	}

	if params.CreatedAt.IsZero() {
		return nil, ErrInvalidProposalTimestamp
	}

	if params.Revision == 0 {
		params.Revision = 1
	}
	if params.Revision < 1 {
		return nil, ErrInvalidProposalRevision
	}

	draft := params.Draft.Clone()
	if err := validateDraft(draft); err != nil {
		return nil, err
	}

	if len(params.Assumptions) > maxAssumptions ||
		len(params.RuleEvaluations) > maxRuleEvaluations ||
		len(params.SourceRevisions) > maxSourceRevisions ||
		len(params.ReasonCodes) > maxReasonCodes {
		return nil, ErrInvalidProposalDraft
	}

	document := ProposalDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            params.ID.String(),
		Revision:      params.Revision,
		CreatedAt:     params.CreatedAt.UTC(),
		Objective: Objective{
			Title:       strings.TrimSpace(draft.Objective.Title),
			Description: strings.TrimSpace(draft.Objective.Description),
		},
		Source: SourceSnapshot{
			Kind:       draft.Source.Kind,
			TemplateID: draft.Source.TemplateID,
		},
		Milestones:      make([]Milestone, 0, len(draft.Milestones)),
		Tasks:           make([]Task, 0, len(draft.Tasks)),
		FactReferences:  make([]FactReference, 0, len(draft.FactReferences)),
		FactGaps:        make([]FactGap, 0, len(draft.FactGaps)),
		Assumptions:     make([]Assumption, 0, len(params.Assumptions)),
		Uncertainties:   make([]Uncertainty, 0, len(draft.FactGaps)),
		RuleEvaluations: make([]RuleEvaluation, 0, len(params.RuleEvaluations)),
		Clarification: ClarificationSnapshot{
			Questions: make([]clarification.Question, 0, len(params.Clarification.Questions)),
			Scopes:    make([]clarification.ScopeAssessment, 0, len(params.Clarification.Scopes)),
		},
		SourceRevisions: make([]SourceRevision, 0),
		ReasonCodes:     make([]string, 0),
	}

	if draft.Source.Kind == decomposition.SourceKindTemplate {
		version := draft.Source.TemplateVersion
		document.Source.TemplateVersion = &version
	}

	for _, item := range draft.Milestones {
		document.Milestones = append(document.Milestones, Milestone{
			LocalID:     item.ID,
			Title:       item.Title,
			Description: item.Description,
			Sequence:    item.Sequence,
		})
	}

	for _, item := range draft.Tasks {
		document.Tasks = append(document.Tasks, Task{
			LocalID:          item.ID,
			Title:            item.Title,
			Description:      item.Description,
			MilestoneLocalID: item.MilestoneID,
			Position:         item.Position,
			ActivityLevel:    item.ActivityLevel,
			FactKeys:         append([]string(nil), item.FactKeys...),
		})
	}

	revisionBuilder := newSourceRevisionBuilder()
	reasonCodes := make(map[string]struct{})

	for _, reference := range draft.FactReferences {
		evidence, err := snapshotEvidence(reference.Evidence, revisionBuilder)
		if err != nil {
			return nil, err
		}

		document.FactReferences = append(document.FactReferences, FactReference{
			Key:       reference.Key,
			FactID:    reference.ID.String(),
			ValueType: reference.ValueType,
			Status:    reference.Status,
			Evidence:  evidence,
		})
	}

	for _, gap := range draft.FactGaps {
		document.FactGaps = append(document.FactGaps, FactGap{
			Key:                      gap.Key,
			RequiredForInstantiation: gap.Required,
			Status:                   gap.Status,
			ReasonCode:               gap.ReasonCode,
		})
		document.Uncertainties = append(document.Uncertainties, Uncertainty{
			FactKey:                  gap.Key,
			Kind:                     uncertaintyKind(gap),
			Status:                   gap.Status,
			RequiredForInstantiation: gap.Required,
			ReasonCode:               gap.ReasonCode,
		})
		addReasonCode(reasonCodes, gap.ReasonCode)
	}

	sort.Slice(document.FactReferences, func(i, j int) bool {
		return document.FactReferences[i].Key < document.FactReferences[j].Key
	})
	sort.Slice(document.FactGaps, func(i, j int) bool {
		return document.FactGaps[i].Key < document.FactGaps[j].Key
	})
	sort.Slice(document.Uncertainties, func(i, j int) bool {
		return document.Uncertainties[i].FactKey < document.Uncertainties[j].FactKey
	})

	assumptions, err := normalizeAssumptions(params.Assumptions)
	if err != nil {
		return nil, err
	}
	document.Assumptions = assumptions

	for _, evaluation := range params.RuleEvaluations {
		snapshot, err := snapshotRuleEvaluation(evaluation, revisionBuilder)
		if err != nil {
			return nil, err
		}
		document.RuleEvaluations = append(document.RuleEvaluations, snapshot)

		for _, reason := range snapshot.Reasons {
			addReasonCode(reasonCodes, reason.Code)
		}
	}

	clarificationSnapshot, err := snapshotClarification(params.Clarification)
	if err != nil {
		return nil, err
	}
	document.Clarification = clarificationSnapshot

	for _, question := range clarificationSnapshot.Questions {
		addReasonCode(reasonCodes, question.ReasonCode)
	}

	for _, sourceRevision := range params.SourceRevisions {
		if err := revisionBuilder.add(sourceRevision); err != nil {
			return nil, err
		}
	}

	for _, reasonCode := range params.ReasonCodes {
		if !validReasonCode(reasonCode) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidReasonCode, reasonCode)
		}
		addReasonCode(reasonCodes, reasonCode)
	}

	document.SourceRevisions = revisionBuilder.build()
	if len(reasonCodes) > maxReasonCodes {
		return nil, ErrInvalidProposalDraft
	}

	for reasonCode := range reasonCodes {
		document.ReasonCodes = append(document.ReasonCodes, reasonCode)
	}
	sort.Strings(document.ReasonCodes)

	sort.Slice(document.RuleEvaluations, func(i, j int) bool {
		left := document.RuleEvaluations[i]
		right := document.RuleEvaluations[j]
		if left.RuleID != right.RuleID {
			return left.RuleID < right.RuleID
		}
		return left.RuleVersion.Compare(right.RuleVersion) < 0
	})

	if err := validateUniqueRuleEvaluations(document.RuleEvaluations); err != nil {
		return nil, err
	}

	return &Proposal{document: cloneDocument(document)}, nil
}

// Document returns an independent copy of the proposal's complete snapshot.
func (proposal *Proposal) Document() ProposalDocument {
	if proposal == nil {
		return ProposalDocument{}
	}
	return cloneDocument(proposal.document)
}

// ID returns the proposal's UUID string.
func (proposal *Proposal) ID() string {
	if proposal == nil {
		return ""
	}
	return proposal.document.ID
}

// Revision returns the proposal revision number.
func (proposal *Proposal) Revision() int64 {
	if proposal == nil {
		return 0
	}
	return proposal.document.Revision
}

// MarshalJSON serializes a defensive document copy.
func (proposal *Proposal) MarshalJSON() ([]byte, error) {
	if proposal == nil {
		return []byte("null"), nil
	}
	return json.Marshal(proposal.Document())
}
