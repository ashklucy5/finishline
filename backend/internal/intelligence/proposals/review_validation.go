package proposals

import (
	"fmt"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func validateReviewDocument(document ProposalDocument) error {
	if document.SchemaVersion != CurrentSchemaVersion ||
		document.Revision < 1 ||
		document.CreatedAt.IsZero() {
		return ErrInvalidReview
	}

	if _, err := id.Parse(document.ID); err != nil {
		return ErrInvalidProposalID
	}

	if strings.TrimSpace(document.Objective.Title) == "" ||
		len([]rune(document.Objective.Title)) > 200 ||
		len([]rune(document.Objective.Description)) > 2000 {
		return ErrInvalidProposalDraft
	}

	switch document.Source.Kind {
	case decomposition.SourceKindTemplate:
		if !validStableID(document.Source.TemplateID) ||
			document.Source.TemplateVersion == nil ||
			!document.Source.TemplateVersion.IsValid() {
			return ErrInvalidProposalSource
		}

	case decomposition.SourceKindCustomOutline:
		if document.Source.TemplateID != "" ||
			document.Source.TemplateVersion != nil {
			return ErrInvalidProposalSource
		}

	default:
		return ErrInvalidProposalSource
	}

	if len(document.Milestones) > 1000 ||
		len(document.Tasks) > 1000 {
		return ErrInvalidProposalDraft
	}

	localIDs := make(
		map[string]struct{},
		len(document.Milestones)+len(document.Tasks),
	)

	milestoneIDs := make(
		map[string]struct{},
		len(document.Milestones),
	)

	sequences := make(
		map[int]struct{},
		len(document.Milestones),
	)

	for _, milestone := range document.Milestones {
		if !validStableID(milestone.LocalID) ||
			strings.TrimSpace(milestone.Title) == "" ||
			len([]rune(milestone.Title)) > 200 ||
			len([]rune(milestone.Description)) > 2000 ||
			milestone.Sequence < 0 {
			return fmt.Errorf(
				"%w: milestone %q",
				ErrInvalidProposalWorkItem,
				milestone.LocalID,
			)
		}

		if _, exists := localIDs[milestone.LocalID]; exists {
			return fmt.Errorf(
				"%w: %s",
				ErrDuplicateLocalWorkItemID,
				milestone.LocalID,
			)
		}

		if _, exists := sequences[milestone.Sequence]; exists {
			return fmt.Errorf(
				"%w: duplicate milestone sequence %d",
				ErrInvalidProposalWorkItem,
				milestone.Sequence,
			)
		}

		localIDs[milestone.LocalID] = struct{}{}
		milestoneIDs[milestone.LocalID] = struct{}{}
		sequences[milestone.Sequence] = struct{}{}
	}

	factKeys := make(
		map[string]struct{},
		len(document.FactReferences)+len(document.FactGaps),
	)

	factReferences := make(
		map[string]FactReference,
		len(document.FactReferences),
	)

	for _, reference := range document.FactReferences {
		if !validFactKey(reference.Key) ||
			!reference.ValueType.IsValid() ||
			!reference.Status.IsValid() {
			return ErrInvalidProposalFact
		}

		if _, err := id.Parse(reference.FactID); err != nil {
			return ErrInvalidProposalFact
		}

		if _, exists := factReferences[reference.Key]; exists {
			return ErrDuplicateFactReference
		}

		factReferences[reference.Key] = reference
		factKeys[reference.Key] = struct{}{}

		if reference.Status != facts.FactStatusUnknown &&
			len(reference.Evidence) == 0 {
			return ErrInvalidProposalFact
		}
	}

	gapKeys := make(
		map[string]struct{},
		len(document.FactGaps),
	)

	for _, gap := range document.FactGaps {
		if !validFactKey(gap.Key) ||
			!validReasonCode(gap.ReasonCode) ||
			(gap.Status != "" && !gap.Status.IsValid()) ||
			gap.Status == facts.FactStatusConfirmed {
			return ErrInvalidProposalFact
		}

		if _, exists := gapKeys[gap.Key]; exists {
			return ErrDuplicateFactGap
		}

		gapKeys[gap.Key] = struct{}{}
		factKeys[gap.Key] = struct{}{}

		if reference, exists := factReferences[gap.Key]; exists {
			if gap.Status == "" || reference.Status != gap.Status {
				return ErrInvalidProposalFact
			}
		}
	}

	for key, reference := range factReferences {
		if reference.Status != facts.FactStatusConfirmed {
			if _, exists := gapKeys[key]; !exists {
				return ErrInvalidProposalFact
			}
		}
	}

	positions := make(
		map[string]struct{},
		len(document.Tasks),
	)

	for _, task := range document.Tasks {
		if !validStableID(task.LocalID) ||
			strings.TrimSpace(task.Title) == "" ||
			len([]rune(task.Title)) > 200 ||
			len([]rune(task.Description)) > 2000 ||
			task.Position < 0 ||
			!task.ActivityLevel.IsValid() {
			return fmt.Errorf(
				"%w: task %q",
				ErrInvalidProposalWorkItem,
				task.LocalID,
			)
		}

		if _, exists := localIDs[task.LocalID]; exists {
			return fmt.Errorf(
				"%w: %s",
				ErrDuplicateLocalWorkItemID,
				task.LocalID,
			)
		}

		if task.MilestoneLocalID != "" {
			if _, exists := milestoneIDs[task.MilestoneLocalID]; !exists {
				return fmt.Errorf(
					"%w: task %s references unknown milestone %s",
					ErrInvalidProposalWorkItem,
					task.LocalID,
					task.MilestoneLocalID,
				)
			}
		}

		positionKey := task.MilestoneLocalID +
			"\x00" + fmt.Sprint(task.Position)

		if _, exists := positions[positionKey]; exists {
			return fmt.Errorf(
				"%w: duplicate task position",
				ErrInvalidProposalWorkItem,
			)
		}

		positions[positionKey] = struct{}{}
		localIDs[task.LocalID] = struct{}{}

		seenFacts := make(
			map[string]struct{},
			len(task.FactKeys),
		)

		for _, key := range task.FactKeys {
			if !validFactKey(key) {
				return ErrInvalidProposalFact
			}

			if _, exists := seenFacts[key]; exists {
				return ErrInvalidProposalFact
			}

			seenFacts[key] = struct{}{}

			if _, exists := factKeys[key]; !exists {
				return fmt.Errorf(
					"%w: task %s references unrecorded fact %s",
					ErrInvalidProposalFact,
					task.LocalID,
					key,
				)
			}
		}
	}

	return nil
}
