//go:build android

package security

import "errors"

// NewKeyProvider deliberately requires an injected provider on Android.
//
// Android's host application must load the database encryption key
// from Android Keystore and inject it through
// bootstrap.NewWithOptionsAndKeyProvider.
//
// This prevents accidental creation of unprotected database keys.
func NewKeyProvider(dataDir string) (KeyProvider, error) {
	return nil, errors.New(
		"Android requires a host-provided protected database key",
	)
}
