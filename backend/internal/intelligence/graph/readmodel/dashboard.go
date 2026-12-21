package readmodel

import (
	"context"
	"errors"
	"time"

	availability "github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	calendar "github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrDashboardUnavailable  = errors.New("dashboard source unavailable")
	ErrInvalidDashboardQuery = errors.New("invalid dashboard query")
)

type DashboardQuery struct {
	ProjectID    *id.UUID
	Limit        int
	HorizonDays  int
	LookbackDays int
}

func (q DashboardQuery) Normalize() (DashboardQuery, error) {
	if q.Limit == 0 {
		q.Limit = 20
	}
	if q.HorizonDays == 0 {
		q.HorizonDays = 14
	}
	if q.LookbackDays == 0 {
		q.LookbackDays = 30
	}

	if q.Limit < 1 || q.Limit > 50 ||
		q.HorizonDays < 1 || q.HorizonDays > 30 ||
		q.LookbackDays < 1 || q.LookbackDays > 90 ||
		(q.ProjectID != nil && q.ProjectID.IsZero()) {
		return DashboardQuery{}, ErrInvalidDashboardQuery
	}

	if q.ProjectID != nil {
		value := *q.ProjectID
		q.ProjectID = &value
	}

	return q, nil
}

type DashboardTaskCounts struct {
	Ready          int
	InProgress     int
	OnHold         int
	Completed      int
	Cancelled      int
	StandaloneOpen int
}

type DashboardTask struct {
	TaskNode

	HasChildren  bool
	HadExecution bool

	// Nil means the current remaining effort is unknown.
	RemainingMinutes *int64

	Setbacks           int64
	BlockedReviews     int64
	UnreviewedSessions int64
	OverdueCommitments int64
}

type DashboardOutcomeCounts struct {
	OpenMilestones       int
	OverdueMilestones    int
	MissedMilestones     int
	PendingDeliverables  int
	RejectedDeliverables int
}

type DashboardProject struct {
	Project       ProjectNode
	GraphRevision int64
	Outcomes      DashboardOutcomeCounts
	Tasks         []DashboardTask
	Dependencies  []DependencyEdge
}

type DashboardFocus struct {
	SessionID      id.UUID
	TaskID         id.UUID
	Status         string
	LeaseExpiresAt time.Time
}

type DashboardSource struct {
	Query           DashboardQuery
	AsOf            time.Time
	LookbackStart   time.Time
	CapacityThrough time.Time
	TotalProjects   int
	Tasks           DashboardTaskCounts
	Inbox           int
	ActiveFocus     *DashboardFocus
	Projects        []DashboardProject
	Rules           []*availability.AvailabilityRule
	Blocks          []*calendar.CalendarBlock
	Reserved        []scheduling.Interval
}

type DashboardRepository interface {
	LoadDashboardSource(
		context.Context,
		DashboardQuery,
	) (DashboardSource, error)
}

// Existing graph adapters remain compatible.
// The production SQLite adapter also implements DashboardRepository.
func (s *Service) LoadDashboardSource(
	ctx context.Context,
	q DashboardQuery,
) (DashboardSource, error) {
	if ctx == nil {
		return DashboardSource{}, ErrInvalidDashboardQuery
	}
	if err := ctx.Err(); err != nil {
		return DashboardSource{}, err
	}
	if s == nil {
		return DashboardSource{}, ErrDashboardUnavailable
	}

	repo, ok := s.repository.(DashboardRepository)
	if !ok {
		return DashboardSource{}, ErrDashboardUnavailable
	}

	return repo.LoadDashboardSource(ctx, q)
}
