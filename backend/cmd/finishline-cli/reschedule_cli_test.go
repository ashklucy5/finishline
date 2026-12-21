package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRescheduleCLIHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if err := executeWithIO(
		[]string{"reschedule", "help"},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{
		"reschedule propose PROJECT_ID",
		"reschedule show PROPOSAL_ID",
		"reschedule approve PROPOSAL_ID",
		"deadline-first-v1",
		"affected-first-v1",
		"atomically",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf(
				"help missing %q:\n%s",
				expected,
				stdout.String(),
			)
		}
	}
}

func TestRescheduleCLIRejectsInvalidCommandsAndArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "unknown subcommand",
			args: []string{"reschedule", "delete"},
			want: "unknown reschedule command",
		},
		{
			name: "proposal requires schedule identity",
			args: []string{
				"reschedule",
				"propose",
				"00000000-0000-7000-8000-000000000001",
			},
			want: "valid --date and --zone are required",
		},
		{
			name: "show rejects invalid proposal ID",
			args: []string{"reschedule", "show", "not-a-uuid"},
			want: "invalid proposal ID",
		},
		{
			name: "approval requires reviewed digest and actor",
			args: []string{
				"reschedule",
				"approve",
				"00000000-0000-7000-8000-000000000001",
			},
			want: "--digest, --actor and --reason are required",
		},
		{
			name: "approval rejects unknown strategy",
			args: []string{
				"reschedule",
				"approve",
				"00000000-0000-7000-8000-000000000001",
				"--digest", strings.Repeat("a", 64),
				"--actor", "test",
				"--reason", "test",
				"--strategy", "fastest-v99",
			},
			want: "unsupported --strategy",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			err := executeWithIO(
				tc.args,
				&stdout,
				&stderr,
			)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf(
					"error = %v, want substring %q",
					err,
					tc.want,
				)
			}
		})
	}
}
