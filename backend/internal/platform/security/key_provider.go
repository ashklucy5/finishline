package security

import (
	"context"
	"errors"
)

var (
	ErrDatabaseKeyMissing = errors.New(
		"database encryption key is missing",
	)

	ErrDatabaseKeyAlreadyExists = errors.New(
		"database encryption key already exists",
	)
)

// KeyProvider securely loads or creates the database encryption key.
//
// Implementations must never persist the raw key as plaintext.
type KeyProvider interface {
	LoadOrCreate(
		ctx context.Context,
		databasePath string,
	) ([]byte, error)
}
