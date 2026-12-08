package facts

import "errors"

var (
	ErrInvalidFactID         = errors.New("invalid fact identifier")
	ErrInvalidFactKey        = errors.New("invalid fact key")
	ErrInvalidFactValueType  = errors.New("invalid fact value type")
	ErrInvalidFactValue      = errors.New("invalid fact value")
	ErrFactValueTypeMismatch = errors.New("fact value does not match its declared type")
	ErrInvalidFactStatus     = errors.New("invalid fact status")
	ErrFactEvidenceRequired  = errors.New("confirmed or estimated facts require evidence")
	ErrFactEvidenceInvalid   = errors.New("fact contains invalid evidence")
	ErrFactUnknownReason     = errors.New("unknown facts require an explanation")
	ErrFactUnexpectedReason  = errors.New("confirmed or estimated facts cannot have an unknown reason")
	ErrInvalidFactTimestamp  = errors.New("invalid fact timestamp")
	ErrInvalidEvidenceSource = errors.New("invalid evidence source")
	ErrInvalidEvidence       = errors.New("invalid evidence metadata")
)
