package facts

import (
	"strings"
	"time"
)

// EvidenceSource identifies where a fact's supporting evidence originated.
type EvidenceSource string

const (
	EvidenceSourceUserInput             EvidenceSource = "user_input"
	EvidenceSourceCanonicalRecord       EvidenceSource = "canonical_record"
	EvidenceSourceExternalSource        EvidenceSource = "external_source"
	EvidenceSourceDeterministicRule     EvidenceSource = "deterministic_rule"
	EvidenceSourceHistoricalObservation EvidenceSource = "historical_observation"
	EvidenceSourceImportedRecord        EvidenceSource = "imported_record"
)

// IsValid reports whether the evidence source is supported.
func (s EvidenceSource) IsValid() bool {
	switch s {
	case EvidenceSourceUserInput,
		EvidenceSourceCanonicalRecord,
		EvidenceSourceExternalSource,
		EvidenceSourceDeterministicRule,
		EvidenceSourceHistoricalObservation,
		EvidenceSourceImportedRecord:
		return true
	default:
		return false
	}
}

// EvidenceParams describes provenance without copying the source's potentially
// sensitive content into the intelligence model.
type EvidenceParams struct {
	Source EvidenceSource

	// Reference identifies the source record or external reference.
	// For a canonical record this is normally the canonical entity ID.
	Reference string

	// EntityType and Field identify a field read from a canonical record.
	EntityType string
	Field      string

	// SourceRevision is mandatory for canonical-record evidence.
	SourceRevision int64

	// RuleID and RuleVersion identify a deterministic rule that produced
	// or validated the evidence.
	RuleID      string
	RuleVersion int64

	// ObservedAt records when external or historical evidence was observed.
	ObservedAt time.Time
}

// Evidence is immutable provenance metadata attached to a Fact.
type Evidence struct {
	source         EvidenceSource
	reference      string
	entityType     string
	field          string
	sourceRevision int64
	ruleID         string
	ruleVersion    int64
	observedAt     time.Time
	valid          bool
}

// NewEvidence validates and constructs provenance metadata.
func NewEvidence(params EvidenceParams) (Evidence, error) {
	params.Reference = strings.TrimSpace(params.Reference)
	params.EntityType = strings.TrimSpace(params.EntityType)
	params.Field = strings.TrimSpace(params.Field)
	params.RuleID = strings.TrimSpace(params.RuleID)

	if !params.Source.IsValid() {
		return Evidence{}, ErrInvalidEvidenceSource
	}

	switch params.Source {
	case EvidenceSourceCanonicalRecord:
		if params.Reference == "" ||
			params.EntityType == "" ||
			params.Field == "" ||
			params.SourceRevision < 1 {
			return Evidence{}, ErrInvalidEvidence
		}

	case EvidenceSourceExternalSource:
		if params.Reference == "" || params.ObservedAt.IsZero() {
			return Evidence{}, ErrInvalidEvidence
		}

	case EvidenceSourceDeterministicRule:
		if params.RuleID == "" || params.RuleVersion < 1 {
			return Evidence{}, ErrInvalidEvidence
		}

	case EvidenceSourceHistoricalObservation:
		if params.Reference == "" || params.ObservedAt.IsZero() {
			return Evidence{}, ErrInvalidEvidence
		}

	case EvidenceSourceImportedRecord:
		if params.Reference == "" {
			return Evidence{}, ErrInvalidEvidence
		}
	}

	return Evidence{
		source:         params.Source,
		reference:      params.Reference,
		entityType:     params.EntityType,
		field:          params.Field,
		sourceRevision: params.SourceRevision,
		ruleID:         params.RuleID,
		ruleVersion:    params.RuleVersion,
		observedAt:     normalizeOptionalTime(params.ObservedAt),
		valid:          true,
	}, nil
}

func normalizeOptionalTime(value time.Time) time.Time {
	if value.IsZero() {
		return time.Time{}
	}

	return value.UTC()
}

// IsValid reports whether this Evidence was created through NewEvidence.
func (e Evidence) IsValid() bool {
	return e.valid
}

func (e Evidence) Source() EvidenceSource {
	return e.source
}

func (e Evidence) Reference() string {
	return e.reference
}

func (e Evidence) EntityType() string {
	return e.entityType
}

func (e Evidence) Field() string {
	return e.field
}

func (e Evidence) SourceRevision() int64 {
	return e.sourceRevision
}

func (e Evidence) RuleID() string {
	return e.ruleID
}

func (e Evidence) RuleVersion() int64 {
	return e.ruleVersion
}

func (e Evidence) ObservedAt() time.Time {
	return e.observedAt
}
