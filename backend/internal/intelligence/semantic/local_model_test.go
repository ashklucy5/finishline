package semantic

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

// Opt-in evaluation against synthetic objectives.
// No database or private user data is accessed.
func TestLocalModelEvaluation(t *testing.T) {
	if os.Getenv("FINISHLINE_EVAL_LOCAL_MODEL") != "1" {
		t.Skip("local model evaluation not enabled")
	}

	python := os.Getenv("FINISHLINE_LOCAL_PYTHON")
	model := os.Getenv("FINISHLINE_LOCAL_MODEL")

	if !filepath.IsAbs(python) ||
		!filepath.IsAbs(model) {
		t.Fatal(
			"set absolute local Python and model paths",
		)
	}

	if info, err := os.Stat(model); err != nil ||
		!info.Mode().IsRegular() {
		t.Fatal("local model missing")
	}

	bridge, err := filepath.Abs(
		"../../../tools/local-inference/bridge.py",
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = os.Stat(bridge); err != nil {
		t.Fatal("bridge missing", err)
	}

	g, err := NewLocalProcessGenerator(
		python,
		[]string{
			"-I",
			"-B",
			bridge,
			"--model",
			model,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	p, err := NewJSONProvider(g)
	if err != nil {
		t.Fatal(err)
	}

	d, err := NewDriver(
		p,
		MaxProviderTimeout,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name string
		what string
		why  string
		how  string
		want objective.Decision
	}{
		{
			"milk",
			"Drink two glasses of milk at 10 PM",
			"Follow my mother's request",
			"At 10 PM warm the milk already in the fridge, pour into two glasses and drink both",
			objective.Dormant,
		},
		{
			"website",
			"Finish a website by noon tomorrow",
			"Earn income",
			"Build backend, frontend, connect APIs and host",
			objective.Clarify,
		},
		{
			"chair",
			"Sit down now",
			"Rest",
			"Tie a stick to replace the broken fourth chair leg, then sit",
			"",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := rootFixture(
				t,
				tc.what,
				tc.why,
				tc.how,
			)

			started := time.Now()

			result, err := d.EvaluateRoot(
				context.Background(),
				root,
				now,
			)
			if err != nil {
				t.Fatal(err)
			}

			a := result.Assessment

			t.Logf(
				"elapsed=%s known=%t clarity_bp=%d decision=%s critical_gap=%t",
				time.Since(started),
				a.ScoreKnown,
				a.ScoreBasisPoints,
				a.Decision,
				a.HasCriticalGap,
			)

			for _, f := range a.Findings {
				t.Logf(
					"criterion=%s coverage=%s reason=%s",
					f.Criterion,
					f.Coverage,
					f.Reason,
				)
			}

			if result.NextQuestion != nil {
				t.Logf(
					"question=%+v",
					*result.NextQuestion,
				)
			}

			if tc.want != "" &&
				(a.Decision != tc.want ||
					!a.ScoreKnown) {

				t.Errorf(
					"expected %s with known clarity",
					tc.want,
				)
			}

			if tc.want == objective.Clarify &&
				result.NextQuestion == nil {
				t.Error(
					"missing useful clarification candidate",
				)
			}

			if tc.want == objective.Dormant &&
				result.NextQuestion != nil {
				t.Error("unexpected question")
			}

			if _, err = root.Apply(
				result.Entry,
			); err != nil {
				t.Fatal("entry replay", err)
			}
		})
	}
}
