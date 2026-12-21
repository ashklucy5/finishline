package semantic

import "errors"

var (
	ErrEvaluationDigest   = errors.New("semantic evaluation request digest mismatch")
	ErrEvaluationEvidence = errors.New("semantic evaluation referenced unsupported evidence")

	ErrProviderAccessDenied     = errors.New("semantic provider access denied")
	ErrProviderCreditsExhausted = errors.New("semantic provider credits exhausted")
	ErrProviderRateLimited      = errors.New("semantic provider rate limited")
	ErrProviderRefused          = errors.New("semantic provider refused the request")
	ErrProviderTruncated        = errors.New("semantic provider response was truncated")
	ErrProviderRedirect         = errors.New("semantic provider redirect blocked")
	ErrProviderRejected         = errors.New("semantic provider rejected the request")
)

type ProviderFailureKind string

const (
	ProviderFailureTransport        ProviderFailureKind = "transport"
	ProviderFailureAccessDenied     ProviderFailureKind = "access_denied"
	ProviderFailureCreditsExhausted ProviderFailureKind = "credits_exhausted"
	ProviderFailureRateLimited      ProviderFailureKind = "rate_limited"
	ProviderFailureRefused          ProviderFailureKind = "refused"
	ProviderFailureTruncated        ProviderFailureKind = "truncated"
	ProviderFailureRedirect         ProviderFailureKind = "redirect"
	ProviderFailureRejected         ProviderFailureKind = "rejected"
)

// ProviderError contains safe diagnostic metadata only.
type ProviderError struct {
	Kind         ProviderFailureKind
	StatusCode   int
	Retryable    bool
	FallbackSafe bool
}

func (e ProviderError) Error() string {
	switch e.Kind {
	case ProviderFailureTransport:
		return "semantic provider transport failed"
	case ProviderFailureAccessDenied:
		return "semantic provider access denied"
	case ProviderFailureCreditsExhausted:
		return "semantic provider reports insufficient credits or quota"
	case ProviderFailureRateLimited:
		return "semantic provider rate limit reached"
	case ProviderFailureRefused:
		return "semantic provider refused the request"
	case ProviderFailureTruncated:
		return "semantic provider response was truncated or exceeded its limit"
	case ProviderFailureRedirect:
		return "semantic provider redirect blocked"
	default:
		return "semantic provider rejected the request"
	}
}

func (e ProviderError) Is(target error) bool {
	if target == ErrProviderFailure {
		return true
	}

	switch e.Kind {
	case ProviderFailureAccessDenied:
		return target == ErrProviderAccessDenied
	case ProviderFailureCreditsExhausted:
		return target == ErrProviderCreditsExhausted
	case ProviderFailureRateLimited:
		return target == ErrProviderRateLimited
	case ProviderFailureRefused:
		return target == ErrProviderRefused
	case ProviderFailureTruncated:
		return target == ErrProviderTruncated
	case ProviderFailureRedirect:
		return target == ErrProviderRedirect
	case ProviderFailureRejected:
		return target == ErrProviderRejected
	default:
		return false
	}
}
