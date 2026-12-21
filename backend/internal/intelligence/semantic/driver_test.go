package semantic

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var now = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)

type scriptedProvider struct {
	assessments   int
	questionCalls int

	assess    func(context.Context, Request) (AssessmentResponse, error)
	questions func(context.Context, Request) (QuestionResponse, error)
}

func (p *scriptedProvider) Assess(
	ctx context.Context,
	r Request,
) (AssessmentResponse, error) {
	p.assessments++
	return p.assess(ctx, r)
}

func (p *scriptedProvider) Questions(
	ctx context.Context,
	r Request,
) (QuestionResponse, error) {
	p.questionCalls++
	return p.questions(ctx, r)
}

func findings(unclear bool) []objective.Finding {
	var out []objective.Finding

	for _, r := range objective.Rubric() {
		f := objective.Finding{
			Criterion:   r.Criterion,
			Coverage:    objective.Resolved,
			Reason:      "Scripted review",
			EvidenceRef: objective.HowFactKey,
		}

		if unclear && r.Criterion == objective.Method {
			f.Coverage = objective.Partial
			f.CriticalGap = true
		}

		out = append(out, f)
	}

	return out
}

func scripted(unclear bool) *scriptedProvider {
	return &scriptedProvider{
		assess: func(_ context.Context, r Request) (AssessmentResponse, error) {
			return AssessmentResponse{
				RequestDigest: r.Digest(),
				Findings:      findings(unclear),
			}, nil
		},

		questions: func(_ context.Context, r Request) (QuestionResponse, error) {
			return QuestionResponse{
				RequestDigest: r.Digest(),
				Questions: []objective.QuestionSpec{
					{
						Key:       "completion_scope",
						Criterion: objective.Method,
						Prompt:    "What must be working by noon?",
						Reason:    "Define the intended implementation",
						Suggestions: []string{
							"Working prototype",
							"Fully functional website",
						},
					},
				},
			}, nil
		},
	}
}

func rootChange(
	t *testing.T,
	s objective.JournalState,
	c objective.Change,
) objective.JournalState {
	t.Helper()

	next, _, err := s.Prepare(s.Sequence(), c)
	if err != nil {
		t.Fatal(err)
	}

	return next
}

func rootFixture(
	t *testing.T,
	what, why, how string,
) objective.JournalState {
	t.Helper()

	s, err := objective.NewJournal(id.UUID{1})
	if err != nil {
		t.Fatal(err)
	}

	s = rootChange(t, s, objective.Change{
		Kind: objective.BeginObjective,
		At:   now,
	})

	for _, a := range []objective.AnswerChange{
		{Question: objective.What, Text: what},
		{Question: objective.Why, Text: why},
		{Question: objective.How, Text: how},
	} {
		if a.Text == "" {
			break
		}

		s = rootChange(t, s, objective.Change{
			Kind:   objective.SubmitObjectiveAnswer,
			At:     now,
			Answer: &a,
		})
	}

	return s
}

func newDriver(t *testing.T, p Provider) *Driver {
	t.Helper()

	d, err := NewDriver(p, time.Second)
	if err != nil {
		t.Fatal(err)
	}

	return d
}

func TestRootGateAndClearMilk(t *testing.T) {
	ctx := context.Background()
	p := scripted(false)
	d := newDriver(t, p)

	root := rootFixture(
		t,
		"Drink two glasses of milk at 10 PM",
		"Get stronger and follow mom's request",
		"",
	)

	if _, err := d.EvaluateRoot(
		ctx, root, now,
	); !errors.Is(err, objective.ErrIncompleteObjective) {
		t.Fatal(err)
	}

	if p.assessments != 0 || p.questionCalls != 0 {
		t.Fatal("provider invoked before HOW")
	}

	root = rootChange(t, root, objective.Change{
		Kind: objective.SubmitObjectiveAnswer,
		At:   now,
		Answer: &objective.AnswerChange{
			Question: objective.How,
			Text:     "Warm milk, pour into glasses and drink",
		},
	})

	result, err := d.EvaluateRoot(ctx, root, now)

	if err != nil ||
		result.Assessment.Decision != objective.Dormant ||
		result.NextQuestion != nil ||
		p.assessments != 1 ||
		p.questionCalls != 0 {
		t.Fatal(result, err)
	}

	original, _ := root.Session()

	if original.Status() != objective.NeedsAssessment {
		t.Fatal("driver mutated root")
	}

	root, err = root.Apply(result.Entry)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = d.EvaluateRoot(
		ctx, root, now,
	); !errors.Is(err, ErrAssistanceNotNeeded) {
		t.Fatal(err)
	}

	if p.assessments != 1 {
		t.Fatal("dormant objective reassessed")
	}
}

func TestWebsiteQuestionGateAndReplay(t *testing.T) {
	p := scripted(true)
	d := newDriver(t, p)
	ctx := context.Background()

	root := rootFixture(
		t,
		"Finish website by noon tomorrow",
		"Earn money",
		"Build backend, frontend, APIs and host",
	)

	originalQuestions := p.questions

	p.questions = func(
		ctx context.Context,
		r Request,
	) (QuestionResponse, error) {
		doc, err := r.Document()

		if err != nil ||
			doc.Stage != QuestionStage ||
			doc.Assessment == nil ||
			doc.Assessment.ScoreBasisPoints != 8500 ||
			!doc.Assessment.HasCriticalGap {
			t.Fatal(doc, err)
		}

		return originalQuestions(ctx, r)
	}

	result, err := d.EvaluateRoot(ctx, root, now)

	if err != nil ||
		result.NextQuestion == nil ||
		result.Assessment.Decision != objective.Clarify ||
		p.assessments != 1 ||
		p.questionCalls != 1 {
		t.Fatal(result, err)
	}

	changed := rootChange(t, root, objective.Change{
		Kind: objective.SubmitObjectiveAnswer,
		At:   now,
		Answer: &objective.AnswerChange{
			Question: objective.How,
			Text:     "Use a static website",
		},
	})

	if _, err = changed.Apply(result.Entry); err == nil {
		t.Fatal("stale review accepted")
	}

	next, err := root.Apply(result.Entry)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = d.EvaluateRoot(
		ctx, next, now,
	); !errors.Is(err, ErrAssistanceNotNeeded) {
		t.Fatal(err)
	}

	next = rootChange(t, next, objective.Change{
		Kind: objective.RecordObjectiveResponse,
		At:   now,
		Response: &objective.ResponseChange{
			QuestionID: result.NextQuestion.Question.ID,
			Kind:       objective.Answered,
			Text:       "A working prototype",
		},
	})

	result, err = d.EvaluateRoot(ctx, next, now)

	if err != nil || result.NextQuestion != nil {
		t.Fatal("answered question repeated", result, err)
	}
}

func TestProviderValidation(t *testing.T) {
	root := rootFixture(
		t,
		"Finish website",
		"Earn money",
		"Build backend and frontend",
	)

	for _, tc := range []struct {
		name          string
		edit          func(*scriptedProvider)
		want          error
		questionCalls int
	}{
		{
			"provider failure",
			func(p *scriptedProvider) {
				p.assess = func(
					context.Context, Request,
				) (AssessmentResponse, error) {
					return AssessmentResponse{}, errors.New("unavailable")
				}
			},
			ErrProviderFailure,
			0,
		},
		{
			"stale assessment",
			func(p *scriptedProvider) {
				p.assess = func(
					context.Context, Request,
				) (AssessmentResponse, error) {
					return AssessmentResponse{}, nil
				}
			},
			ErrInvalidResponse,
			0,
		},
		{
			"unknown evidence",
			func(p *scriptedProvider) {
				p.assess = func(
					_ context.Context,
					r Request,
				) (AssessmentResponse, error) {
					f := findings(true)
					f[0].EvidenceRef = "fabricated"

					return AssessmentResponse{
						RequestDigest: r.Digest(),
						Findings:      f,
					}, nil
				}
			},
			objective.ErrUnknownEvidence,
			0,
		},
		{
			"unknown coverage",
			func(p *scriptedProvider) {
				p.assess = func(
					_ context.Context,
					r Request,
				) (AssessmentResponse, error) {
					return AssessmentResponse{
						RequestDigest: r.Digest(),
					}, nil
				}
			},
			nil,
			0,
		},
		{
			"stale questions",
			func(p *scriptedProvider) {
				p.questions = func(
					context.Context, Request,
				) (QuestionResponse, error) {
					return QuestionResponse{}, nil
				}
			},
			ErrInvalidResponse,
			1,
		},
		{
			"resolved criterion",
			func(p *scriptedProvider) {
				p.questions = func(
					_ context.Context,
					r Request,
				) (QuestionResponse, error) {
					return QuestionResponse{
						RequestDigest: r.Digest(),
						Questions: []objective.QuestionSpec{
							{
								Key:       "other",
								Criterion: objective.Outcome,
								Prompt:    "What outcome?",
								Reason:    "Invalid resolved question",
							},
						},
					}, nil
				}
			},
			objective.ErrInvalidQuestion,
			1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := scripted(true)
			tc.edit(p)

			d := newDriver(t, p)

			r, err := d.EvaluateRoot(
				context.Background(),
				root,
				now,
			)

			if !errors.Is(err, tc.want) ||
				p.questionCalls != tc.questionCalls {
				t.Fatal(r, err, p.questionCalls)
			}

			if tc.want != nil && r.Entry.Sequence != 0 {
				t.Fatal("invalid output produced entry")
			}

			if tc.want == nil &&
				(r.Assessment.ScoreKnown || r.NextQuestion != nil) {
				t.Fatal(r)
			}
		})
	}
}

func TestNodeGateAndScopeBinding(t *testing.T) {
	root := rootFixture(
		t,
		"Find a job",
		"Earn income",
		"Prepare applications",
	)

	rootID, nodeID := id.UUID{10}, id.UUID{11}

	n, err := cognitive.NewNetwork(
		root,
		rootID,
		[]cognitive.Node{
			{
				ID:    rootID,
				Kind:  cognitive.Objective,
				Title: "Find a job",
				Reference: cognitive.Reference{
					Kind: cognitive.TaskReference,
					ID:   id.UUID{1},
				},
			},
			{
				ID:    nodeID,
				Kind:  cognitive.Preparation,
				Title: "Prepare resume",
			},
		},
		[]cognitive.Link{
			{
				From:     nodeID,
				To:       rootID,
				Relation: cognitive.PartOf,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	h, err := cognitive.NewHistory(id.UUID{1})
	if err != nil {
		t.Fatal(err)
	}

	appendChange := func(c cognitive.HistoryChange) {
		t.Helper()

		var err error

		h, _, err = h.Prepare(root, h.Sequence(), c)
		if err != nil {
			t.Fatal(err)
		}
	}

	snap := n.Snapshot()

	appendChange(cognitive.HistoryChange{
		Kind:    cognitive.RecordNetwork,
		At:      now,
		Network: &snap,
	})

	appendChange(cognitive.HistoryChange{
		Kind: cognitive.OpenNodeScope,
		At:   now,
		Scope: &cognitive.ScopeChange{
			NodeID: nodeID,
		},
	})

	p := scripted(true)
	d := newDriver(t, p)
	ctx := context.Background()

	if _, err = d.EvaluateNode(
		ctx, root, h, nodeID, now,
	); !errors.Is(err, cognitive.ErrMethodRequired) ||
		p.assessments != 0 {
		t.Fatal(err)
	}

	scope, err := h.CurrentScope(root, nodeID)
	if err != nil {
		t.Fatal(err)
	}

	method := "Adapt my existing resume"

	appendChange(cognitive.HistoryChange{
		Kind: cognitive.RecordNodeMethod,
		At:   now,
		Scope: &cognitive.ScopeChange{
			NodeID:   nodeID,
			Expected: scope.Stamp(),
			Method:   &method,
		},
	})

	p.questions = func(
		_ context.Context,
		r Request,
	) (QuestionResponse, error) {
		return QuestionResponse{
			RequestDigest: r.Digest(),
			Questions: []objective.QuestionSpec{
				{
					Key:       "target_role",
					Criterion: objective.Method,
					Prompt:    "Which role are you adapting the resume for?",
					Reason:    "Check suitability for the intended application",
				},
			},
		}, nil
	}

	originalAssess := p.assess

	p.assess = func(
		ctx context.Context,
		r Request,
	) (AssessmentResponse, error) {
		doc, err := r.Document()

		if err != nil ||
			doc.Scope == nil ||
			doc.Scope.NodeID != nodeID ||
			doc.Node == nil ||
			doc.Node.Title != "Prepare resume" {
			t.Fatal(doc, err)
		}

		m := map[string]string{}

		for _, s := range doc.Statements {
			m[s.Key] = s.Text
		}

		if m[objective.HowFactKey] != method ||
			m[objective.ParentHowFactKey] != "Prepare applications" ||
			m[objective.WhyFactKey] != "Earn income" {
			t.Fatal(m)
		}

		return originalAssess(ctx, r)
	}

	result, err := d.EvaluateNode(
		ctx, root, h, nodeID, now,
	)

	if err != nil ||
		result.NextQuestion == nil ||
		result.ExpectedHistorySequence != h.Sequence() {
		t.Fatal(result, err)
	}

	next, err := h.Apply(root, result.Entry)
	if err != nil {
		t.Fatal(err)
	}

	s, err := next.CurrentScope(root, nodeID)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := s.NextQuestion(); !ok {
		t.Fatal("missing scoped question")
	}

	if _, err = d.EvaluateNode(
		ctx, root, next, nodeID, now,
	); !errors.Is(err, ErrAssistanceNotNeeded) {
		t.Fatal(err)
	}
}

func TestProviderCancellation(t *testing.T) {
	root := rootFixture(
		t,
		"Finish website",
		"Earn money",
		"Build backend",
	)

	p := scripted(true)

	p.assess = func(
		ctx context.Context,
		_ Request,
	) (AssessmentResponse, error) {
		<-ctx.Done()
		return AssessmentResponse{}, ctx.Err()
	}

	d, err := NewDriver(p, 10*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = d.EvaluateRoot(
		context.Background(),
		root,
		now,
	); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err = d.EvaluateRoot(
		ctx, root, now,
	); !errors.Is(err, context.Canceled) ||
		p.assessments != 1 ||
		p.questionCalls != 0 {
		t.Fatal(err)
	}
}
