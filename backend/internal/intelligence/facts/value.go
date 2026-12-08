package facts

import (
	"math"
	"strings"
	"time"
)

// ValueType identifies the concrete type of a fact value.
type ValueType string

const (
	ValueTypeString    ValueType = "string"
	ValueTypeBoolean   ValueType = "boolean"
	ValueTypeInteger   ValueType = "integer"
	ValueTypeDecimal   ValueType = "decimal"
	ValueTypeDate      ValueType = "date"
	ValueTypeTimestamp ValueType = "timestamp"
	ValueTypeDuration  ValueType = "duration"
)

// IsValid reports whether the value type is supported by the facts model.
func (t ValueType) IsValid() bool {
	switch t {
	case ValueTypeString,
		ValueTypeBoolean,
		ValueTypeInteger,
		ValueTypeDecimal,
		ValueTypeDate,
		ValueTypeTimestamp,
		ValueTypeDuration:
		return true
	default:
		return false
	}
}

// CalendarDate is a timezone-independent calendar date.
type CalendarDate struct {
	year  int
	month time.Month
	day   int
}

// NewCalendarDate constructs a valid Gregorian calendar date.
func NewCalendarDate(year int, month time.Month, day int) (CalendarDate, error) {
	if year < 1 || year > 9999 ||
		month < time.January ||
		month > time.December ||
		day < 1 ||
		day > 31 {
		return CalendarDate{}, ErrInvalidFactValue
	}

	candidate := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)

	if candidate.Year() != year ||
		candidate.Month() != month ||
		candidate.Day() != day {
		return CalendarDate{}, ErrInvalidFactValue
	}

	return CalendarDate{
		year:  year,
		month: month,
		day:   day,
	}, nil
}

func (d CalendarDate) Year() int {
	return d.year
}

func (d CalendarDate) Month() time.Month {
	return d.month
}

func (d CalendarDate) Day() int {
	return d.day
}

// IsZero reports whether the date is the uninitialized zero value.
func (d CalendarDate) IsZero() bool {
	return d.year == 0 || d.month == 0 || d.day == 0
}

// String returns the ISO-8601 calendar-date representation.
func (d CalendarDate) String() string {
	if d.IsZero() {
		return ""
	}

	return time.Date(
		d.year,
		d.month,
		d.day,
		0,
		0,
		0,
		0,
		time.UTC,
	).Format("2006-01-02")
}

// Value is a closed, immutable union of supported fact value types.
// Its fields are private so callers cannot construct an invalid union.
type Value struct {
	valueType      ValueType
	set            bool
	stringValue    string
	booleanValue   bool
	integerValue   int64
	decimalValue   float64
	dateValue      CalendarDate
	timestampValue time.Time
	durationValue  time.Duration
}

// NewStringValue constructs a non-empty string fact value.
func NewStringValue(value string) (Value, error) {
	if strings.TrimSpace(value) == "" {
		return Value{}, ErrInvalidFactValue
	}

	return Value{
		valueType:   ValueTypeString,
		set:         true,
		stringValue: value,
	}, nil
}

// NewBooleanValue constructs a boolean fact value.
// False is a valid value.
func NewBooleanValue(value bool) Value {
	return Value{
		valueType:    ValueTypeBoolean,
		set:          true,
		booleanValue: value,
	}
}

// NewIntegerValue constructs an integer fact value.
// Zero is a valid value.
func NewIntegerValue(value int64) Value {
	return Value{
		valueType:    ValueTypeInteger,
		set:          true,
		integerValue: value,
	}
}

// NewDecimalValue constructs a finite decimal fact value.
func NewDecimalValue(value float64) (Value, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Value{}, ErrInvalidFactValue
	}

	return Value{
		valueType:    ValueTypeDecimal,
		set:          true,
		decimalValue: value,
	}, nil
}

// NewDateValue constructs a timezone-independent calendar-date value.
func NewDateValue(
	year int,
	month time.Month,
	day int,
) (Value, error) {
	date, err := NewCalendarDate(year, month, day)
	if err != nil {
		return Value{}, err
	}

	return Value{
		valueType: ValueTypeDate,
		set:       true,
		dateValue: date,
	}, nil
}

// NewTimestampValue constructs a timestamp value normalized to UTC.
func NewTimestampValue(value time.Time) (Value, error) {
	if value.IsZero() {
		return Value{}, ErrInvalidFactValue
	}

	return Value{
		valueType:      ValueTypeTimestamp,
		set:            true,
		timestampValue: value.UTC(),
	}, nil
}

// NewDurationValue constructs a non-negative duration value.
func NewDurationValue(value time.Duration) (Value, error) {
	if value < 0 {
		return Value{}, ErrInvalidFactValue
	}

	return Value{
		valueType:     ValueTypeDuration,
		set:           true,
		durationValue: value,
	}, nil
}

// Type returns the concrete value type.
// The zero Value has an empty type.
func (v Value) Type() ValueType {
	return v.valueType
}

// IsSet reports whether this Value contains a concrete value.
func (v Value) IsSet() bool {
	return v.set
}

func (v Value) StringValue() (string, bool) {
	return v.stringValue, v.set && v.valueType == ValueTypeString
}

func (v Value) BooleanValue() (bool, bool) {
	return v.booleanValue, v.set && v.valueType == ValueTypeBoolean
}

func (v Value) IntegerValue() (int64, bool) {
	return v.integerValue, v.set && v.valueType == ValueTypeInteger
}

func (v Value) DecimalValue() (float64, bool) {
	return v.decimalValue, v.set && v.valueType == ValueTypeDecimal
}

func (v Value) DateValue() (CalendarDate, bool) {
	return v.dateValue, v.set && v.valueType == ValueTypeDate
}

func (v Value) TimestampValue() (time.Time, bool) {
	return v.timestampValue, v.set && v.valueType == ValueTypeTimestamp
}

func (v Value) DurationValue() (time.Duration, bool) {
	return v.durationValue, v.set && v.valueType == ValueTypeDuration
}
