package decomposition

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
)

// Decomposer converts a validated template or custom outline into
// an in-memory Project/Milestone/Task draft.
//
// It has no database, application service or persistence dependency.
type Decomposer struct{}

func NewDecomposer() *Decomposer {
	return &Decomposer{}
}

// DecomposeFromTemplate expands an optional, validated playbook.
//
// Missing or estimated required facts are recorded as gaps. They do not
// prevent the user from receiving a useful draft.
func (decomposer *Decomposer) DecomposeFromTemplate(
	objective Objective,
	template *templates.ProjectTemplate,
	inputFacts []*facts.Fact,
) (Draft, error) {
	if decomposer == nil {
		return Draft{}, ErrInvalidDecomposer
	}

	if template == nil {
		return Draft{}, ErrInvalidTemplateSource
	}

	return decomposer.decompose(
		objective,
		template.Document(),
		inputFacts,
		Source{
			Kind:            SourceKindTemplate,
			TemplateID:      template.ID(),
			TemplateVersion: template.Version(),
		},
	)
}

// DecomposeFromOutline supports projects without a predefined playbook.
//
// The outline can originate from a user, imported structured data or a
// future intelligence interpretation component. This method validates
// it without assuming a particular project domain.
func (decomposer *Decomposer) DecomposeFromOutline(
	objective Objective,
	outline Outline,
	inputFacts []*facts.Fact,
) (Draft, error) {
	if decomposer == nil {
		return Draft{}, ErrInvalidDecomposer
	}

	document := templates.ProjectTemplateDocument{
		SchemaVersion: templates.CurrentSchemaVersion,
		ID:            "custom-outline",
		Version:       templates.Version{Major: 1},
		Domain:        templates.ProjectDomainGeneral,
		Name:          "Custom decomposition outline",
		FactRequirements: append(
			[]templates.FactRequirement(nil),
			outline.FactRequirements...,
		),
		WorkItems: append(
			[]templates.WorkItemTemplate(nil),
			outline.WorkItems...,
		),
	}

	validated, err := templates.NewProjectTemplate(document)
	if err != nil {
		return Draft{}, fmt.Errorf(
			"%w: %v",
			ErrInvalidOutline,
			err,
		)
	}

	return decomposer.decompose(
		objective,
		validated.Document(),
		inputFacts,
		Source{
			Kind: SourceKindCustomOutline,
		},
	)
}

func (decomposer *Decomposer) decompose(
	objective Objective,
	document templates.ProjectTemplateDocument,
	inputFacts []*facts.Fact,
	source Source,
) (Draft, error) {
	objective.Title = strings.TrimSpace(objective.Title)
	objective.Description = strings.TrimSpace(objective.Description)

	if objective.Title == "" ||
		len([]rune(objective.Title)) > 200 ||
		len([]rune(objective.Description)) > 2000 {
		return Draft{}, ErrInvalidObjective
	}

	input, err := corerules.NewRuleInput(inputFacts...)
	if err != nil {
		return Draft{}, fmt.Errorf(
			"%w: %v",
			ErrInvalidFactReference,
			err,
		)
	}

	draft := Draft{
		Objective:      objective,
		Source:         source,
		Milestones:     make([]MilestoneDraft, 0),
		Tasks:          make([]TaskDraft, 0),
		FactReferences: make([]FactReference, 0),
		FactGaps:       make([]FactGap, 0),
	}

	requirements := make(
		map[string]templates.FactRequirement,
		len(document.FactRequirements),
	)

	for _, requirement := range document.FactRequirements {
		requirements[requirement.Key] = requirement

		item, exists := input.Fact(requirement.Key)

		if !exists {
			draft.FactGaps = append(draft.FactGaps, FactGap{
				Key:        requirement.Key,
				Required:   requirement.RequiredForInstantiation,
				ReasonCode: "fact_missing",
			})
			continue
		}

		if item.ValueType() != requirement.ValueType {
			return Draft{}, fmt.Errorf(
				"%w: %s has %s, expected %s",
				ErrFactTypeMismatch,
				requirement.Key,
				item.ValueType(),
				requirement.ValueType,
			)
		}

		draft.FactReferences = append(
			draft.FactReferences,
			FactReference{
				Key:       item.Key(),
				ID:        item.ID(),
				ValueType: item.ValueType(),
				Status:    item.Status(),
				Evidence:  item.Evidence(),
			},
		)

		if item.Status() != facts.FactStatusConfirmed {
			reasonCode := "fact_not_confirmed"

			if item.Status() == facts.FactStatusUnknown {
				reasonCode = "fact_unknown"
			}

			draft.FactGaps = append(draft.FactGaps, FactGap{
				Key:        requirement.Key,
				Required:   requirement.RequiredForInstantiation,
				Status:     item.Status(),
				ReasonCode: reasonCode,
			})
		}
	}

	if err := mapWorkItems(document.WorkItems, &draft); err != nil {
		return Draft{}, err
	}

	sort.Slice(draft.FactReferences, func(i, j int) bool {
		return draft.FactReferences[i].Key <
			draft.FactReferences[j].Key
	})

	sort.Slice(draft.FactGaps, func(i, j int) bool {
		return draft.FactGaps[i].Key <
			draft.FactGaps[j].Key
	})

	if err := validateDraft(draft, requirements); err != nil {
		return Draft{}, err
	}

	return draft.Clone(), nil
}

func mapWorkItems(
	items []templates.WorkItemTemplate,
	draft *Draft,
) error {
	if len(items) > 1000 {
		return ErrTooManyDecompositionItems
	}

	milestones := make(
		[]templates.WorkItemTemplate,
		0,
		len(items),
	)

	tasks := make(
		[]templates.WorkItemTemplate,
		0,
		len(items),
	)

	for _, item := range items {
		switch item.Kind {
		case templates.WorkItemKindMilestone:
			milestones = append(milestones, item)

		case templates.WorkItemKindTask:
			tasks = append(tasks, item)

		default:
			return ErrInvalidDraft
		}
	}

	// Sort milestones by their declared sequence.
	sort.Slice(milestones, func(i, j int) bool {
		if milestones[i].Position != milestones[j].Position {
			return milestones[i].Position < milestones[j].Position
		}

		return milestones[i].ID < milestones[j].ID
	})

	// Record milestone order so Tasks follow their parent's sequence,
	// rather than alphabetical milestone identifiers.
	milestoneOrder := make(map[string]int, len(milestones))

	for index, milestone := range milestones {
		milestoneOrder[milestone.ID] = index
	}

	// Sort Tasks by:
	// 1. Parent milestone sequence.
	// 2. Task position within that milestone.
	// 3. Stable local Task ID.
	//
	// Unparented Tasks appear after milestone-grouped Tasks.
	sort.Slice(tasks, func(i, j int) bool {
		leftOrder, leftHasParent := milestoneOrder[tasks[i].ParentID]
		rightOrder, rightHasParent := milestoneOrder[tasks[j].ParentID]

		if leftHasParent != rightHasParent {
			return leftHasParent
		}

		if leftHasParent && leftOrder != rightOrder {
			return leftOrder < rightOrder
		}

		if tasks[i].Position != tasks[j].Position {
			return tasks[i].Position < tasks[j].Position
		}

		return tasks[i].ID < tasks[j].ID
	})

	for _, item := range milestones {
		draft.Milestones = append(
			draft.Milestones,
			MilestoneDraft{
				ID:          item.ID,
				Title:       item.Title,
				Description: item.Description,
				Sequence:    item.Position,
			},
		)
	}

	for _, item := range tasks {
		draft.Tasks = append(
			draft.Tasks,
			TaskDraft{
				ID:            item.ID,
				Title:         item.Title,
				Description:   item.Description,
				MilestoneID:   item.ParentID,
				Position:      item.Position,
				ActivityLevel: item.ActivityLevel,
				FactKeys:      sortedFactKeys(item.FactKeys),
			},
		)
	}

	return nil
}

func validateDraft(
	draft Draft,
	requirements map[string]templates.FactRequirement,
) error {
	switch draft.Source.Kind {
	case SourceKindTemplate:
		if draft.Source.TemplateID == "" ||
			!draft.Source.TemplateVersion.IsValid() {
			return ErrInvalidTemplateSource
		}

	case SourceKindCustomOutline:
		if draft.Source.TemplateID != "" ||
			draft.Source.TemplateVersion.IsValid() {
			return ErrInvalidTemplateSource
		}

	default:
		return ErrInvalidDraft
	}

	seen := make(map[string]struct{})

	milestoneIDs := make(map[string]struct{}, len(draft.Milestones))

	for _, milestone := range draft.Milestones {
		if milestone.ID == "" ||
			strings.TrimSpace(milestone.Title) == "" ||
			milestone.Sequence < 0 {
			return ErrInvalidMilestoneDraft
		}

		if _, exists := seen[milestone.ID]; exists {
			return fmt.Errorf(
				"%w: %s",
				ErrDuplicateLocalID,
				milestone.ID,
			)
		}

		seen[milestone.ID] = struct{}{}
		milestoneIDs[milestone.ID] = struct{}{}
	}

	for _, task := range draft.Tasks {
		if task.ID == "" ||
			strings.TrimSpace(task.Title) == "" ||
			task.Position < 0 ||
			!task.ActivityLevel.IsValid() {
			return ErrInvalidTaskDraft
		}

		if _, exists := seen[task.ID]; exists {
			return fmt.Errorf(
				"%w: %s",
				ErrDuplicateLocalID,
				task.ID,
			)
		}

		seen[task.ID] = struct{}{}

		if task.MilestoneID != "" {
			if _, exists := milestoneIDs[task.MilestoneID]; !exists {
				return fmt.Errorf(
					"%w: task %s references %s",
					ErrUnknownMilestoneParent,
					task.ID,
					task.MilestoneID,
				)
			}
		}

		for _, key := range task.FactKeys {
			if _, exists := requirements[key]; !exists {
				return fmt.Errorf(
					"%w: task %s references %s",
					ErrInvalidDraft,
					task.ID,
					key,
				)
			}
		}
	}

	for _, reference := range draft.FactReferences {
		if reference.ID.IsZero() ||
			reference.Key == "" ||
			!reference.ValueType.IsValid() ||
			!reference.Status.IsValid() {
			return ErrInvalidFactReference
		}
	}

	for _, gap := range draft.FactGaps {
		if gap.Key == "" ||
			(gap.ReasonCode != "fact_missing" &&
				gap.ReasonCode != "fact_unknown" &&
				gap.ReasonCode != "fact_not_confirmed") {
			return ErrInvalidFactGap
		}
	}

	return nil
}

func sortedFactKeys(keys []string) []string {
	result := append([]string(nil), keys...)
	sort.Strings(result)
	return result
}
