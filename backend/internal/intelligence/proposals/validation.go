package proposals

import (
	"fmt"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

func validateDraft(draft decomposition.Draft) error {
	if strings.TrimSpace(draft.Objective.Title) == "" ||
		len([]rune(strings.TrimSpace(draft.Objective.Title))) > 200 ||
		len([]rune(strings.TrimSpace(draft.Objective.Description))) > 2000 {
		return ErrInvalidProposalDraft
	}

	switch draft.Source.Kind {
	case decomposition.SourceKindTemplate:
		if !validStableID(draft.Source.TemplateID) ||
			!draft.Source.TemplateVersion.IsValid() {
			return ErrInvalidProposalSource
		}
	case decomposition.SourceKindCustomOutline:
		if draft.Source.TemplateID != "" || draft.Source.TemplateVersion.IsValid() {
			return ErrInvalidProposalSource
		}
	default:
		return ErrInvalidProposalSource
	}

	if len(draft.Milestones) > 1000 || len(draft.Tasks) > 1000 ||
		len(draft.FactReferences) > 256 || len(draft.FactGaps) > 256 {
		return ErrInvalidProposalDraft
	}

	localIDs := make(map[string]struct{}, len(draft.Milestones)+len(draft.Tasks))
	milestoneIDs := make(map[string]struct{}, len(draft.Milestones))
	factKeys := make(map[string]struct{}, len(draft.FactReferences)+len(draft.FactGaps))
	milestonePositions := make(map[int]struct{}, len(draft.Milestones))
	taskPositions := make(map[string]struct{}, len(draft.Tasks))

	for _, milestone := range draft.Milestones {
		if !validStableID(milestone.ID) ||
			strings.TrimSpace(milestone.Title) == "" ||
			len([]rune(milestone.Title)) > 200 ||
			len([]rune(milestone.Description)) > 2000 ||
			milestone.Sequence < 0 {
			return fmt.Errorf("%w: milestone %q", ErrInvalidProposalWorkItem, milestone.ID)
		}
		if _, exists := localIDs[milestone.ID]; exists {
			return fmt.Errorf("%w: %s", ErrDuplicateLocalWorkItemID, milestone.ID)
		}
		if _, exists := milestonePositions[milestone.Sequence]; exists {
			return ErrInvalidProposalWorkItem
		}
		localIDs[milestone.ID] = struct{}{}
		milestoneIDs[milestone.ID] = struct{}{}
		milestonePositions[milestone.Sequence] = struct{}{}
	}

	for _, task := range draft.Tasks {
		if !validStableID(task.ID) ||
			strings.TrimSpace(task.Title) == "" ||
			len([]rune(task.Title)) > 200 ||
			len([]rune(task.Description)) > 2000 ||
			task.Position < 0 ||
			!task.ActivityLevel.IsValid() {
			return fmt.Errorf("%w: task %q", ErrInvalidProposalWorkItem, task.ID)
		}
		if _, exists := localIDs[task.ID]; exists {
			return fmt.Errorf("%w: %s", ErrDuplicateLocalWorkItemID, task.ID)
		}
		if task.MilestoneID != "" {
			if _, exists := milestoneIDs[task.MilestoneID]; !exists {
				return fmt.Errorf("%w: task %s references unknown milestone %s", ErrInvalidProposalWorkItem, task.ID, task.MilestoneID)
			}
		}
		positionKey := task.MilestoneID + "|" + fmt.Sprint(task.Position)
		if _, exists := taskPositions[positionKey]; exists {
			return ErrInvalidProposalWorkItem
		}
		taskPositions[positionKey] = struct{}{}
		localIDs[task.ID] = struct{}{}
	}

	factReferenceKeys := make(map[string]struct{}, len(draft.FactReferences))
	for _, reference := range draft.FactReferences {
		if !validFactKey(reference.Key) || reference.ID.IsZero() ||
			!reference.ValueType.IsValid() || !reference.Status.IsValid() {
			return fmt.Errorf("%w: %s", ErrInvalidProposalFact, reference.Key)
		}
		if _, exists := factReferenceKeys[reference.Key]; exists {
			return fmt.Errorf("%w: %s", ErrDuplicateFactReference, reference.Key)
		}
		factReferenceKeys[reference.Key] = struct{}{}
		factKeys[reference.Key] = struct{}{}
		if reference.Status != facts.FactStatusUnknown && len(reference.Evidence) == 0 {
			return ErrInvalidProposalFact
		}
		for _, evidence := range reference.Evidence {
			if !evidence.IsValid() {
				return ErrInvalidProposalFact
			}
		}
	}

	factGapKeys := make(map[string]struct{}, len(draft.FactGaps))
	for _, gap := range draft.FactGaps {
		if !validFactKey(gap.Key) || !validReasonCode(gap.ReasonCode) ||
			(gap.Status != "" && !gap.Status.IsValid()) ||
			gap.Status == facts.FactStatusConfirmed {
			return fmt.Errorf("%w: gap %s", ErrInvalidProposalFact, gap.Key)
		}
		switch gap.Status {
		case "":
			if gap.ReasonCode != "fact_missing" {
				return ErrInvalidProposalFact
			}
		case facts.FactStatusUnknown:
			if gap.ReasonCode != "fact_unknown" {
				return ErrInvalidProposalFact
			}
		case facts.FactStatusEstimated:
			if gap.ReasonCode != "fact_not_confirmed" {
				return ErrInvalidProposalFact
			}
		}
		if _, exists := factGapKeys[gap.Key]; exists {
			return fmt.Errorf("%w: %s", ErrDuplicateFactGap, gap.Key)
		}
		factGapKeys[gap.Key] = struct{}{}
		factKeys[gap.Key] = struct{}{}
	}

	for _, gap := range draft.FactGaps {
		reference, exists := draftFactReference(draft.FactReferences, gap.Key)
		if gap.Status != "" && !exists {
			return fmt.Errorf("%w: fact gap %s has a status without a fact reference", ErrInvalidProposalFact, gap.Key)
		}
		if exists && (reference.Status == facts.FactStatusConfirmed || gap.Status == "" || reference.Status != gap.Status) {
			return fmt.Errorf("%w: fact gap %s conflicts with its fact reference", ErrInvalidProposalFact, gap.Key)
		}
	}
	for _, reference := range draft.FactReferences {
		if reference.Status == facts.FactStatusConfirmed {
			continue
		}
		gapExists := false
		for _, gap := range draft.FactGaps {
			if gap.Key == reference.Key && gap.Status == reference.Status {
				gapExists = true
				break
			}
		}
		if !gapExists {
			return fmt.Errorf("%w: unconfirmed fact %s has no matching gap", ErrInvalidProposalFact, reference.Key)
		}
	}

	for _, task := range draft.Tasks {
		seen := make(map[string]struct{}, len(task.FactKeys))
		for _, key := range task.FactKeys {
			if !validFactKey(key) {
				return ErrInvalidProposalFact
			}
			if _, exists := seen[key]; exists {
				return ErrInvalidProposalFact
			}
			seen[key] = struct{}{}
			if _, exists := factKeys[key]; !exists {
				return fmt.Errorf("%w: task %s references unrecorded fact %s", ErrInvalidProposalFact, task.ID, key)
			}
		}
	}

	return nil
}

func draftFactReference(values []decomposition.FactReference, key string) (decomposition.FactReference, bool) {
	for _, value := range values {
		if value.Key == key {
			return value, true
		}
	}
	return decomposition.FactReference{}, false
}
