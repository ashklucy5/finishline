package security

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var ErrInMemoryKeyProviderClosed = errors.New(
	"in-memory key provider is closed",
)

// InMemoryKeyProvider holds a copy of a platform-protected key.
//
// The Android host loads the key from Android Keystore before
// passing it into the Go initialization boundary.
//
// This provider never persists the key.
type InMemoryKeyProvider struct {
	mu     sync.RWMutex
	key    []byte
	closed bool
}

func NewInMemoryKeyProvider(
	key []byte,
) (*InMemoryKeyProvider, error) {
	if len(key) != VaultMasterKeySize {
		return nil, errors.New(
			"database encryption key must be exactly 32 bytes",
		)
	}

	return &InMemoryKeyProvider{
		key: append([]byte(nil), key...),
	}, nil
}

func (p *InMemoryKeyProvider) LoadOrCreate(
	ctx context.Context,
	databasePath string,
) ([]byte, error) {
	if ctx == nil {
		return nil, errors.New(
			"database key context cannot be nil",
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if strings.TrimSpace(databasePath) == "" {
		return nil, errors.New(
			"database path is required",
		)
	}

	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.closed {
		return nil, ErrInMemoryKeyProviderClosed
	}

	return append([]byte(nil), p.key...), nil
}

// Close clears the provider's in-memory key.
func (p *InMemoryKeyProvider) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil
	}

	clear(p.key)
	p.key = nil
	p.closed = true

	return nil
}
