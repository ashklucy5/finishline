package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrInvalidContext     = errors.New("invalid memory context query")
	ErrContextNotFound    = errors.New("memory context record not found or archived")
	ErrContextScope       = errors.New("task does not belong to the requested project")
	ErrContextUnavailable = errors.New("scoped memory source unavailable")
)

type ContextQuery struct {
	ProjectID, TaskID *id.UUID
	Text              string
	Limit             int
}

func (q ContextQuery) Normalize() (ContextQuery, error) {
	if q.Limit == 0 {
		q.Limit = 10
	}

	q.Text = strings.TrimSpace(q.Text)

	if (q.ProjectID == nil && q.TaskID == nil) ||
		(q.ProjectID != nil && q.ProjectID.IsZero()) ||
		(q.TaskID != nil && q.TaskID.IsZero()) ||
		q.Limit < 1 || q.Limit > 25 ||
		!utf8.ValidString(q.Text) ||
		utf8.RuneCountInString(q.Text) > 1000 ||
		strings.ContainsRune(q.Text, 0) {
		return ContextQuery{}, ErrInvalidContext
	}

	if q.ProjectID != nil {
		v := *q.ProjectID
		q.ProjectID = &v
	}

	if q.TaskID != nil {
		v := *q.TaskID
		q.TaskID = &v
	}

	return q, nil
}

type ContextSearch struct {
	Query           ContextQuery
	MatchExpression string
	Terms           []string
	TermsTruncated  bool
}

type ContextEntity struct {
	ID                                id.UUID
	ProjectID, ParentID               *id.UUID
	Title, Status, DescriptionExcerpt string
	Revision                          int64
	UpdatedAt                         time.Time
}

type MemoryItem struct {
	Kind, Relationship                          string
	ID, OwnerID                                 id.UUID
	Title, Excerpt, Decision, Rationale         string
	Revision                                    int64
	UpdatedAt                                   time.Time
	Truncated                                   bool
	RecordedAttachments, UnavailableAttachments int64
	MatchSnippet                                string
	LexicalRank                                 *float64
}

type MemoryPage struct {
	Items   []MemoryItem
	HasMore bool
}

type ContextGoal struct {
	ID                                      id.UUID
	Title, Status, Outcome, SuccessCriteria string
	Revision                                int64
	DirectTask, LinkedProject               bool
	ContributionWeight                      *float64
}

type ContextDeliverable struct {
	ID                                      id.UUID
	Title, Status, AcceptanceCriteria, Role string
	Revision                                int64
}

type ContextCriterion struct {
	ID                                                 id.UUID
	Title, Description, Status, Evidence, WaiverReason string
	Required                                           bool
	Revision                                           int64
}

type ContextDependency struct {
	PredecessorID id.UUID
	Type          string
	LagMinutes    int
	InScope       bool
	Title, Status string
	Revision      int64
}

type ContextReview struct {
	Version                         int64
	Outcome                         string
	ConfirmedMillis                 int64
	RemainingMinutes                *int64
	Obstacles, Progress, NextAction string
	ReviewedAt                      time.Time
}

type ContextFocus struct {
	ID                 id.UUID
	Status             string
	StartedAt          time.Time
	EndedAt            *time.Time
	Revision           int64
	StartTimeAmbiguous bool
	Review             *ContextReview
}

type ContextAccountability struct {
	ID                           id.UUID
	Decision, Reason, NextAction string
	ReviewedAt                   time.Time
}

type ContextCommitment struct {
	ID               id.UUID
	Status, Reason   string
	Start, End       time.Time
	Revision         int64
	RemainingMinutes *int64
}

type ContextSnapshot struct {
	Query                 ContextQuery
	AsOf                  time.Time
	Project, Task, Parent *ContextEntity
	RecentNotes           MemoryPage
	RecentDecisions       MemoryPage
	Matches               MemoryPage
	SearchTerms           []string
	TermsTruncated        bool
	Goals                 []ContextGoal
	GoalsTruncated        bool
	Deliverables          []ContextDeliverable
	DeliverablesTruncated bool
	Criteria              []ContextCriterion
	CriteriaTruncated     bool
	OpenRequiredCriteria  int64
	Dependencies          []ContextDependency
	DependenciesTruncated bool
	LatestFocus           *ContextFocus
	LatestAccountability  *ContextAccountability
	LatestCommitment      *ContextCommitment
	DocumentCoverage      DocumentCoverage
	DocumentMatches       DocumentMatchPage
}
