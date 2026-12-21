//go:build windows

package main

import (
	"errors"
	"fmt"
	"io"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/sys/windows"
)

const maxSecretConsoleUnits = 8192

func readSecretFromConsole(
	output io.Writer,
	prompt string,
) ([]byte, error) {
	if output == nil {
		output = io.Discard
	}

	handle := windows.Stdin
	var originalMode uint32

	if err := windows.GetConsoleMode(
		handle,
		&originalMode,
	); err != nil {
		return nil, errors.New(
			"API keys must be entered in an interactive Windows console; redirected input is not accepted",
		)
	}

	hiddenMode := originalMode &^ windows.ENABLE_ECHO_INPUT

	if err := windows.SetConsoleMode(
		handle,
		hiddenMode,
	); err != nil {
		return nil, errors.New(
			"could not disable console echo for secure API-key entry",
		)
	}

	defer func() {
		_ = windows.SetConsoleMode(handle, originalMode)
	}()

	if _, err := fmt.Fprint(output, prompt); err != nil {
		return nil, err
	}

	buffer := make([]uint16, maxSecretConsoleUnits)
	defer clear(buffer)

	var read uint32

	if err := windows.ReadConsole(
		handle,
		&buffer[0],
		uint32(len(buffer)),
		&read,
		nil,
	); err != nil {
		_, _ = fmt.Fprintln(output)

		return nil, errors.New(
			"could not read API key from the Windows console",
		)
	}

	_, _ = fmt.Fprintln(output)

	if int(read) >= len(buffer) {
		return nil, errors.New(
			"API key input exceeded the console input limit",
		)
	}

	length := int(read)

	for length > 0 &&
		(buffer[length-1] == '\r' ||
			buffer[length-1] == '\n') {
		length--
	}

	runes := utf16.Decode(buffer[:length])
	defer clear(runes)

	secret := make(
		[]byte,
		0,
		len(runes)*4,
	)

	for _, value := range runes {
		secret = utf8.AppendRune(secret, value)
	}

	if len(secret) == 0 {
		clear(secret)

		return nil, errors.New("API key cannot be empty")
	}

	return secret, nil
}
