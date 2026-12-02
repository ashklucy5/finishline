package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// GoalMetric represents an optional quantitative indicator attached to a goal.
//
// Increase and decrease metrics require a baseline so progress is measured from
// a known starting point. Maintain metrics use an explicit acceptable range and
// do not produce a percentage.
type GoalMetric struct {
	id               id.UUID
	goalID           id.UUID
	name             string
	targetValue      float64
	currentValue     float64
	baselineValue    *float64
	unit             string
	direction        Direction
	maintainMinValue *float64
	maintainMaxValue *float64
	createdAt        time.Time
	updatedAt        time.Time
	revision         int64
}

// CreateParams contains the values required to create a goal metric.
type CreateParams struct {
	GoalID           id.UUID
	Name             string
	TargetValue      float64
	CurrentValue     *float64
	BaselineValue    *float64
	Unit             string
	Direction        Direction
	MaintainMinValue *float64
	MaintainMaxValue *float64
}

// UpdateParams contains the mutable definition of a goal metric.
// CurrentValue is changed separately through RecordMeasurement.
type UpdateParams struct {
	Name             string
	TargetValue      float64
	BaselineValue    *float64
	Unit             string
	Direction        Direction
	MaintainMinValue *float64
	MaintainMaxValue *float64
}

// Snapshot is the persistence-neutral representation of a goal metric.
type Snapshot struct {
	ID               id.UUID
	GoalID           id.UUID
	Name             string
	TargetValue      float64
	CurrentValue     float64
	BaselineValue    *float64
	Unit             string
	Direction        Direction
	MaintainMinValue *float64
	MaintainMaxValue *float64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Revision         int64
}

// NewGoalMetric creates a goal metric with revision 1.
//
// For increase and decrease metrics, BaselineValue is required. If
// CurrentValue is omitted, it defaults to the baseline. For maintain metrics,
// CurrentValue and at least one acceptable range bound are required.
func NewGoalMetric(
	metricID id.UUID,
	params CreateParams,
	now time.Time,
) (*GoalMetric, error) {
	if metricID.IsZero() {
		return nil, ErrInvalidGoalMetricID
	}

	if params.GoalID.IsZero() {
		return nil, ErrInvalidGoalMetricGoalID
	}

	if now.IsZero() {
		return nil, ErrInvalidGoalMetricTimestamp
	}

	name := strings.TrimSpace(params.Name)
	unit := strings.TrimSpace(params.Unit)

	if err := validateDefinition(
		name,
		params.TargetValue,
		params.BaselineValue,
		params.Direction,
		params.MaintainMinValue,
		params.MaintainMaxValue,
		false,
	); err != nil {
		return nil, err
	}

	currentValue := float64(0)
	if params.CurrentValue == nil {
		if params.Direction == DirectionMaintain {
			return nil, ErrGoalMetricCurrentValueRequired
		}

		currentValue = *params.BaselineValue
	} else {
		currentValue = *params.CurrentValue
	}

	if !isFinite(currentValue) {
		return nil, ErrInvalidGoalMetricValue
	}

	timestamp := now.UTC()

	return &GoalMetric{
		id:               metricID,
		goalID:           params.GoalID,
		name:             name,
		targetValue:      params.TargetValue,
		currentValue:     currentValue,
		baselineValue:    cloneFloat64(params.BaselineValue),
		unit:             unit,
		direction:        params.Direction,
		maintainMinValue: cloneFloat64(params.MaintainMinValue),
		maintainMaxValue: cloneFloat64(params.MaintainMaxValue),
		createdAt:        timestamp,
		updatedAt:        timestamp,
		revision:         1,
	}, nil
}

// ReconstituteGoalMetric restores a metric from persisted state.
//
// A maintain metric with no range is accepted only during reconstitution to
// support legacy rows created before maintain bounds were introduced. Its
// progress state will be MaintainStateNeedsConfiguration. New metrics cannot
// be created in that state.
func ReconstituteGoalMetric(snapshot Snapshot) (*GoalMetric, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidGoalMetricID
	}

	if snapshot.GoalID.IsZero() {
		return nil, ErrInvalidGoalMetricGoalID
	}

	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidGoalMetricTimestamp
	}

	if snapshot.Revision < 1 {
		return nil, fmt.Errorf(
			"%w: %d",
			ErrInvalidGoalMetricRevision,
			snapshot.Revision,
		)
	}

	name := strings.TrimSpace(snapshot.Name)
	unit := strings.TrimSpace(snapshot.Unit)

	if !isFinite(snapshot.CurrentValue) {
		return nil, ErrInvalidGoalMetricValue
	}

	if err := validateDefinition(
		name,
		snapshot.TargetValue,
		snapshot.BaselineValue,
		snapshot.Direction,
		snapshot.MaintainMinValue,
		snapshot.MaintainMaxValue,
		snapshot.Direction == DirectionMaintain &&
			snapshot.MaintainMinValue == nil &&
			snapshot.MaintainMaxValue == nil,
	); err != nil {
		return nil, err
	}

	return &GoalMetric{
		id:               snapshot.ID,
		goalID:           snapshot.GoalID,
		name:             name,
		targetValue:      snapshot.TargetValue,
		currentValue:     snapshot.CurrentValue,
		baselineValue:    cloneFloat64(snapshot.BaselineValue),
		unit:             unit,
		direction:        snapshot.Direction,
		maintainMinValue: cloneFloat64(snapshot.MaintainMinValue),
		maintainMaxValue: cloneFloat64(snapshot.MaintainMaxValue),
		createdAt:        snapshot.CreatedAt.UTC(),
		updatedAt:        snapshot.UpdatedAt.UTC(),
		revision:         snapshot.Revision,
	}, nil
}

// UpdateDetails changes the metric definition without changing its current
// measurement. Baseline changes are explicit because they affect progress.
func (m *GoalMetric) UpdateDetails(
	params UpdateParams,
	now time.Time,
) error {
	name := strings.TrimSpace(params.Name)
	unit := strings.TrimSpace(params.Unit)

	if err := validateDefinition(
		name,
		params.TargetValue,
		params.BaselineValue,
		params.Direction,
		params.MaintainMinValue,
		params.MaintainMaxValue,
		false,
	); err != nil {
		return err
	}

	if m.name == name &&
		m.targetValue == params.TargetValue &&
		m.unit == unit &&
		m.direction == params.Direction &&
		equalFloat64Pointers(m.baselineValue, params.BaselineValue) &&
		equalFloat64Pointers(m.maintainMinValue, params.MaintainMinValue) &&
		equalFloat64Pointers(m.maintainMaxValue, params.MaintainMaxValue) {
		return nil
	}

	if err := m.touch(now); err != nil {
		return err
	}

	m.name = name
	m.targetValue = params.TargetValue
	m.baselineValue = cloneFloat64(params.BaselineValue)
	m.unit = unit
	m.direction = params.Direction
	m.maintainMinValue = cloneFloat64(params.MaintainMinValue)
	m.maintainMaxValue = cloneFloat64(params.MaintainMaxValue)

	return nil
}

// RecordMeasurement updates the latest measurement.
//
// Measurements outside a maintain range are valid observations. The resulting
// progress state explains whether the value is below, within, or above range.
func (m *GoalMetric) RecordMeasurement(
	value float64,
	now time.Time,
) error {
	if !isFinite(value) {
		return ErrInvalidGoalMetricValue
	}

	if m.currentValue == value {
		return nil
	}

	if err := m.touch(now); err != nil {
		return err
	}

	m.currentValue = value
	return nil
}

// Snapshot returns an independent copy of the metric state.
func (m *GoalMetric) Snapshot() Snapshot {
	return Snapshot{
		ID:               m.id,
		GoalID:           m.goalID,
		Name:             m.name,
		TargetValue:      m.targetValue,
		CurrentValue:     m.currentValue,
		BaselineValue:    cloneFloat64(m.baselineValue),
		Unit:             m.unit,
		Direction:        m.direction,
		MaintainMinValue: cloneFloat64(m.maintainMinValue),
		MaintainMaxValue: cloneFloat64(m.maintainMaxValue),
		CreatedAt:        m.createdAt,
		UpdatedAt:        m.updatedAt,
		Revision:         m.revision,
	}
}

// ID returns the metric identifier.
func (m *GoalMetric) ID() id.UUID {
	return m.id
}

// GoalID returns the owning goal identifier.
func (m *GoalMetric) GoalID() id.UUID {
	return m.goalID
}

// Name returns the normalized metric name.
func (m *GoalMetric) Name() string {
	return m.name
}

// TargetValue returns the target or preferred value.
func (m *GoalMetric) TargetValue() float64 {
	return m.targetValue
}

// CurrentValue returns the latest recorded measurement.
func (m *GoalMetric) CurrentValue() float64 {
	return m.currentValue
}

// BaselineValue returns a copy of the baseline, when applicable.
func (m *GoalMetric) BaselineValue() *float64 {
	return cloneFloat64(m.baselineValue)
}

// Unit returns the normalized measurement unit.
func (m *GoalMetric) Unit() string {
	return m.unit
}

// Direction returns the metric direction.
func (m *GoalMetric) Direction() Direction {
	return m.direction
}

// MaintainMinValue returns a copy of the optional lower bound.
func (m *GoalMetric) MaintainMinValue() *float64 {
	return cloneFloat64(m.maintainMinValue)
}

// MaintainMaxValue returns a copy of the optional upper bound.
func (m *GoalMetric) MaintainMaxValue() *float64 {
	return cloneFloat64(m.maintainMaxValue)
}

// CreatedAt returns the creation timestamp.
func (m *GoalMetric) CreatedAt() time.Time {
	return m.createdAt
}

// UpdatedAt returns the latest update timestamp.
func (m *GoalMetric) UpdatedAt() time.Time {
	return m.updatedAt
}

// Revision returns the current aggregate revision.
func (m *GoalMetric) Revision() int64 {
	return m.revision
}

func (m *GoalMetric) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidGoalMetricTimestamp
	}

	timestamp := now.UTC()
	if timestamp.Before(m.updatedAt) {
		timestamp = m.updatedAt
	}

	m.updatedAt = timestamp
	m.revision++

	return nil
}
