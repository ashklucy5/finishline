package semantic

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVerifyProviderCredentialAccepted(t *testing.T) {
	const expectedKey = "test-groq-key"

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf(
					"method = %s, want GET",
					r.Method,
				)
			}

			if r.URL.Path != "/models" {
				t.Errorf(
					"path = %s, want /models",
					r.URL.Path,
				)
			}

			if got := r.Header.Get("Authorization"); got !=
				"Bearer "+expectedKey {
				t.Errorf(
					"authorization header was not correct",
				)
			}

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":[]}`))
		},
	))
	defer server.Close()

	result, err := verifyProviderCredential(
		context.Background(),
		server.Client(),
		server.URL+"/models",
		ProviderGroq,
		[]byte(expectedKey),
	)

	if err != nil {
		t.Fatalf(
			"verification failed: %v",
			err,
		)
	}

	if !result.Authenticated {
		t.Fatal("expected authenticated result")
	}

	if result.StatusCode != http.StatusOK {
		t.Fatalf(
			"status = %d, want 200",
			result.StatusCode,
		)
	}

	if result.Provider != ProviderGroq {
		t.Fatalf(
			"provider = %s, want groq",
			result.Provider,
		)
	}
}

func TestVerifyProviderCredentialPreservesHTTP401(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(
				`{"error":{"message":"invalid_api_key"}}`,
			))
		},
	))
	defer server.Close()

	_, err := verifyProviderCredential(
		context.Background(),
		server.Client(),
		server.URL+"/models",
		ProviderGroq,
		[]byte("invalid-test-key"),
	)

	if err == nil {
		t.Fatal("expected authentication failure")
	}

	var providerError ProviderError

	if !errors.As(err, &providerError) {
		t.Fatalf(
			"expected ProviderError, got %T",
			err,
		)
	}

	if providerError.Kind != ProviderFailureAccessDenied {
		t.Fatalf(
			"kind = %s, want access_denied",
			providerError.Kind,
		)
	}

	if providerError.StatusCode != http.StatusUnauthorized {
		t.Fatalf(
			"status = %d, want 401",
			providerError.StatusCode,
		)
	}

	if status, ok := ProviderVerificationStatus(err); !ok ||
		status != http.StatusUnauthorized {
		t.Fatalf(
			"verification status = %d, ok = %v",
			status,
			ok,
		)
	}
}

func TestVerifyProviderCredentialPreservesHTTP403(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(
				`{"error":{"message":"account restricted"}}`,
			))
		},
	))
	defer server.Close()

	_, err := verifyProviderCredential(
		context.Background(),
		server.Client(),
		server.URL+"/models",
		ProviderGroq,
		[]byte("test-key"),
	)

	if err == nil {
		t.Fatal("expected access-denied failure")
	}

	var providerError ProviderError

	if !errors.As(err, &providerError) {
		t.Fatalf(
			"expected ProviderError, got %T",
			err,
		)
	}

	if providerError.StatusCode != http.StatusForbidden {
		t.Fatalf(
			"status = %d, want 403",
			providerError.StatusCode,
		)
	}

	if strings.Contains(
		err.Error(),
		"account restricted",
	) {
		t.Fatal(
			"provider response body leaked through error",
		)
	}
}

func TestVerifyProviderCredentialUsesGETOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf(
					"verification used %s instead of GET",
					r.Method,
				)
			}

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":[]}`))
		},
	))
	defer server.Close()

	_, err := verifyProviderCredential(
		context.Background(),
		server.Client(),
		server.URL+"/models",
		ProviderGroq,
		[]byte("test-key"),
	)

	if err != nil {
		t.Fatalf(
			"verification failed: %v",
			err,
		)
	}
}
