package dispatcher

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestObjectiveFollowupRequiresConfirmation(t *testing.T) {
	handlers := make(map[string]Handler)

	registerObjectiveFollowup(handlers, nil)

	tests := []struct {
		action  string
		payload string
	}{
		{
			action:  "objective.followup.sharing",
			payload: `{"confirmed":false}`,
		},
		{
			action:  "objective.followup.evaluate",
			payload: `{"confirmed":false}`,
		},
	}

	for _, test := range tests {
		t.Run(test.action, func(t *testing.T) {
			handler, exists := handlers[test.action]

			if !exists {
				t.Fatalf(
					"action is not registered: %s",
					test.action,
				)
			}

			_, err := handler(
				context.Background(),
				json.RawMessage(test.payload),
			)

			if !errors.Is(err, errInvalidArgument) {
				t.Fatalf(
					"unconfirmed operation was not rejected: %v",
					err,
				)
			}
		})
	}
}

func TestObjectiveFollowupActionsRegistered(t *testing.T) {
	handlers := make(map[string]Handler)

	registerObjectiveFollowup(handlers, nil)

	required := []string{
		"objective.followup.list",
		"objective.followup.review",
		"objective.followup.sharing",
		"objective.followup.evaluate",
	}

	for _, action := range required {
		if handlers[action] == nil {
			t.Fatalf(
				"missing objective followup action: %s",
				action,
			)
		}
	}
}
