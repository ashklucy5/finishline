package dispatcher

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestPortableBackupRequiresConfirmation(t *testing.T) {
	handlers := make(map[string]Handler)

	registerPortableBackup(handlers, nil)

	handler, exists := handlers["settings.backup.export"]
	if !exists {
		t.Fatal("portable backup export action is not registered")
	}

	_, err := handler(
		context.Background(),
		json.RawMessage(`{"confirmed":false}`),
	)

	if !errors.Is(err, errInvalidArgument) {
		t.Fatalf(
			"unconfirmed portable backup export was not rejected: %v",
			err,
		)
	}
}

func TestPortableBackupActionsRegistered(t *testing.T) {
	handlers := make(map[string]Handler)

	registerPortableBackup(handlers, nil)

	required := []string{
		"settings.backup.export",
		"settings.backup.discard",
	}

	for _, action := range required {
		if handlers[action] == nil {
			t.Fatalf(
				"missing portable backup action: %s",
				action,
			)
		}
	}
}
