package approval

import (
	"context"
	"time"

	projectdomain "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type MilestoneCommit struct {
	LocalID   string
	Milestone *projectdomain.Milestone
}

type TaskCommit struct {
	LocalID       string
	Task          *taskdomain.Task
	Position      int
	ActivityLevel templates.ActivityLevel
	FactKeys      []string
}

// CommitRequest contains the fully validated domain entities and their
// proposal-local identities. The repository commits the entire request
// atomically.
type CommitRequest struct {
	ProposalID       id.UUID
	ProposalRevision int64
	Actor            string
	CommittedAt      time.Time

	Proposal     proposals.ProposalDocument
	ReviewEvents []proposals.ReviewEvent

	Project       *projectdomain.Project
	Milestones    []MilestoneCommit
	Tasks         []TaskCommit
	CaptureReview *CaptureApprovalEvidence
	Dependencies  []taskdomain.TaskDependency
}

type CommitResult struct {
	ProposalID       string            `json:"proposal_id"`
	ProposalRevision int64             `json:"proposal_revision"`
	ProjectID        string            `json:"project_id"`
	MilestoneIDs     map[string]string `json:"milestone_ids"`
	TaskIDs          map[string]string `json:"task_ids"`
	CommittedAt      time.Time         `json:"committed_at"`
	AlreadyCommitted bool              `json:"already_committed"`
}

type Repository interface {
	Commit(
		ctx context.Context,
		request CommitRequest,
	) (CommitResult, error)
}

type ApproveProposalCommand struct {
	ExpectedRevision int64
	Actor            string
	OccurredAt       time.Time
}

type ApprovalOutcome struct {
	Result CommitResult
	Review *proposals.ProposalReview
}
