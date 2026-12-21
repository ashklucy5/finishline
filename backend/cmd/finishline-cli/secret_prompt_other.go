//go:build !windows

package main

import (
	"errors"
	"io"
)

func readSecretFromConsole(
	_ io.Writer,
	_ string,
) ([]byte, error) {
	return nil, errors.New(
		"masked API-key entry is currently available through the Windows CLI; use the platform application's secure credential interface on other platforms",
	)
}
