package dispatcher

import (
	"testing"
	"time"

	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestExecutionInsightsDefaultCivilDates(t *testing.T) {
	now := time.Date(
		2026, 12, 22, 20, 0, 0, 0,
		time.UTC,
	)

	query, err := executionInsightsDates(
		executionInsightsInput{
			TimeZone: "Asia/Tokyo",
		},
		now,
	)

	if err != nil {
		t.Fatal(err)
	}

	if query.From != "2026-12-17" ||
		query.Until != "2026-12-24" ||
		query.Zone != "Asia/Tokyo" {
		t.Fatalf("unexpected reporting dates: %+v", query)
	}
}

func TestExecutionInsightsRejectsIncompleteDateRange(t *testing.T) {
	_, err := executionInsightsDates(
		executionInsightsInput{
			From:     "2026-12-22",
			TimeZone: "UTC",
		},
		time.Now(),
	)

	if err == nil {
		t.Fatal("accepted incomplete reporting range")
	}
}

func TestExecutionInsightsRejectsImplicitTimeZone(t *testing.T) {
	for _, zone := range []string{"", "Local", "invalid-zone"} {
		_, err := executionInsightsDates(
			executionInsightsInput{
				TimeZone: zone,
			},
			time.Now(),
		)

		if err == nil {
			t.Fatalf("accepted invalid zone: %q", zone)
		}
	}
}

func TestExecutionReminderLeaseVisibility(t *testing.T) {
	token, err := id.NewUUIDv7At(time.Now())
	if err != nil {
		t.Fatal(err)
	}

	value := execution.Reminder{
		LeaseToken: &token,
	}

	public := executionReminderOutput(value, false)

	if _, exists := public["lease_token"]; exists {
		t.Fatal("ordinary reminder read exposed lease token")
	}

	claimed := executionReminderOutput(value, true)

	actual, ok := claimed["lease_token"].(*string)

	if !ok || actual == nil || *actual != token.String() {
		t.Fatal("claimed reminder did not expose its own lease")
	}
}

func TestExecutionReminderPreservesDeliveryState(t *testing.T) {
	value := execution.Reminder{
		Status: "leased",
	}

	result := executionReminderOutput(value, true)

	if result["status"] != "leased" {
		t.Fatal("claim must not imply delivery")
	}

	if value, ok := result["delivered_at"].(*time.Time); !ok || value != nil {
		t.Fatal("delivery timestamp must remain absent")
	}
}
