package facts

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func factTestTime() time.Time {
	return time.Date(
		2026, time.December, 7,
		12, 30, 0, 0,
		time.FixedZone("UTC+9", 9*60*60),
	)
}

func factTestID(t *testing.T) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(factTestTime())
	if err != nil {
		t.Fatalf("generate fact ID: %v", err)
	}

	return value
}

func userInputEvidence(t *testing.T) Evidence {
	t.Helper()

	evidence, err := NewEvidence(EvidenceParams{
		Source: EvidenceSourceUserInput,
	})
	if err != nil {
		t.Fatalf("create user-input evidence: %v", err)
	}

	return evidence
}

func TestNewFactSupportsConfirmedEstimatedAndUnknownStates(t *testing.T) {
	stringValue, err := NewStringValue("Friday, 12 December")
	if err != nil {
		t.Fatal(err)
	}

	confirmed, err := NewFact(factTestID(t), FactParams{
		Key:       "deadline.description",
		ValueType: ValueTypeString,
		Status:    FactStatusConfirmed,
		Value:     stringValue,
		Evidence:  []Evidence{userInputEvidence(t)},
	}, factTestTime())
	if err != nil {
		t.Fatalf("create confirmed fact: %v", err)
	}

	if value, ok := confirmed.Value().StringValue(); !ok ||
		value != "Friday, 12 December" {
		t.Fatalf("confirmed value = %q, set = %v", value, ok)
	}

	if confirmed.RecordedAt().Location() != time.UTC {
		t.Fatal("fact recorded time was not normalized to UTC")
	}

	durationValue, err := NewDurationValue(90 * time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	historicalEvidence, err := NewEvidence(EvidenceParams{
		Source:     EvidenceSourceHistoricalObservation,
		Reference:  "task-completion:01JEV6P4K7V8F0X5Z6R9Q1M2N3",
		ObservedAt: factTestTime().Add(-24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	estimated, err := NewFact(factTestID(t), FactParams{
		Key:       "task.duration.expected",
		ValueType: ValueTypeDuration,
		Status:    FactStatusEstimated,
		Value:     durationValue,
		Evidence:  []Evidence{historicalEvidence},
	}, factTestTime())
	if err != nil {
		t.Fatalf("create estimated fact: %v", err)
	}

	if value, ok := estimated.Value().DurationValue(); !ok ||
		value != 90*time.Minute {
		t.Fatalf("estimated duration = %v, set = %v", value, ok)
	}

	unknown, err := NewFact(factTestID(t), FactParams{
		Key:           "deadline.kind",
		ValueType:     ValueTypeString,
		Status:        FactStatusUnknown,
		UnknownReason: "The source does not say whether the deadline is hard or flexible.",
	}, factTestTime())
	if err != nil {
		t.Fatalf("create unknown fact: %v", err)
	}

	if unknown.Value().IsSet() ||
		unknown.ValueType() != ValueTypeString ||
		unknown.UnknownReason() == "" {
		t.Fatal("unknown fact must retain its expected type and reason without inventing a value")
	}
}

func TestNewFactRejectsInvalidCombinations(t *testing.T) {
	value, err := NewStringValue("FINISHLINE")
	if err != nil {
		t.Fatal(err)
	}

	evidence := userInputEvidence(t)
	validID := factTestID(t)

	tests := []struct {
		name   string
		id     id.UUID
		params FactParams
		now    time.Time
		want   error
	}{
		{
			"zero ID",
			id.UUID{},
			FactParams{
				Key: "x", ValueType: ValueTypeString,
				Status: FactStatusUnknown, UnknownReason: "missing",
			},
			factTestTime(),
			ErrInvalidFactID,
		},
		{
			"invalid key",
			validID,
			FactParams{
				Key: "Project.Title", ValueType: ValueTypeString,
				Status: FactStatusUnknown, UnknownReason: "missing",
			},
			factTestTime(),
			ErrInvalidFactKey,
		},
		{
			"invalid value type",
			validID,
			FactParams{
				Key: "project.title", ValueType: "object",
				Status: FactStatusUnknown, UnknownReason: "missing",
			},
			factTestTime(),
			ErrInvalidFactValueType,
		},
		{
			"invalid status",
			validID,
			FactParams{
				Key: "project.title", ValueType: ValueTypeString,
				Status: "likely", UnknownReason: "missing",
			},
			factTestTime(),
			ErrInvalidFactStatus,
		},
		{
			"known without value",
			validID,
			FactParams{
				Key: "project.title", ValueType: ValueTypeString,
				Status: FactStatusConfirmed, Evidence: []Evidence{evidence},
			},
			factTestTime(),
			ErrInvalidFactValue,
		},
		{
			"type mismatch",
			validID,
			FactParams{
				Key: "project.title", ValueType: ValueTypeInteger,
				Status: FactStatusConfirmed, Value: value,
				Evidence: []Evidence{evidence},
			},
			factTestTime(),
			ErrFactValueTypeMismatch,
		},
		{
			"known without evidence",
			validID,
			FactParams{
				Key: "project.title", ValueType: ValueTypeString,
				Status: FactStatusConfirmed, Value: value,
			},
			factTestTime(),
			ErrFactEvidenceRequired,
		},
		{
			"unknown with value",
			validID,
			FactParams{
				Key: "project.title", ValueType: ValueTypeString,
				Status: FactStatusUnknown, Value: value,
				UnknownReason: "missing",
			},
			factTestTime(),
			ErrInvalidFactValue,
		},
		{
			"unknown without reason",
			validID,
			FactParams{
				Key: "project.title", ValueType: ValueTypeString,
				Status: FactStatusUnknown,
			},
			factTestTime(),
			ErrFactUnknownReason,
		},
		{
			"known with unknown reason",
			validID,
			FactParams{
				Key: "project.title", ValueType: ValueTypeString,
				Status: FactStatusConfirmed, Value: value,
				Evidence:      []Evidence{evidence},
				UnknownReason: "conflicting",
			},
			factTestTime(),
			ErrFactUnexpectedReason,
		},
		{
			"zero evidence value",
			validID,
			FactParams{
				Key: "project.title", ValueType: ValueTypeString,
				Status: FactStatusConfirmed, Value: value,
				Evidence: []Evidence{{}},
			},
			factTestTime(),
			ErrFactEvidenceInvalid,
		},
		{
			"zero recorded time",
			validID,
			FactParams{
				Key: "project.title", ValueType: ValueTypeString,
				Status: FactStatusUnknown, UnknownReason: "missing",
			},
			time.Time{},
			ErrInvalidFactTimestamp,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewFact(test.id, test.params, test.now)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestNewEvidenceValidatesSourceSpecificMetadata(t *testing.T) {
	tests := []struct {
		name   string
		params EvidenceParams
	}{
		{
			"unknown source",
			EvidenceParams{Source: "unknown"},
		},
		{
			"canonical record without revision",
			EvidenceParams{
				Source:     EvidenceSourceCanonicalRecord,
				Reference:  "project-1",
				EntityType: "project",
				Field:      "title",
			},
		},
		{
			"rule without version",
			EvidenceParams{
				Source: EvidenceSourceDeterministicRule,
				RuleID: "deadline.classification",
			},
		},
		{
			"external source without observed time",
			EvidenceParams{
				Source:    EvidenceSourceExternalSource,
				Reference: "https://example.invalid/policy",
			},
		},
		{
			"historical source without observed time",
			EvidenceParams{
				Source:    EvidenceSourceHistoricalObservation,
				Reference: "completion-1",
			},
		},
		{
			"import without reference",
			EvidenceParams{Source: EvidenceSourceImportedRecord},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewEvidence(test.params)

			if !errors.Is(err, ErrInvalidEvidence) &&
				!errors.Is(err, ErrInvalidEvidenceSource) {
				t.Fatalf("error = %v, want invalid evidence", err)
			}
		})
	}
}

func TestEvidencePreservesCanonicalRevisionAndRuleVersion(t *testing.T) {
	canonical, err := NewEvidence(EvidenceParams{
		Source:         EvidenceSourceCanonicalRecord,
		Reference:      "project-1",
		EntityType:     "project",
		Field:          "target_date",
		SourceRevision: 4,
	})
	if err != nil {
		t.Fatal(err)
	}

	if canonical.SourceRevision() != 4 ||
		canonical.EntityType() != "project" ||
		canonical.Field() != "target_date" {
		t.Fatal("canonical source provenance was not preserved")
	}

	rule, err := NewEvidence(EvidenceParams{
		Source:      EvidenceSourceDeterministicRule,
		RuleID:      "deadline.classification",
		RuleVersion: 3,
	})
	if err != nil {
		t.Fatal(err)
	}

	if rule.RuleID() != "deadline.classification" ||
		rule.RuleVersion() != 3 {
		t.Fatal("deterministic rule provenance was not preserved")
	}
}

func TestTypedValuesPreserveZeroFalseDateAndTimestamp(t *testing.T) {
	if value, ok := NewBooleanValue(false).BooleanValue(); !ok || value {
		t.Fatalf("false boolean not preserved: value=%v set=%v", value, ok)
	}

	if value, ok := NewIntegerValue(0).IntegerValue(); !ok || value != 0 {
		t.Fatalf("zero integer not preserved: value=%d set=%v", value, ok)
	}

	decimal, err := NewDecimalValue(0)
	if err != nil {
		t.Fatal(err)
	}

	if value, ok := decimal.DecimalValue(); !ok || value != 0 {
		t.Fatalf("zero decimal not preserved: value=%v set=%v", value, ok)
	}

	date, err := NewDateValue(2024, time.February, 29)
	if err != nil {
		t.Fatal(err)
	}

	if value, ok := date.DateValue(); !ok ||
		value.String() != "2024-02-29" {
		t.Fatalf("date = %q, set = %v", value.String(), ok)
	}

	original := time.Date(
		2026, time.December, 7,
		18, 45, 0, 0,
		time.FixedZone("UTC+9", 9*60*60),
	)

	timestampValue, err := NewTimestampValue(original)
	if err != nil {
		t.Fatal(err)
	}

	if timestamp, ok := timestampValue.TimestampValue(); !ok ||
		!timestamp.Equal(original) ||
		timestamp.Location() != time.UTC {
		t.Fatalf("timestamp = %v, set = %v", timestamp, ok)
	}
}

func TestValueConstructorsRejectInvalidValues(t *testing.T) {
	if _, err := NewStringValue(" \t "); !errors.Is(err, ErrInvalidFactValue) {
		t.Fatalf("blank string error = %v", err)
	}

	if _, err := NewDecimalValue(math.NaN()); !errors.Is(err, ErrInvalidFactValue) {
		t.Fatalf("NaN error = %v", err)
	}

	if _, err := NewDecimalValue(math.Inf(1)); !errors.Is(err, ErrInvalidFactValue) {
		t.Fatalf("infinite decimal error = %v", err)
	}

	if _, err := NewDateValue(2026, time.February, 29); !errors.Is(err, ErrInvalidFactValue) {
		t.Fatalf("invalid date error = %v", err)
	}

	if _, err := NewDurationValue(-time.Second); !errors.Is(err, ErrInvalidFactValue) {
		t.Fatalf("negative duration error = %v", err)
	}
}

func TestUnknownFactMayRetainInconclusiveEvidence(t *testing.T) {
	evidence, err := NewEvidence(EvidenceParams{
		Source:     EvidenceSourceExternalSource,
		Reference:  "https://example.invalid/submission-policy",
		ObservedAt: factTestTime(),
	})
	if err != nil {
		t.Fatal(err)
	}

	fact, err := NewFact(factTestID(t), FactParams{
		Key:       "deadline.kind",
		ValueType: ValueTypeString,
		Status:    FactStatusUnknown,
		Evidence:  []Evidence{evidence},
		UnknownReason: "The source does not distinguish a hard deadline " +
			"from a target date.",
	}, factTestTime())
	if err != nil {
		t.Fatalf("create unknown fact with inconclusive evidence: %v", err)
	}

	if fact.Status() != FactStatusUnknown ||
		fact.Value().IsSet() ||
		len(fact.Evidence()) != 1 {
		t.Fatal("unknown fact did not preserve its inconclusive evidence correctly")
	}
}

func TestFactEvidenceReturnsDefensiveCopy(t *testing.T) {
	value, err := NewStringValue("FINISHLINE")
	if err != nil {
		t.Fatal(err)
	}

	fact, err := NewFact(factTestID(t), FactParams{
		Key:       "project.name",
		ValueType: ValueTypeString,
		Status:    FactStatusConfirmed,
		Value:     value,
		Evidence:  []Evidence{userInputEvidence(t)},
	}, factTestTime())
	if err != nil {
		t.Fatal(err)
	}

	returned := fact.Evidence()
	returned[0] = Evidence{}

	if !fact.Evidence()[0].IsValid() {
		t.Fatal("mutating returned evidence slice changed the fact")
	}
}
