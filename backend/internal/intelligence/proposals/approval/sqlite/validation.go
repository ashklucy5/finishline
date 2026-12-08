package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals"
	approval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"

	goalmetricssqlite "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/infrastructure/sqlite"
	goalssqlite "github.com/ashklucy5/finishline/backend/internal/features/goals/infrastructure/sqlite"
	lifeareassqlite "github.com/ashklucy5/finishline/backend/internal/features/lifeareas/infrastructure/sqlite"
	projectdomain "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	projectsqlite "github.com/ashklucy5/finishline/backend/internal/features/projects/infrastructure/sqlite"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
)

func validateCommitRequest(request approval.CommitRequest) error {
	if request.ProposalID.IsZero() ||
		request.ProposalRevision < 1 ||
		request.Proposal.SchemaVersion != proposals.CurrentSchemaVersion {
		return approval.ErrInvalidApproval
	}

	proposalID, err := id.Parse(request.Proposal.ID)
	if err != nil || proposalID != request.ProposalID {
		return approval.ErrInvalidApproval
	}

	if request.Proposal.Revision != request.ProposalRevision ||
		request.Proposal.CreatedAt.IsZero() ||
		request.CommittedAt.IsZero() ||
		request.CommittedAt.Before(request.Proposal.CreatedAt) {
		return approval.ErrInvalidApproval
	}

	if strings.TrimSpace(request.Actor) == "" ||
		len([]rune(request.Actor)) > 128 {
		return approval.ErrInvalidApprovalActor
	}

	if len(request.ReviewEvents) == 0 {
		return approval.ErrInvalidApproval
	}

	last := request.ReviewEvents[len(request.ReviewEvents)-1]

	if last.Kind != proposals.ReviewEventApproved ||
		last.ProposalRevision != request.ProposalRevision ||
		last.Actor != request.Actor ||
		!last.OccurredAt.Equal(request.CommittedAt) {
		return approval.ErrInvalidApproval
	}

	for _, gap := range request.Proposal.FactGaps {
		if gap.RequiredForInstantiation {
			return approval.ErrProposalNeedsClarification
		}
	}

	return validateCommitEntities(request)
}

func validateCommitEntities(request approval.CommitRequest) error {
	if request.Project == nil {
		return approval.ErrInvalidApprovalPlan
	}

	project := request.Project.Snapshot()

	if project.ID.IsZero() ||
		project.Revision != 1 ||
		project.Status != projectdomain.StatusPlanning ||
		project.DeletedAt != nil ||
		project.Title != request.Proposal.Objective.Title ||
		project.Description != request.Proposal.Objective.Description {
		return approval.ErrInvalidApprovalPlan
	}

	if len(request.Milestones) != len(request.Proposal.Milestones) ||
		len(request.Tasks) != len(request.Proposal.Tasks) {
		return approval.ErrInvalidApprovalPlan
	}

	localIDs := make(map[string]struct{})
	milestoneIDs := make(map[string]id.UUID)
	milestoneSequences := make(map[int]struct{})

	documentMilestones := make(
		map[string]proposals.Milestone,
		len(request.Proposal.Milestones),
	)

	for _, item := range request.Proposal.Milestones {
		if !validLocalID(item.LocalID) {
			return approval.ErrInvalidApprovalPlan
		}
		if _, exists := localIDs[item.LocalID]; exists {
			return approval.ErrInvalidApprovalPlan
		}
		localIDs[item.LocalID] = struct{}{}
		documentMilestones[item.LocalID] = item
	}

	for _, item := range request.Milestones {
		if !validLocalID(item.LocalID) || item.Milestone == nil {
			return approval.ErrInvalidApprovalPlan
		}

		document, exists := documentMilestones[item.LocalID]
		if !exists {
			return approval.ErrInvalidApprovalPlan
		}

		s := item.Milestone.Snapshot()

		if s.ID.IsZero() ||
			s.ProjectID != project.ID ||
			s.Revision != 1 ||
			s.Status != projectdomain.MilestoneStatusPlanned ||
			s.DeletedAt != nil ||
			s.Sequence < 0 ||
			s.Title != document.Title ||
			s.Description != document.Description ||
			s.Sequence != document.Sequence {
			return approval.ErrInvalidApprovalPlan
		}

		if _, exists := milestoneIDs[item.LocalID]; exists {
			return approval.ErrInvalidApprovalPlan
		}
		if _, exists := milestoneSequences[s.Sequence]; exists {
			return approval.ErrInvalidApprovalPlan
		}

		milestoneIDs[item.LocalID] = s.ID
		milestoneSequences[s.Sequence] = struct{}{}
	}

	documentTasks := make(
		map[string]proposals.Task,
		len(request.Proposal.Tasks),
	)

	for _, item := range request.Proposal.Tasks {
		if !validLocalID(item.LocalID) {
			return approval.ErrInvalidApprovalPlan
		}
		if _, exists := localIDs[item.LocalID]; exists {
			return approval.ErrInvalidApprovalPlan
		}
		localIDs[item.LocalID] = struct{}{}
		documentTasks[item.LocalID] = item
	}

	seenTaskIDs := make(map[id.UUID]struct{})

	for _, item := range request.Tasks {
		if !validLocalID(item.LocalID) || item.Task == nil {
			return approval.ErrInvalidApprovalPlan
		}

		document, exists := documentTasks[item.LocalID]
		if !exists {
			return approval.ErrInvalidApprovalPlan
		}

		s := item.Task.Snapshot()

		if s.ID.IsZero() ||
			s.ProjectID == nil ||
			*s.ProjectID != project.ID ||
			s.Revision != 1 ||
			s.Status != taskdomain.TaskStatusReady ||
			s.Type != taskdomain.TaskTypeTask ||
			s.Priority != taskdomain.TaskPriority3 ||
			s.DeletedAt != nil ||
			s.Title != document.Title ||
			s.Description != document.Description {
			return approval.ErrInvalidApprovalPlan
		}

		if _, exists := seenTaskIDs[s.ID]; exists {
			return approval.ErrInvalidApprovalPlan
		}
		seenTaskIDs[s.ID] = struct{}{}

		if document.MilestoneLocalID == "" {
			if s.MilestoneID != nil {
				return approval.ErrInvalidApprovalPlan
			}
		} else {
			expectedMilestoneID, exists := milestoneIDs[document.MilestoneLocalID]
			if !exists ||
				s.MilestoneID == nil ||
				*s.MilestoneID != expectedMilestoneID {
				return approval.ErrInvalidApprovalPlan
			}
		}

		if item.Position != document.Position ||
			item.ActivityLevel != document.ActivityLevel ||
			!item.ActivityLevel.IsValid() ||
			!equalStrings(item.FactKeys, document.FactKeys) {
			return approval.ErrInvalidApprovalPlan
		}

		if !validFactKeys(item.FactKeys) {
			return approval.ErrInvalidApprovalPlan
		}
	}

	return nil
}

func validateSourceRevisions(
	ctx context.Context,
	tx *sql.Tx,
	revisions []proposals.SourceRevision,
) error {
	seen := make(map[string]struct{}, len(revisions))

	for _, revision := range revisions {
		if revision.EntityType == "" ||
			revision.Revision < 1 ||
			len(revision.Fields) == 0 {
			return proposals.ErrInvalidSourceRevision
		}

		entityID, err := id.Parse(revision.EntityID)
		if err != nil || entityID.IsZero() {
			return proposals.ErrInvalidSourceRevision
		}

		key := revision.EntityType + "\x00" + revision.EntityID
		if _, exists := seen[key]; exists {
			return proposals.ErrInvalidSourceRevision
		}
		seen[key] = struct{}{}

		for _, field := range revision.Fields {
			if strings.TrimSpace(field) == "" {
				return proposals.ErrInvalidSourceRevision
			}
		}

		var actual int64

		switch revision.EntityType {
		case "life_area":
			actual, err = lifeareassqlite.LifeAreaRevisionInTransaction(
				ctx, tx, entityID,
			)
		case "goal":
			actual, err = goalssqlite.GoalRevisionInTransaction(
				ctx, tx, entityID,
			)
		case "goal_metric":
			actual, err = goalmetricssqlite.GoalMetricRevisionInTransaction(
				ctx, tx, entityID,
			)
		case "project":
			actual, err = projectsqlite.ProjectRevisionInTransaction(
				ctx, tx, entityID,
			)
		case "milestone":
			actual, err = projectsqlite.MilestoneRevisionInTransaction(
				ctx, tx, entityID,
			)
		case "deliverable":
			actual, err = projectsqlite.DeliverableRevisionInTransaction(
				ctx, tx, entityID,
			)
		case "task":
			actual, err = tasksqlite.TaskRevisionInTransaction(
				ctx, tx, entityID,
			)
		default:
			return fmt.Errorf(
				"%w: %s",
				approval.ErrUnsupportedSourceRevisionEntity,
				revision.EntityType,
			)
		}

		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf(
				"%w: %s %s no longer exists or is archived",
				approval.ErrSourceRevisionConflict,
				revision.EntityType,
				revision.EntityID,
			)
		}

		if err != nil {
			return fmt.Errorf(
				"read source revision for %s %s: %w",
				revision.EntityType,
				revision.EntityID,
				err,
			)
		}

		if actual != revision.Revision {
			return fmt.Errorf(
				"%w: %s %s expected revision %d, current revision %d",
				approval.ErrSourceRevisionConflict,
				revision.EntityType,
				revision.EntityID,
				revision.Revision,
				actual,
			)
		}
	}

	return nil
}

func validLocalID(value string) bool {
	if value == "" || len(value) > 80 ||
		value[0] == '-' || value[len(value)-1] == '-' {
		return false
	}

	previousHyphen := false

	for i := 0; i < len(value); i++ {
		c := value[i]

		if c == '-' {
			if previousHyphen {
				return false
			}
			previousHyphen = true
			continue
		}

		previousHyphen = false

		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			return false
		}
	}

	return true
}

func validFactKeys(values []string) bool {
	seen := make(map[string]struct{}, len(values))

	for _, value := range values {
		if value == "" || len(value) > 128 {
			return false
		}

		for _, segment := range strings.Split(value, ".") {
			if segment == "" {
				return false
			}
			for i := 0; i < len(segment); i++ {
				c := segment[i]
				if !((c >= 'a' && c <= 'z') ||
					(c >= '0' && c <= '9') ||
					(i > 0 && c == '_')) {
					return false
				}
			}
		}

		if _, exists := seen[value]; exists {
			return false
		}
		seen[value] = struct{}{}
	}

	return true
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}
