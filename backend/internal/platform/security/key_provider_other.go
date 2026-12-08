//go:build !windows && !android

package security

import "errors"

func NewKeyProvider(dataDir string) (KeyProvider, error) {
	return nil, errors.New(
		"FINISHLINE database key provider is not implemented for this platform",
	)
}
