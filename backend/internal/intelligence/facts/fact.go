package facts

import (
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// FactStatus classifies how reliably a fact is established.
type FactStatus string

const (
	FactStatusConfirmed FactStatus = "confirmed"
	FactStatusEstimated FactStatus = "estimated"
	FactStatusUnknown   FactStatus = "unknown"
)

// IsValid reports whether the fact status is supported.
func (s FactStatus) IsValid() bool {
	switch s {
	case FactStatusConfirmed, FactStatusEstimated, FactStatusUnknown:
		return true
	default:
		return false
	}
}

// FactParams contains the information required to create an immutable fact.
type FactParams struct {
	// Key is a stable namespaced identifier such as "deadline.kind" or
	// "task.duration.expected". Keys use lowercase dot-separated segments.
	Key string

	// ValueType remains present even when Status is Unknown. It describes
	// the type expected if the fact becomes known later.
	ValueType ValueType
	Status    FactStatus
	Value     Value
	Evidence  []Evidence

	// UnknownReason explains why the value cannot currently be established.
	// It is required only when Status is Unknown.
	UnknownReason string
}

// Fact is an immutable, typed assertion with explicit evidence provenance.
type Fact struct {
	id            id.UUID
	key           string
	valueType     ValueType
	status        FactStatus
	value         Value
	evidence      []Evidence
	unknownReason string
	recordedAt    time.Time
}

// NewFact constructs a fact after validating its type, classification and
// provenance. Unknown facts carry no concrete value and must explain why.
func NewFact(
	factID id.UUID,
	params FactParams,
	recordedAt time.Time,
) (*Fact, error) {
	if factID.IsZero() {
		return nil, ErrInvalidFactID
	}

	if recordedAt.IsZero() {
		return nil, ErrInvalidFactTimestamp
	}

	key := strings.TrimSpace(params.Key)
	if !isValidFactKey(key) {
		return nil, ErrInvalidFactKey
	}

	if !params.ValueType.IsValid() {
		return nil, ErrInvalidFactValueType
	}

	if !params.Status.IsValid() {
		return nil, ErrInvalidFactStatus
	}

	unknownReason := strings.TrimSpace(params.UnknownReason)
	evidence := append([]Evidence(nil), params.Evidence...)

	for _, item := range evidence {
		if !item.IsValid() {
			return nil, ErrFactEvidenceInvalid
		}
	}

	switch params.Status {
	case FactStatusUnknown:
		if params.Value.IsSet() {
			return nil, ErrInvalidFactValue
		}

		if unknownReason == "" {
			return nil, ErrFactUnknownReason
		}

	case FactStatusConfirmed, FactStatusEstimated:
		if !params.Value.IsSet() {
			return nil, ErrInvalidFactValue
		}

		if params.Value.Type() != params.ValueType {
			return nil, ErrFactValueTypeMismatch
		}

		if len(evidence) == 0 {
			return nil, ErrFactEvidenceRequired
		}

		if unknownReason != "" {
			return nil, ErrFactUnexpectedReason
		}
	}

	return &Fact{
		id:            factID,
		key:           key,
		valueType:     params.ValueType,
		status:        params.Status,
		value:         params.Value,
		evidence:      evidence,
		unknownReason: unknownReason,
		recordedAt:    recordedAt.UTC(),
	}, nil
}

func isValidFactKey(key string) bool {
	if key == "" || len(key) > 128 {
		return false
	}

	segments := strings.Split(key, ".")
	for _, segment := range segments {
		if segment == "" || !isLowerASCII(segment[0]) {
			return false
		}

		for i := 1; i < len(segment); i++ {
			character := segment[i]

			if !isLowerASCII(character) &&
				(character < '0' || character > '9') &&
				character != '_' {
				return false
			}
		}
	}

	return true
}

func isLowerASCII(character byte) bool {
	return character >= 'a' && character <= 'z'
}

func (f *Fact) ID() id.UUID {
	if f == nil {
		return id.UUID{}
	}
	return f.id
}

func (f *Fact) Key() string {
	if f == nil {
		return ""
	}
	return f.key
}

func (f *Fact) ValueType() ValueType {
	if f == nil {
		return ""
	}
	return f.valueType
}

func (f *Fact) Status() FactStatus {
	if f == nil {
		return ""
	}
	return f.status
}

func (f *Fact) Value() Value {
	if f == nil {
		return Value{}
	}
	return f.value
}

// Evidence returns a defensive copy of the fact's provenance records.
func (f *Fact) Evidence() []Evidence {
	if f == nil {
		return nil
	}
	return append([]Evidence(nil), f.evidence...)
}

func (f *Fact) UnknownReason() string {
	if f == nil {
		return ""
	}
	return f.unknownReason
}

func (f *Fact) RecordedAt() time.Time {
	if f == nil {
		return time.Time{}
	}
	return f.recordedAt
}
