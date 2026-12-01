package integration

import (
	"context"
	"os"
	"testing"
	"time"
)

const integrationOptInEnvironment = "FINISHLINE_INTEGRATION"

// requireIntegration keeps platform-dependent integration tests opt-in.
func requireIntegration(t *testing.T) {
	t.Helper()

	if os.Getenv(integrationOptInEnvironment) != "1" {
		t.Skip(
			"set FINISHLINE_INTEGRATION=1 to run integration tests",
		)
	}
}

// newIntegrationContext provides a bounded context for integration tests.
func newIntegrationContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	t.Cleanup(cancel)

	return ctx
}

// TestIntegrationHarnessContext verifies the integration test harness.
// Actual database integration tests will use these helpers.
func TestIntegrationHarnessContext(t *testing.T) {
	requireIntegration(t)

	ctx := newIntegrationContext(t)

	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("integration context must have a deadline")
	}

	if time.Until(deadline) <= 0 {
		t.Fatal("integration context deadline has expired")
	}

	if err := ctx.Err(); err != nil {
		t.Fatalf("integration context is already cancelled: %v", err)
	}
}
