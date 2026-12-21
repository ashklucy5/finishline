package domain

import (
	"errors"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrInvalid  = errors.New("invalid execution command")
	ErrNotFound = errors.New("execution record not found")
	ErrStale    = errors.New("execution revision is stale")
	ErrConflict = errors.New("execution time conflicts with a commitment or protected calendar block")
	ErrState    = errors.New("execution transition is not allowed")
	ErrLease    = errors.New("execution lease is expired or not owned")
	ErrEvidence = errors.New("confirmed execution evidence is insufficient")
)

const FocusLease = 2 * time.Minute
const ReminderLease = 2 * time.Minute
const PageLimit = 200

type PlanRef struct {
	ProjectID  id.UUID
	Date, Zone string
	Version    int64
}
type Commitment struct {
	ID, TaskID           id.UUID
	Supersedes           *id.UUID
	Plan                 *PlanRef
	Zone                 string
	Start, End           time.Time
	Status               string
	Reason               string
	ResolvedAt           *time.Time
	RemainingMinutes     *int
	CreatedAt, UpdatedAt time.Time
	Revision             int64
}
type CommitCommand struct {
	TaskID       id.UUID
	TaskRevision int64
	Plan         *PlanRef
	Zone         string
	Start, End   time.Time
}
type ResolveCommand struct {
	ID               id.UUID
	Revision         int64
	Status, Reason   string
	RemainingMinutes *int
}
type PostponeCommand struct {
	ID               id.UUID
	Revision         int64
	TaskRevision     int64
	Zone             string
	Start, End       time.Time
	Reason           string
	RemainingMinutes *int
}
type FocusSession struct {
	ID, TaskID                 id.UUID
	CommitmentID, LifeAreaID   *id.UUID
	TaskType                   string
	PlannedMinutes             *int
	Status                     string
	LeaseToken                 *id.UUID
	LeaseExpires               *time.Time
	Started, Observed, Updated time.Time
	Ended                      *time.Time
	Revision                   int64
	ActiveMillis               int64
}
type StartFocusCommand struct {
	TaskID         id.UUID
	TaskRevision   int64
	CommitmentID   *id.UUID
	PlannedMinutes *int
}
type FocusCommand struct {
	ID, Token id.UUID
	Revision  int64
	Action    string
}
type SessionReview struct {
	SessionID                           id.UUID
	Version                             int64
	Outcome                             string
	ConfirmedMillis                     int64
	RemainingMinutes                    *int
	Obstacles, ProgressNote, NextAction string
	ReviewedAt                          time.Time
}
type ReviewCommand struct {
	SessionID                           id.UUID
	ExpectedVersion                     int64
	Outcome                             string
	ConfirmedMillis                     int64
	RemainingMinutes                    *int
	Obstacles, ProgressNote, NextAction string
}
type AccountabilityReview struct {
	ID, TaskID                   id.UUID
	CommitmentID                 *id.UUID
	Decision, Reason, NextAction string
	ReviewedAt                   time.Time
}
type AccountabilityCommand struct {
	TaskID                       id.UUID
	CommitmentID                 *id.UUID
	Decision, Reason, NextAction string
}
type AccountabilitySummary struct {
	TaskID                                             id.UUID
	Fulfilled, Missed, Postponed, Cancelled, Committed int
	RepeatedPostponement                               bool
	Reviews                                            []AccountabilityReview
	LatestRemainingMinutes                             *int
}
type EffortObservation struct {
	TaskID, LifeAreaID id.UUID
	TaskType           string
	ActiveMinutes      int
	CompletedAt        time.Time
}
type ReminderRule struct {
	ID, TaskID                 id.UUID
	CommitmentID               *id.UUID
	Kind, Zone                 string
	DueAt                      *time.Time
	OffsetMinutes              *int
	Enabled                    bool
	QuietStart, QuietEnd       *int
	MaxRetries, MaxEscalations int
	EscalationMinutes          *int
	CreatedAt, UpdatedAt       time.Time
	Revision                   int64
}
type ReminderRuleCommand struct {
	TaskID                     id.UUID
	CommitmentID               *id.UUID
	DescendantsOnly            bool
	Kind, Zone                 string
	DueAt                      *time.Time
	OffsetMinutes              *int
	QuietStart, QuietEnd       *int
	MaxRetries, MaxEscalations int
	EscalationMinutes          *int
}
type Reminder struct {
	ID, RuleID, TaskID              id.UUID
	OccurrenceKey                   string
	RuleRevision                    int64
	Due, Available                  time.Time
	Status                          string
	LeaseToken                      *id.UUID
	LeaseExpires                    *time.Time
	Attempts, Escalation            int
	Registered, Delivered, Resolved *time.Time
	LastError                       string
	Created, Updated                time.Time
	Revision                        int64
}
type ReminderCommand struct {
	ID       id.UUID
	Token    *id.UUID
	Revision int64
	Action   string
	Until    *time.Time
	Error    string
}
type TickResult struct{ ExpiredFocus, ResolvedCommitments, ReminderChanges int }

func Text(v string, max int, required bool) bool {
	return utf8.ValidString(v) && !strings.ContainsRune(v, 0) && utf8.RuneCountInString(v) <= max && (!required || strings.TrimSpace(v) != "")
}
func ValidTime(t time.Time) bool { return !t.IsZero() && t.UnixMilli() >= 0 && t.Year() <= 9999 }
func Zone(v string) (*time.Location, error) {
	if v == "" || v == "Local" || strings.TrimSpace(v) != v || len(v) > 100 {
		return nil, ErrInvalid
	}
	loc, err := time.LoadLocation(v)
	if err != nil {
		return nil, ErrInvalid
	}
	return loc, nil
}
func Minutes(v *int, minimum int) bool { return v == nil || (*v >= minimum && *v <= 5256000) }
func ValidWindow(start, end, now time.Time, zone string) bool {
	if _, err := Zone(zone); err != nil {
		return false
	}
	return ValidTime(start) && ValidTime(end) && !start.Before(now) && end.After(start) && end.Sub(start) <= 31*24*time.Hour
}
func IsOneOf(s string, values ...string) bool {
	for _, v := range values {
		if s == v {
			return true
		}
	}
	return false
}
