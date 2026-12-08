package proposals

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
)

const maxProposalEditOperations = 1000

type ObjectivePatch struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
}

type MilestonePatch struct {
	LocalID     string  `json:"local_id"`
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Sequence    *int    `json:"sequence,omitempty"`
}

type TaskPatch struct {
	LocalID          string                   `json:"local_id"`
	Title            *string                  `json:"title,omitempty"`
	Description      *string                  `json:"description,omitempty"`
	MilestoneLocalID *string                  `json:"milestone_local_id,omitempty"`
	Position         *int                     `json:"position,omitempty"`
	ActivityLevel    *templates.ActivityLevel `json:"activity_level,omitempty"`
	FactKeys         *[]string                `json:"fact_keys,omitempty"`
}

// Evidence, fact statuses, assumptions, rule outputs, clarification questions,
// source metadata and source revisions are read-only in this batch.
type EditProposalCommand struct {
	ExpectedRevision   int64            `json:"expected_revision"`
	OccurredAt         time.Time        `json:"occurred_at"`
	Actor              string           `json:"actor"`
	Objective          *ObjectivePatch  `json:"objective,omitempty"`
	AddMilestones      []Milestone      `json:"add_milestones,omitempty"`
	UpdateMilestones   []MilestonePatch `json:"update_milestones,omitempty"`
	RemoveMilestoneIDs []string         `json:"remove_milestone_ids,omitempty"`
	AddTasks           []Task           `json:"add_tasks,omitempty"`
	UpdateTasks        []TaskPatch      `json:"update_tasks,omitempty"`
	RemoveTaskIDs      []string         `json:"remove_task_ids,omitempty"`
}

type RejectProposalCommand struct {
	ExpectedRevision int64     `json:"expected_revision"`
	OccurredAt       time.Time `json:"occurred_at"`
	Actor            string    `json:"actor"`
	Reason           string    `json:"reason"`
}

type ReadyForApprovalCommand struct {
	ExpectedRevision int64     `json:"expected_revision"`
	OccurredAt       time.Time `json:"occurred_at"`
	Actor            string    `json:"actor"`
}

// Edit returns a new immutable review session with a new proposal revision.
// The original proposal and review session remain unchanged.
func (review *ProposalReview) Edit(
	command EditProposalCommand,
) (*ProposalReview, error) {
	if err := review.ensurePending(command.ExpectedRevision); err != nil {
		return nil, err
	}

	actor, occurredAt, err := review.validateEventInput(
		command.Actor,
		command.OccurredAt,
	)
	if err != nil {
		return nil, err
	}

	if command.ExpectedRevision == math.MaxInt64 {
		return nil, ErrInvalidProposalRevision
	}

	operationCount := countEditOperations(command)

	if operationCount == 0 {
		return nil, ErrEmptyProposalEdit
	}

	if operationCount > maxProposalEditOperations {
		return nil, ErrInvalidProposalEdit
	}

	document := review.proposal.Document()
	before := cloneDocument(document)
	changed := make(map[string]struct{})

	if command.Objective != nil {
		if command.Objective.Title == nil &&
			command.Objective.Description == nil {
			return nil, ErrEmptyProposalEdit
		}

		beforeObjective := document.Objective

		if command.Objective.Title != nil {
			document.Objective.Title = strings.TrimSpace(
				*command.Objective.Title,
			)
		}

		if command.Objective.Description != nil {
			document.Objective.Description = strings.TrimSpace(
				*command.Objective.Description,
			)
		}

		if document.Objective != beforeObjective {
			changed["objective"] = struct{}{}
		}
	}

	if err := applyMilestoneEdits(
		&document,
		command,
		changed,
	); err != nil {
		return nil, err
	}

	if err := applyTaskEdits(
		&document,
		command,
		changed,
	); err != nil {
		return nil, err
	}

	sortProposalWorkItems(&document)

	if reflect.DeepEqual(before, document) {
		return nil, ErrEmptyProposalEdit
	}

	document.Revision++

	if err := validateReviewDocument(document); err != nil {
		return nil, fmt.Errorf(
			"%w: %v",
			ErrInvalidProposalEdit,
			err,
		)
	}

	changedIDs := make([]string, 0, len(changed))

	for value := range changed {
		changedIDs = append(changedIDs, value)
	}

	sort.Strings(changedIDs)

	next := review.clone()

	next.proposal = &Proposal{
		document: cloneDocument(document),
	}
	next.status = ReviewStatusPending

	next.events = append(next.events, ReviewEvent{
		Sequence:         int64(len(next.events) + 1),
		Kind:             ReviewEventEdited,
		ProposalRevision: document.Revision,
		OccurredAt:       occurredAt,
		Actor:            actor,
		Summary:          "Proposal content edited; review is required again",
		ChangedItemIDs:   changedIDs,
	})

	return next, nil
}

func countEditOperations(command EditProposalCommand) int {
	count := len(command.AddMilestones) +
		len(command.UpdateMilestones) +
		len(command.RemoveMilestoneIDs) +
		len(command.AddTasks) +
		len(command.UpdateTasks) +
		len(command.RemoveTaskIDs)

	if command.Objective != nil {
		count++
	}

	return count
}

func applyMilestoneEdits(
	document *ProposalDocument,
	command EditProposalCommand,
	changed map[string]struct{},
) error {
	indexes := make(map[string]int, len(document.Milestones))

	for i, item := range document.Milestones {
		indexes[item.LocalID] = i
	}

	updated := make(map[string]struct{}, len(command.UpdateMilestones))

	for _, patch := range command.UpdateMilestones {
		if !validStableID(patch.LocalID) ||
			(patch.Title == nil &&
				patch.Description == nil &&
				patch.Sequence == nil) {
			return ErrInvalidProposalEdit
		}

		if _, exists := updated[patch.LocalID]; exists {
			return ErrInvalidProposalEdit
		}

		updated[patch.LocalID] = struct{}{}

		index, exists := indexes[patch.LocalID]
		if !exists {
			return fmt.Errorf(
				"%w: unknown milestone %s",
				ErrInvalidProposalEdit,
				patch.LocalID,
			)
		}

		beforeItem := document.Milestones[index]

		if patch.Title != nil {
			document.Milestones[index].Title = strings.TrimSpace(
				*patch.Title,
			)
		}

		if patch.Description != nil {
			document.Milestones[index].Description = strings.TrimSpace(
				*patch.Description,
			)
		}

		if patch.Sequence != nil {
			document.Milestones[index].Sequence = *patch.Sequence
		}

		if document.Milestones[index] != beforeItem {
			changed[patch.LocalID] = struct{}{}
		}
	}

	removed := make(map[string]struct{}, len(command.RemoveMilestoneIDs))

	for _, localID := range command.RemoveMilestoneIDs {
		if !validStableID(localID) {
			return ErrInvalidProposalEdit
		}

		if _, exists := removed[localID]; exists {
			return ErrInvalidProposalEdit
		}

		if _, exists := indexes[localID]; !exists {
			return fmt.Errorf(
				"%w: unknown milestone %s",
				ErrInvalidProposalEdit,
				localID,
			)
		}

		if _, alsoUpdated := updated[localID]; alsoUpdated {
			return ErrInvalidProposalEdit
		}

		removed[localID] = struct{}{}
		changed[localID] = struct{}{}
	}

	added := make(map[string]struct{}, len(command.AddMilestones))

	for _, item := range command.AddMilestones {
		if !validStableID(item.LocalID) ||
			strings.TrimSpace(item.Title) == "" ||
			len([]rune(item.Title)) > 200 ||
			len([]rune(item.Description)) > 2000 ||
			item.Sequence < 0 {
			return ErrInvalidProposalEdit
		}

		if _, exists := indexes[item.LocalID]; exists {
			return ErrInvalidProposalEdit
		}

		if _, exists := added[item.LocalID]; exists {
			return ErrInvalidProposalEdit
		}

		added[item.LocalID] = struct{}{}

		document.Milestones = append(
			document.Milestones,
			Milestone{
				LocalID:     item.LocalID,
				Title:       strings.TrimSpace(item.Title),
				Description: strings.TrimSpace(item.Description),
				Sequence:    item.Sequence,
			},
		)

		changed[item.LocalID] = struct{}{}
	}

	if len(removed) > 0 {
		filtered := make(
			[]Milestone,
			0,
			len(document.Milestones)-len(removed),
		)

		for _, item := range document.Milestones {
			if _, remove := removed[item.LocalID]; !remove {
				filtered = append(filtered, item)
			}
		}

		document.Milestones = filtered
	}

	return nil
}

func applyTaskEdits(
	document *ProposalDocument,
	command EditProposalCommand,
	changed map[string]struct{},
) error {
	indexes := make(map[string]int, len(document.Tasks))

	for i, item := range document.Tasks {
		indexes[item.LocalID] = i
	}

	updated := make(map[string]struct{}, len(command.UpdateTasks))

	for _, patch := range command.UpdateTasks {
		if !validStableID(patch.LocalID) ||
			(patch.Title == nil &&
				patch.Description == nil &&
				patch.MilestoneLocalID == nil &&
				patch.Position == nil &&
				patch.ActivityLevel == nil &&
				patch.FactKeys == nil) {
			return ErrInvalidProposalEdit
		}

		if _, exists := updated[patch.LocalID]; exists {
			return ErrInvalidProposalEdit
		}

		updated[patch.LocalID] = struct{}{}

		index, exists := indexes[patch.LocalID]
		if !exists {
			return fmt.Errorf(
				"%w: unknown task %s",
				ErrInvalidProposalEdit,
				patch.LocalID,
			)
		}

		beforeItem := document.Tasks[index]

		if patch.Title != nil {
			document.Tasks[index].Title = strings.TrimSpace(
				*patch.Title,
			)
		}

		if patch.Description != nil {
			document.Tasks[index].Description = strings.TrimSpace(
				*patch.Description,
			)
		}

		if patch.MilestoneLocalID != nil {
			document.Tasks[index].MilestoneLocalID = strings.TrimSpace(
				*patch.MilestoneLocalID,
			)
		}

		if patch.Position != nil {
			document.Tasks[index].Position = *patch.Position
		}

		if patch.ActivityLevel != nil {
			document.Tasks[index].ActivityLevel = *patch.ActivityLevel
		}

		if patch.FactKeys != nil {
			keys := append([]string(nil), (*patch.FactKeys)...)

			for i := range keys {
				keys[i] = strings.TrimSpace(keys[i])
			}

			document.Tasks[index].FactKeys = keys
		}

		if !reflect.DeepEqual(beforeItem, document.Tasks[index]) {
			changed[patch.LocalID] = struct{}{}
		}
	}

	removed := make(map[string]struct{}, len(command.RemoveTaskIDs))

	for _, localID := range command.RemoveTaskIDs {
		if !validStableID(localID) {
			return ErrInvalidProposalEdit
		}

		if _, exists := removed[localID]; exists {
			return ErrInvalidProposalEdit
		}

		if _, exists := indexes[localID]; !exists {
			return fmt.Errorf(
				"%w: unknown task %s",
				ErrInvalidProposalEdit,
				localID,
			)
		}

		if _, alsoUpdated := updated[localID]; alsoUpdated {
			return ErrInvalidProposalEdit
		}

		removed[localID] = struct{}{}
		changed[localID] = struct{}{}
	}

	added := make(map[string]struct{}, len(command.AddTasks))

	for _, item := range command.AddTasks {
		if !validStableID(item.LocalID) ||
			strings.TrimSpace(item.Title) == "" ||
			len([]rune(item.Title)) > 200 ||
			len([]rune(item.Description)) > 2000 ||
			item.Position < 0 ||
			!item.ActivityLevel.IsValid() {
			return ErrInvalidProposalEdit
		}

		if _, exists := indexes[item.LocalID]; exists {
			return ErrInvalidProposalEdit
		}

		if _, exists := added[item.LocalID]; exists {
			return ErrInvalidProposalEdit
		}

		added[item.LocalID] = struct{}{}

		keys := append([]string(nil), item.FactKeys...)

		for i := range keys {
			keys[i] = strings.TrimSpace(keys[i])
		}

		document.Tasks = append(
			document.Tasks,
			Task{
				LocalID:          item.LocalID,
				Title:            strings.TrimSpace(item.Title),
				Description:      strings.TrimSpace(item.Description),
				MilestoneLocalID: strings.TrimSpace(item.MilestoneLocalID),
				Position:         item.Position,
				ActivityLevel:    item.ActivityLevel,
				FactKeys:         keys,
			},
		)

		changed[item.LocalID] = struct{}{}
	}

	if len(removed) > 0 {
		filtered := make(
			[]Task,
			0,
			len(document.Tasks)-len(removed),
		)

		for _, item := range document.Tasks {
			if _, remove := removed[item.LocalID]; !remove {
				filtered = append(filtered, item)
			}
		}

		document.Tasks = filtered
	}

	return nil
}

func sortProposalWorkItems(document *ProposalDocument) {
	sort.Slice(document.Milestones, func(i, j int) bool {
		if document.Milestones[i].Sequence != document.Milestones[j].Sequence {
			return document.Milestones[i].Sequence < document.Milestones[j].Sequence
		}

		return document.Milestones[i].LocalID < document.Milestones[j].LocalID
	})

	milestoneOrder := make(map[string]int, len(document.Milestones))

	for index, milestone := range document.Milestones {
		milestoneOrder[milestone.LocalID] = index
	}

	sort.Slice(document.Tasks, func(i, j int) bool {
		left := document.Tasks[i]
		right := document.Tasks[j]

		if left.MilestoneLocalID != right.MilestoneLocalID {
			if left.MilestoneLocalID == "" {
				return false
			}

			if right.MilestoneLocalID == "" {
				return true
			}

			return milestoneOrder[left.MilestoneLocalID] <
				milestoneOrder[right.MilestoneLocalID]
		}

		if left.Position != right.Position {
			return left.Position < right.Position
		}

		return left.LocalID < right.LocalID
	})
}
