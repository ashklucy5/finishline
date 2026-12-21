package semantic

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	providerVerificationTimeout    = 20 * time.Second
	maxVerificationErrorBodyBytes  = 64 * 1024
	maxVerificationCredentialBytes = 4096
)

type ProviderCredentialVerification struct {
	Provider      ProviderID
	StatusCode    int
	Authenticated bool
}

// VerifyRegisteredProviderCredential performs a lightweight authenticated
// GET against the provider's fixed model-list endpoint.
//
// It never submits an inference request and never generates model output.
func VerifyRegisteredProviderCredential(
	ctx context.Context,
	provider ProviderID,
	apiKey []byte,
) (ProviderCredentialVerification, error) {
	if ctx == nil {
		return ProviderCredentialVerification{}, ErrInvalidProviderConfig
	}

	if err := ctx.Err(); err != nil {
		return ProviderCredentialVerification{}, err
	}

	profile, ok := LookupProviderProfile(provider)
	if !ok {
		return ProviderCredentialVerification{}, ErrInvalidProviderConfig
	}

	endpoint, err := providerModelsEndpoint(profile)
	if err != nil {
		return ProviderCredentialVerification{}, err
	}

	key := bytes.TrimSpace(apiKey)

	if len(key) == 0 ||
		len(key) > maxVerificationCredentialBytes ||
		!utf8.Valid(key) {
		return ProviderCredentialVerification{}, ErrInvalidProviderConfig
	}

	for _, value := range key {
		if value < 0x20 || value == 0x7f {
			return ProviderCredentialVerification{}, ErrInvalidProviderConfig
		}
	}

	client := &http.Client{
		Timeout: providerVerificationTimeout,
		CheckRedirect: func(
			_ *http.Request,
			_ []*http.Request,
		) error {
			return http.ErrUseLastResponse
		},
	}

	return verifyProviderCredential(
		ctx,
		client,
		endpoint,
		provider,
		key,
	)
}

func providerModelsEndpoint(
	profile ProviderProfile,
) (string, error) {
	chatEndpoint, err := validateRegisteredEndpoint(profile)
	if err != nil {
		return "", err
	}

	parsed, err := url.Parse(chatEndpoint)
	if err != nil {
		return "", ErrInvalidProviderConfig
	}

	if !strings.HasSuffix(
		parsed.Path,
		"/chat/completions",
	) {
		return "", ErrInvalidProviderConfig
	}

	parsed.Path = strings.TrimSuffix(
		parsed.Path,
		"/chat/completions",
	) + "/models"

	parsed.RawPath = ""
	parsed.RawQuery = ""
	parsed.Fragment = ""

	return parsed.String(), nil
}

func verifyProviderCredential(
	ctx context.Context,
	client *http.Client,
	endpoint string,
	provider ProviderID,
	apiKey []byte,
) (ProviderCredentialVerification, error) {
	if ctx == nil ||
		client == nil ||
		strings.TrimSpace(endpoint) == "" ||
		len(apiKey) == 0 {
		return ProviderCredentialVerification{}, ErrInvalidProviderConfig
	}

	if err := ctx.Err(); err != nil {
		return ProviderCredentialVerification{}, err
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return ProviderCredentialVerification{}, ErrInvalidProviderConfig
	}

	request.Header.Set(
		"Authorization",
		"Bearer "+string(apiKey),
	)
	request.Header.Set("Accept", "application/json")

	response, err := client.Do(request)

	// Do not retain the authorization header after the request.
	request.Header.Del("Authorization")

	if err != nil {
		if ctx.Err() != nil {
			return ProviderCredentialVerification{}, ctx.Err()
		}

		return ProviderCredentialVerification{}, ProviderError{
			Kind:      ProviderFailureTransport,
			Retryable: true,
		}
	}

	defer response.Body.Close()

	if response.StatusCode >= 200 &&
		response.StatusCode < 300 {

		// The provider accepted the authenticated request.
		// Drain only a bounded amount; the complete model catalog
		// is unnecessary for an authentication check.
		_, _ = io.Copy(
			io.Discard,
			io.LimitReader(
				response.Body,
				maxVerificationErrorBodyBytes,
			),
		)

		return ProviderCredentialVerification{
			Provider:      provider,
			StatusCode:    response.StatusCode,
			Authenticated: true,
		}, nil
	}

	body, readErr := io.ReadAll(
		io.LimitReader(
			response.Body,
			maxVerificationErrorBodyBytes+1,
		),
	)

	if readErr != nil {
		return ProviderCredentialVerification{}, ProviderError{
			Kind:       ProviderFailureTransport,
			StatusCode: response.StatusCode,
			Retryable:  true,
		}
	}

	defer clear(body)

	if len(body) > maxVerificationErrorBodyBytes {
		return ProviderCredentialVerification{}, ProviderError{
			Kind:       ProviderFailureTruncated,
			StatusCode: response.StatusCode,
		}
	}

	// providerHTTPFailure returns sanitized error metadata.
	// Provider response bodies and credential values are never exposed.
	return ProviderCredentialVerification{},
		providerHTTPFailure(response.StatusCode, body)
}

// ProviderVerificationStatus extracts the safe HTTP status from a
// provider verification error without exposing response content.
func ProviderVerificationStatus(err error) (int, bool) {
	var providerError ProviderError

	if !errors.As(err, &providerError) {
		return 0, false
	}

	return providerError.StatusCode, true
}
