package decomposition

import (
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// SourceKind identifies the source of a decomposition outline.
type SourceKind string

const (
	SourceKindTemplate      SourceKind = "template"
	SourceKindCustomOutline SourceKind = "custom_outline"
)

// Objective describes the user's intended outcome.
// It is not a persisted Project aggregate.
type Objective struct {
	Title       string
	Description string
}

// Outline is a structured decomposition supplied without selecting
// a predefined playbook.
//
// An upstream interpretation component or the user may construct this
// structure. The deterministic decomposer validates and organizes it.
type Outline struct {
	FactRequirements []templates.FactRequirement
	WorkItems        []templates.WorkItemTemplate
}

// Source identifies the source used to construct the draft.
type Source struct {
	Kind            SourceKind
	TemplateID      string
	TemplateVersion templates.Version
}

// MilestoneDraft is a proposed milestone, not a persisted Milestone.
//
// ID is a stable local identifier within this decomposition.
// It is not a database UUID.
type MilestoneDraft struct {
	ID          string
	Title       string
	Description string
	Sequence    int
}

// TaskDraft is a proposed Task, not a persisted Task.
//
// MilestoneID refers to a MilestoneDraft.ID.
// It does not represent a persisted domain relationship.
type TaskDraft struct {
	ID            string
	Title         string
	Description   string
	MilestoneID   string
	Position      int
	ActivityLevel templates.ActivityLevel
	FactKeys      []string
}

// FactReference preserves the identity and provenance of an input fact
// without copying its potentially sensitive value into the draft.
type FactReference struct {
	Key       string
	ID        id.UUID
	ValueType facts.ValueType
	Status    facts.FactStatus
	Evidence  []facts.Evidence
}

// FactGap records a requirement that is not currently confirmed.
//
// Required indicates whether this information is marked as required
// for template instantiation. It does not mean the entire objective
// is impossible without the information.
type FactGap struct {
	Key        string
	Required   bool
	Status     facts.FactStatus
	ReasonCode string
}

// Draft is an in-memory decomposition result.
//
// No Project, Milestone, Task or database record is created by this package.
type Draft struct {
	Objective Objective
	Source    Source

	Milestones []MilestoneDraft
	Tasks      []TaskDraft

	FactReferences []FactReference
	FactGaps       []FactGap
}

// HasRequiredGaps reports whether required template information
// is currently missing or not confirmed.
func (draft Draft) HasRequiredGaps() bool {
	for _, gap := range draft.FactGaps {
		if gap.Required {
			return true
		}
	}

	return false
}

// RequiredGaps returns only gaps marked as required.
func (draft Draft) RequiredGaps() []FactGap {
	result := make([]FactGap, 0)

	for _, gap := range draft.FactGaps {
		if gap.Required {
			result = append(result, gap)
		}
	}

	return result
}

// Clone returns an independent copy of the draft.
func (draft Draft) Clone() Draft {
	cloned := draft

	cloned.Milestones = append(
		[]MilestoneDraft(nil),
		draft.Milestones...,
	)

	cloned.Tasks = append(
		[]TaskDraft(nil),
		draft.Tasks...,
	)

	for i := range cloned.Tasks {
		cloned.Tasks[i].FactKeys = append(
			[]string(nil),
			draft.Tasks[i].FactKeys...,
		)
	}

	cloned.FactReferences = append(
		[]FactReference(nil),
		draft.FactReferences...,
	)

	for i := range cloned.FactReferences {
		cloned.FactReferences[i].Evidence = append(
			[]facts.Evidence(nil),
			draft.FactReferences[i].Evidence...,
		)
	}

	cloned.FactGaps = append(
		[]FactGap(nil),
		draft.FactGaps...,
	)

	return cloned
}
