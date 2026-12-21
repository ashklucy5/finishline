package semantic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLocalProcessHelper(t *testing.T) {
	// Only the explicitly spawned test child
	// executes this helper.
	mode := ""

	for i, a := range os.Args {
		if a == "--" && i+1 < len(os.Args) {
			mode = os.Args[i+1]
			break
		}
	}

	if mode == "" {
		return
	}

	var in localInput

	if json.NewDecoder(os.Stdin).Decode(&in) != nil {
		os.Exit(3)
	}

	switch mode {
	case "echo":
		io.WriteString(
			os.Stdout,
			in.RequestJSON,
		)

	case "overflow":
		io.WriteString(
			os.Stdout,
			strings.Repeat(
				"x",
				in.MaxOutputBytes+1,
			),
		)

	case "fail":
		io.WriteString(
			os.Stdout,
			"private partial output",
		)

		os.Exit(4)

	case "empty":

	case "wait":
		time.Sleep(30 * time.Second)

	default:
		os.Exit(5)
	}

	os.Exit(0)
}

func TestLocalProcessBoundary(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		mode string
		want error
	}{
		{"echo", nil},
		{"overflow", ErrInvalidResponse},
		{"fail", ErrLocalProcess},
		{"empty", ErrInvalidResponse},
		{"wait", context.DeadlineExceeded},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			g, err := NewLocalProcessGenerator(
				exe,
				[]string{
					"-test.run=^TestLocalProcessHelper$",
					"--",
					tc.mode,
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			ctx := context.Background()

			if tc.mode == "wait" {
				c, cancel := context.WithTimeout(
					ctx,
					100*time.Millisecond,
				)
				defer cancel()

				ctx = c
			}

			in := JSONInvocation{
				Instructions:   "trusted",
				RequestJSON:    `{"text":"untrusted"}`,
				RequestDigest:  strings.Repeat("a", 64),
				MaxOutputBytes: 128,
			}

			raw, err := g.Generate(ctx, in)

			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}

			if tc.want == nil &&
				string(raw) != in.RequestJSON {
				t.Fatal(string(raw))
			}

			if tc.want != nil && raw != nil {
				t.Fatal("partial output escaped")
			}
		})
	}

	if _, err := NewLocalProcessGenerator(
		"relative.exe",
		nil,
	); !errors.Is(err, ErrInvalidDriver) {
		t.Fatal(err)
	}

	g, err := NewLocalProcessGenerator(exe, nil)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	if _, err = g.Generate(
		ctx,
		JSONInvocation{},
	); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
