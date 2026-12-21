package semantic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const MaxLocalInputBytes = 16 * 1024 * 1024

var ErrLocalProcess = errors.New(
	"local inference process failed",
)

// LocalProcessGenerator runs an explicitly trusted, local executable.
// It is not an OS sandbox. No user statement is used as an argument.
type LocalProcessGenerator struct {
	executable string
	args       []string
	gate       chan struct{}
}

var _ JSONGenerator = (*LocalProcessGenerator)(nil)

func NewLocalProcessGenerator(
	executable string,
	args []string,
) (*LocalProcessGenerator, error) {
	if !filepath.IsAbs(executable) {
		return nil, ErrInvalidDriver
	}

	info, err := os.Stat(executable)

	if err != nil || !info.Mode().IsRegular() {
		return nil, ErrInvalidDriver
	}

	return &LocalProcessGenerator{
		executable: executable,
		args:       append([]string(nil), args...),
		gate:       make(chan struct{}, 1),
	}, nil
}

type localInput struct {
	Instructions   string `json:"instructions"`
	RequestJSON    string `json:"request_json"`
	RequestDigest  string `json:"request_digest"`
	MaxOutputBytes int    `json:"max_output_bytes"`
}

// boundedOutput cancels the child at the first excess byte.
// The captured buffer never exceeds the negotiated limit.
// os/exec has one stdout copier.
type boundedOutput struct {
	buf      bytes.Buffer
	max      int
	overflow bool
	cancel   context.CancelFunc
}

func (b *boundedOutput) Write(p []byte) (int, error) {
	if len(p) > b.max-b.buf.Len() {
		b.overflow = true
		b.cancel()

		return 0, ErrInvalidResponse
	}

	return b.buf.Write(p)
}

func (g *LocalProcessGenerator) Generate(
	ctx context.Context,
	in JSONInvocation,
) ([]byte, error) {
	if g == nil || g.gate == nil || ctx == nil {
		return nil, ErrInvalidDriver
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if in.MaxOutputBytes < 1 ||
		in.MaxOutputBytes > MaxResponseBytes ||
		len(in.RequestJSON) == 0 ||
		len(in.RequestJSON) > MaxRequestBytes ||
		len(in.Instructions) == 0 ||
		len(in.Instructions) > 65536 ||
		len(in.RequestDigest) != 64 {

		return nil, ErrInvalidRequest
	}

	payload, err := json.Marshal(
		localInput{
			Instructions:   in.Instructions,
			RequestJSON:    in.RequestJSON,
			RequestDigest:  in.RequestDigest,
			MaxOutputBytes: in.MaxOutputBytes,
		},
	)

	if err != nil || len(payload) > MaxLocalInputBytes {
		return nil, ErrInvalidRequest
	}

	// Bound the whole operation including waiting
	// for an earlier inference.
	ctx, cancel := context.WithTimeout(
		ctx,
		MaxProviderTimeout,
	)
	defer cancel()

	select {
	case g.gate <- struct{}{}:
		defer func() {
			<-g.gate
		}()

	case <-ctx.Done():
		return nil, ctx.Err()
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	child, stop := context.WithCancel(ctx)
	defer stop()

	output := &boundedOutput{
		max:    in.MaxOutputBytes,
		cancel: stop,
	}

	cmd := exec.CommandContext(
		child,
		g.executable,
		g.args...,
	)

	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = output

	// Do not collect model diagnostics or echo
	// potentially private prompts.
	cmd.Stderr = nil

	cmd.WaitDelay = 2 * time.Second

	err = cmd.Run()

	if e := ctx.Err(); e != nil {
		return nil, e
	}

	if output.overflow {
		return nil, ErrInvalidResponse
	}

	if err != nil {
		return nil, ErrLocalProcess
	}

	if output.buf.Len() == 0 {
		return nil, ErrInvalidResponse
	}

	return output.buf.Bytes(), nil
}
