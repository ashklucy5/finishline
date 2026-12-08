package parsing

import "errors"

var (
	ErrEmptyInput                 = errors.New("parser input is empty")
	ErrInputTooLong               = errors.New("parser input exceeds maximum length")
	ErrUnsupportedDateTimeGrammar = errors.New("unsupported date/time grammar")
	ErrInvalidDateTime            = errors.New("invalid date/time value")
	ErrReferenceTimeRequired      = errors.New("reference time is required")
	ErrLocationRequired           = errors.New("explicit timezone location is required")
	ErrInvalidLocalTime           = errors.New("invalid local time")
	ErrAmbiguousLocalTime         = errors.New("ambiguous local time")
	ErrUnsupportedDurationGrammar = errors.New("unsupported duration grammar")
	ErrInvalidDuration            = errors.New("invalid duration")
	ErrDurationOverflow           = errors.New("duration exceeds supported integer range")
	ErrInvalidDurationEstimate    = errors.New("invalid duration estimate")
	ErrInvalidPriority            = errors.New("priority must be between 1 and 5")
	ErrInvalidDeadlineKind        = errors.New("deadline kind must be explicitly hard or flexible")
)
