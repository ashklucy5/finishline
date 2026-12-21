package scheduling

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	ScheduleSnapshotFormat   = 1
	ScheduleAlgorithmVersion = "slots-v1"
)

var (
	ErrInvalidSchedulePlanKey    = errors.New("invalid schedule plan key")
	ErrInvalidScheduleVersion    = errors.New("invalid schedule plan version")
	ErrInvalidScheduleSnapshot   = errors.New("invalid schedule snapshot")
	ErrUnsupportedScheduleFormat = errors.New("unsupported schedule snapshot format")
)

// SchedulePlanKey matches the non-version columns of the database primary key.
type SchedulePlanKey struct {
	ProjectID id.UUID
	PlanDate  string
	TimeZone  string
}

func (k SchedulePlanKey) Validate() error {
	date, err := time.Parse("2006-01-02", k.PlanDate)
	if k.ProjectID.IsZero() || err != nil || date.Format("2006-01-02") != k.PlanDate || date.Year() < 1 ||
		k.TimeZone == "" || k.TimeZone == "Local" || len(k.TimeZone) > 100 || strings.TrimSpace(k.TimeZone) != k.TimeZone {
		return ErrInvalidSchedulePlanKey
	}
	if _, err := time.LoadLocation(k.TimeZone); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSchedulePlanKey, err)
	}
	return nil
}

// ScheduleTaskInput preserves the facts needed to compare historical placements.
// EffectiveDeadline is the actual bound supplied to the allocator, which can
// differ from the original deadline for a flexible or date-only deadline.
// Estimate is the resolved estimate used for placement, not necessarily the
// estimate stored on the Task. Excluded Tasks may have no resolved estimate.
type ScheduleTaskInput struct {
	TaskID            id.UUID                `json:"task_id"`
	Revision          int64                  `json:"revision"`
	Title             string                 `json:"title"`
	Deadline          *task.Deadline         `json:"deadline"`
	EffectiveDeadline *time.Time             `json:"effective_deadline"`
	Estimate          *task.DurationEstimate `json:"estimate"`
}

// ScheduleSnapshot is a format-1 historical daily preview, not a commitment.
// Working and Free are the effective capacity before and after calendar
// subtraction. They record what the allocator saw, not a live revision token.
// Decisions retain allocator order. Neither this structure nor its validation
// proves that the current database still matches the recorded inputs.
type ScheduleSnapshot struct {
	ProjectID        id.UUID             `json:"project_id"`
	GraphRevision    int64               `json:"graph_revision"`
	AlgorithmVersion string              `json:"algorithm_version"`
	PriorityVersion  string              `json:"priority_version"`
	Horizon          Interval            `json:"horizon"`
	Focus            FocusPolicy         `json:"focus"`
	Working          []Interval          `json:"working"`
	Free             []Interval          `json:"free"`
	Tasks            []ScheduleTaskInput `json:"tasks"`
	Decisions        []SlotDecision      `json:"decisions"`
	Feasibility      FeasibilityReport   `json:"feasibility"`
}

// SchedulePlanVersion owns its encoded snapshot. The value is immutable to
// callers; each Snapshot call decodes an independent copy.
type SchedulePlanVersion struct {
	key          SchedulePlanKey
	version      int64
	createdAt    time.Time
	format       int
	snapshotJSON string
}

func NewSchedulePlanVersion(key SchedulePlanKey, version int64, createdAt time.Time, snapshot ScheduleSnapshot) (SchedulePlanVersion, error) {
	if err := snapshot.Validate(key); err != nil {
		return SchedulePlanVersion{}, err
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return SchedulePlanVersion{}, fmt.Errorf("%w: %v", ErrInvalidScheduleSnapshot, err)
	}
	return RestoreSchedulePlanVersion(key, version, createdAt, ScheduleSnapshotFormat, string(raw))
}

// RestoreSchedulePlanVersion is the future repository's read boundary.
// Reject unknown formats and corrupt snapshots rather than silently dropping
// information. Keep old-format decoders when introducing new formats.
func RestoreSchedulePlanVersion(key SchedulePlanKey, version int64, createdAt time.Time, format int, raw string) (SchedulePlanVersion, error) {
	if err := key.Validate(); err != nil {
		return SchedulePlanVersion{}, err
	}
	if version < 1 || createdAt.IsZero() || createdAt.Year() < 1 || createdAt.Year() > 9999 {
		return SchedulePlanVersion{}, ErrInvalidScheduleVersion
	}
	if format != ScheduleSnapshotFormat {
		return SchedulePlanVersion{}, ErrUnsupportedScheduleFormat
	}
	snapshot, err := decodeScheduleSnapshot(raw)
	if err != nil {
		return SchedulePlanVersion{}, err
	}
	if err := snapshot.Validate(key); err != nil {
		return SchedulePlanVersion{}, err
	}
	return SchedulePlanVersion{key: key, version: version, createdAt: time.UnixMilli(createdAt.UnixMilli()).UTC(), format: format, snapshotJSON: raw}, nil
}

func decodeScheduleSnapshot(raw string) (ScheduleSnapshot, error) {
	var result ScheduleSnapshot
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil {
		return ScheduleSnapshot{}, fmt.Errorf("%w: %v", ErrInvalidScheduleSnapshot, err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return ScheduleSnapshot{}, fmt.Errorf("%w: trailing JSON content", ErrInvalidScheduleSnapshot)
	}
	return result, nil
}

func (v SchedulePlanVersion) Key() SchedulePlanKey { return v.key }
func (v SchedulePlanVersion) Version() int64       { return v.version }
func (v SchedulePlanVersion) CreatedAt() time.Time { return v.createdAt }
func (v SchedulePlanVersion) SnapshotFormat() int  { return v.format }
func (v SchedulePlanVersion) SnapshotJSON() string { return v.snapshotJSON }
func (v SchedulePlanVersion) Snapshot() (ScheduleSnapshot, error) {
	return decodeScheduleSnapshot(v.snapshotJSON)
}
