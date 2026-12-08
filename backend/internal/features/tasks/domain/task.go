package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Task represents an independently manageable unit of work.
type Task struct {
	id           id.UUID
	projectID    *id.UUID
	lifeAreaID   *id.UUID
	milestoneID  *id.UUID
	parentTaskID *id.UUID

	title       string
	description string

	taskType TaskType
	status   TaskStatus
	priority TaskPriority

	estimate *DurationEstimate
	deadline *Deadline

	createdAt time.Time
	updatedAt time.Time
	revision  int64
	deletedAt *time.Time
}

// TaskCreateParams contains the information required to create a task.
type TaskCreateParams struct {
	ProjectID    *id.UUID
	LifeAreaID   *id.UUID
	MilestoneID  *id.UUID
	ParentTaskID *id.UUID

	Title       string
	Description string

	Type     TaskType
	Priority TaskPriority

	Estimate *DurationEstimate
	Deadline *Deadline
}

// TaskUpdateParams contains the mutable task information.
//
// Nil optional relationships clear their existing association.
// Application services should merge unchanged values before calling
// UpdateDetails.
type TaskUpdateParams struct {
	ProjectID    *id.UUID
	LifeAreaID   *id.UUID
	MilestoneID  *id.UUID
	ParentTaskID *id.UUID

	Title       string
	Description string

	Type     TaskType
	Priority TaskPriority

	Estimate *DurationEstimate
	Deadline *Deadline
}

// TaskSnapshot represents the complete persisted task state.
type TaskSnapshot struct {
	ID           id.UUID
	ProjectID    *id.UUID
	LifeAreaID   *id.UUID
	MilestoneID  *id.UUID
	ParentTaskID *id.UUID

	Title       string
	Description string

	Type     TaskType
	Status   TaskStatus
	Priority TaskPriority

	Estimate *DurationEstimate
	Deadline *Deadline

	CreatedAt time.Time
	UpdatedAt time.Time
	Revision  int64
	DeletedAt *time.Time
}

// NewTask constructs a new task.
func NewTask(
	taskID id.UUID,
	params TaskCreateParams,
	now time.Time,
) (*Task, error) {
	if taskID.IsZero() {
		return nil, ErrInvalidTaskID
	}

	if now.IsZero() {
		return nil, ErrInvalidTaskTimestamp
	}

	title := strings.TrimSpace(params.Title)
	if title == "" {
		return nil, ErrTaskTitleRequired
	}

	taskType := params.Type
	if taskType == "" {
		taskType = TaskTypeTask
	}
	if !taskType.IsValid() {
		return nil, ErrInvalidTaskType
	}

	priority := params.Priority
	if priority == 0 {
		priority = TaskPriority3
	}
	if !priority.IsValid() {
		return nil, ErrInvalidTaskPriority
	}

	estimate := params.Estimate.Clone()
	if err := estimate.Validate(); err != nil {
		return nil, err
	}

	deadline := normalizeDeadline(params.Deadline)
	if err := deadline.Validate(); err != nil {
		return nil, err
	}

	if err := validateTaskReferences(
		taskID,
		params.ProjectID,
		params.LifeAreaID,
		params.MilestoneID,
		params.ParentTaskID,
	); err != nil {
		return nil, err
	}

	timestamp := now.UTC()

	return &Task{
		id:           taskID,
		projectID:    cloneUUID(params.ProjectID),
		lifeAreaID:   cloneUUID(params.LifeAreaID),
		milestoneID:  cloneUUID(params.MilestoneID),
		parentTaskID: cloneUUID(params.ParentTaskID),

		title:       title,
		description: strings.TrimSpace(params.Description),

		taskType: taskType,
		status:   TaskStatusReady,
		priority: priority,

		estimate: estimate,
		deadline: deadline,

		createdAt: timestamp,
		updatedAt: timestamp,
		revision:  1,
	}, nil
}

// ReconstituteTask restores a task from persisted state.
func ReconstituteTask(
	snapshot TaskSnapshot,
) (*Task, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidTaskID
	}

	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidTaskTimestamp
	}

	if snapshot.Revision < 1 {
		return nil, fmt.Errorf(
			"invalid task revision: %d",
			snapshot.Revision,
		)
	}

	title := strings.TrimSpace(snapshot.Title)
	if title == "" {
		return nil, ErrTaskTitleRequired
	}

	taskType := snapshot.Type
	if taskType == "" {
		taskType = TaskTypeTask
	}
	if !taskType.IsValid() {
		return nil, ErrInvalidTaskType
	}

	if !snapshot.Status.IsValid() {
		return nil, ErrInvalidTaskStatus
	}

	if !snapshot.Priority.IsValid() {
		return nil, ErrInvalidTaskPriority
	}

	estimate := snapshot.Estimate.Clone()
	if err := estimate.Validate(); err != nil {
		return nil, err
	}

	deadline := normalizeDeadline(snapshot.Deadline)
	if err := deadline.Validate(); err != nil {
		return nil, err
	}

	if err := validateTaskReferences(
		snapshot.ID,
		snapshot.ProjectID,
		snapshot.LifeAreaID,
		snapshot.MilestoneID,
		snapshot.ParentTaskID,
	); err != nil {
		return nil, err
	}

	return &Task{
		id:           snapshot.ID,
		projectID:    cloneUUID(snapshot.ProjectID),
		lifeAreaID:   cloneUUID(snapshot.LifeAreaID),
		milestoneID:  cloneUUID(snapshot.MilestoneID),
		parentTaskID: cloneUUID(snapshot.ParentTaskID),

		title:       title,
		description: strings.TrimSpace(snapshot.Description),

		taskType: taskType,
		status:   snapshot.Status,
		priority: snapshot.Priority,

		estimate: estimate,
		deadline: deadline,

		createdAt: snapshot.CreatedAt.UTC(),
		updatedAt: snapshot.UpdatedAt.UTC(),
		revision:  snapshot.Revision,
		deletedAt: cloneTime(snapshot.DeletedAt),
	}, nil
}

// UpdateDetails changes the mutable information of a task.
func (t *Task) UpdateDetails(
	params TaskUpdateParams,
	now time.Time,
) error {
	if t.IsArchived() {
		return ErrTaskArchived
	}

	title := strings.TrimSpace(params.Title)
	if title == "" {
		return ErrTaskTitleRequired
	}

	taskType := params.Type
	if taskType == "" {
		taskType = t.taskType
	}
	if !taskType.IsValid() {
		return ErrInvalidTaskType
	}

	priority := params.Priority
	if priority == 0 {
		priority = t.priority
	}
	if !priority.IsValid() {
		return ErrInvalidTaskPriority
	}

	estimate := params.Estimate.Clone()
	if err := estimate.Validate(); err != nil {
		return err
	}

	deadline := normalizeDeadline(params.Deadline)
	if err := deadline.Validate(); err != nil {
		return err
	}

	if err := validateTaskReferences(
		t.id,
		params.ProjectID,
		params.LifeAreaID,
		params.MilestoneID,
		params.ParentTaskID,
	); err != nil {
		return err
	}

	if t.title == title &&
		t.description == strings.TrimSpace(params.Description) &&
		t.taskType == taskType &&
		t.priority == priority &&
		equalUUID(t.projectID, params.ProjectID) &&
		equalUUID(t.lifeAreaID, params.LifeAreaID) &&
		equalUUID(t.milestoneID, params.MilestoneID) &&
		equalUUID(t.parentTaskID, params.ParentTaskID) &&
		equalEstimate(t.estimate, estimate) &&
		equalDeadline(t.deadline, deadline) {
		return nil
	}

	if err := t.touch(now); err != nil {
		return err
	}

	t.projectID = cloneUUID(params.ProjectID)
	t.lifeAreaID = cloneUUID(params.LifeAreaID)
	t.milestoneID = cloneUUID(params.MilestoneID)
	t.parentTaskID = cloneUUID(params.ParentTaskID)

	t.title = title
	t.description = strings.TrimSpace(params.Description)

	t.taskType = taskType
	t.priority = priority

	t.estimate = estimate
	t.deadline = deadline

	return nil
}

// ChangeStatus performs a validated task status transition.
func (t *Task) ChangeStatus(
	next TaskStatus,
	now time.Time,
) error {
	if t.IsArchived() {
		return ErrTaskArchived
	}

	if !next.IsValid() {
		return ErrInvalidTaskStatus
	}

	if !CanTransitionTask(t.status, next) {
		return fmt.Errorf(
			"%w: %s -> %s",
			ErrInvalidTaskTransition,
			t.status,
			next,
		)
	}

	if t.status == next {
		return nil
	}

	if err := t.touch(now); err != nil {
		return err
	}

	t.status = next
	return nil
}

// Archive soft-deletes the task.
func (t *Task) Archive(now time.Time) error {
	if t.IsArchived() {
		return nil
	}

	if err := t.touch(now); err != nil {
		return err
	}

	timestamp := t.updatedAt
	t.deletedAt = &timestamp

	return nil
}

// Restore restores an archived task.
func (t *Task) Restore(now time.Time) error {
	if !t.IsArchived() {
		return ErrTaskNotArchived
	}

	if err := t.touch(now); err != nil {
		return err
	}

	t.deletedAt = nil
	return nil
}

// Snapshot returns an independent copy of task state.
func (t *Task) Snapshot() TaskSnapshot {
	return TaskSnapshot{
		ID:           t.id,
		ProjectID:    cloneUUID(t.projectID),
		LifeAreaID:   cloneUUID(t.lifeAreaID),
		MilestoneID:  cloneUUID(t.milestoneID),
		ParentTaskID: cloneUUID(t.parentTaskID),

		Title:       t.title,
		Description: t.description,

		Type:     t.taskType,
		Status:   t.status,
		Priority: t.priority,

		Estimate: t.estimate.Clone(),
		Deadline: t.deadline.Clone(),

		CreatedAt: t.createdAt,
		UpdatedAt: t.updatedAt,
		Revision:  t.revision,
		DeletedAt: cloneTime(t.deletedAt),
	}
}

func (t *Task) ID() id.UUID {
	return t.id
}

func (t *Task) ProjectID() *id.UUID {
	return cloneUUID(t.projectID)
}

func (t *Task) LifeAreaID() *id.UUID {
	return cloneUUID(t.lifeAreaID)
}

func (t *Task) MilestoneID() *id.UUID {
	return cloneUUID(t.milestoneID)
}

func (t *Task) ParentTaskID() *id.UUID {
	return cloneUUID(t.parentTaskID)
}

func (t *Task) Title() string {
	return t.title
}

func (t *Task) Description() string {
	return t.description
}

func (t *Task) Type() TaskType {
	return t.taskType
}

func (t *Task) Status() TaskStatus {
	return t.status
}

func (t *Task) Priority() TaskPriority {
	return t.priority
}

func (t *Task) Estimate() *DurationEstimate {
	return t.estimate.Clone()
}

func (t *Task) Deadline() *Deadline {
	return t.deadline.Clone()
}

func (t *Task) CreatedAt() time.Time {
	return t.createdAt
}

func (t *Task) UpdatedAt() time.Time {
	return t.updatedAt
}

func (t *Task) Revision() int64 {
	return t.revision
}

func (t *Task) DeletedAt() *time.Time {
	return cloneTime(t.deletedAt)
}

func (t *Task) IsArchived() bool {
	return t.deletedAt != nil
}

func validateTaskReferences(
	taskID id.UUID,
	projectID *id.UUID,
	lifeAreaID *id.UUID,
	milestoneID *id.UUID,
	parentTaskID *id.UUID,
) error {
	if projectID != nil && projectID.IsZero() {
		return ErrInvalidTaskProjectID
	}

	if lifeAreaID != nil && lifeAreaID.IsZero() {
		return ErrInvalidTaskLifeAreaID
	}

	if milestoneID != nil {
		if milestoneID.IsZero() {
			return ErrInvalidTaskMilestoneID
		}

		if projectID == nil {
			return fmt.Errorf(
				"%w: a milestone requires a project",
				ErrInvalidTaskMilestoneID,
			)
		}
	}

	if parentTaskID != nil {
		if parentTaskID.IsZero() {
			return ErrInvalidTaskParentID
		}

		if *parentTaskID == taskID {
			return fmt.Errorf(
				"%w: a task cannot be its own parent",
				ErrInvalidTaskHierarchy,
			)
		}
	}

	return nil
}

func (t *Task) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidTaskTimestamp
	}

	timestamp := now.UTC()

	if timestamp.Before(t.updatedAt) {
		timestamp = t.updatedAt
	}

	t.updatedAt = timestamp
	t.revision++

	return nil
}

func cloneUUID(value *id.UUID) *id.UUID {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}

func equalUUID(a, b *id.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}

	copied := value.UTC()
	return &copied
}

func equalTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return a.Equal(*b)
}

func equalEstimate(a, b *DurationEstimate) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return equalInt(a.MinimumMinutes, b.MinimumMinutes) &&
		equalInt(a.LikelyMinutes, b.LikelyMinutes) &&
		equalInt(a.MaximumMinutes, b.MaximumMinutes)
}

func equalInt(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

func equalDeadline(a, b *Deadline) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	var aDate, bDate *string

	if a.DueDate != nil {
		value := *a.DueDate
		aDate = &value
	}
	if b.DueDate != nil {
		value := *b.DueDate
		bDate = &value
	}

	return a.Kind == b.Kind &&
		equalTime(a.DueAt, b.DueAt) &&
		equalTime(a.FlexibleUntil, b.FlexibleUntil) &&
		equalString(aDate, bDate)
}

func equalString(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}
