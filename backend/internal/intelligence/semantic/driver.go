package semantic

import (
	"context"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Driver struct {
	provider Provider
	timeout  time.Duration
}

func NewDriver(provider Provider, timeout time.Duration) (*Driver, error) {
	if provider == nil || timeout <= 0 || timeout > MaxProviderTimeout {
		return nil, ErrInvalidDriver
	}

	return &Driver{
		provider: provider,
		timeout:  timeout,
	}, nil
}

type RootResult struct {
	Source       objective.JournalStamp
	Entry        objective.JournalEntry
	Assessment   objective.Assessment
	NextQuestion *objective.QuestionCard
}

type NodeResult struct {
	Source                  cognitive.ScopeStamp
	ExpectedHistorySequence int64
	Entry                   cognitive.HistoryEntry
	Assessment              objective.Assessment
	NextQuestion            *objective.QuestionCard
}

// EvaluateRoot prepares a review entry, not a committed journal update.
// The caller must append with Source.Sequence before publishing the result.
func (d *Driver) EvaluateRoot(
	ctx context.Context,
	root objective.JournalState,
	at time.Time,
) (RootResult, error) {
	if err := d.check(ctx, at); err != nil {
		return RootResult{}, err
	}

	stamp, err := root.Stamp()
	if err != nil {
		return RootResult{}, err
	}

	if at.Before(root.UpdatedAt()) {
		return RootResult{}, ErrInvalidRequest
	}

	session, ok := root.Session()
	if !ok {
		return RootResult{}, objective.ErrIncompleteObjective
	}

	if session.Status() != objective.NeedsAssessment {
		return RootResult{}, ErrAssistanceNotNeeded
	}

	input, err := session.Evidence()
	if err != nil {
		return RootResult{}, err
	}

	evidence, err := statements(input)
	if err != nil {
		return RootResult{}, err
	}

	doc := RequestDocument{
		Root:           stamp,
		Statements:     evidence,
		PriorResponses: session.Responses(),
	}

	var result RootResult

	preview := func(
		review objective.Review,
		questions []objective.QuestionSpec,
	) (objective.Assessment, error) {
		next, entry, err := root.Prepare(
			root.Sequence(),
			objective.Change{
				Kind: objective.RecordObjectiveReview,
				At:   at,
				Review: &objective.ReviewChange{
					Policy:    objective.RubricV1,
					Review:    review,
					Questions: questions,
				},
			},
		)
		if err != nil {
			return objective.Assessment{}, err
		}

		s, _ := next.Session()
		a, _ := s.Assessment()

		result = RootResult{
			Source:     stamp,
			Entry:      entry,
			Assessment: a,
		}

		if q, ok := s.NextQuestion(); ok {
			result.NextQuestion = &q
		}

		return a, nil
	}

	if err = d.evaluate(ctx, doc, session.Source(), preview); err != nil {
		return RootResult{}, err
	}

	return result, nil
}

// EvaluateNode requires an explicitly opened scope and a submitted local HOW.
// The source stamp distinguishes otherwise identical local statement keys.
func (d *Driver) EvaluateNode(
	ctx context.Context,
	root objective.JournalState,
	h cognitive.History,
	nodeID id.UUID,
	at time.Time,
) (NodeResult, error) {
	if err := d.check(ctx, at); err != nil {
		return NodeResult{}, err
	}

	scope, err := h.CurrentScope(root, nodeID)
	if err != nil {
		return NodeResult{}, err
	}

	source, err := scope.ReviewSource()
	if err != nil {
		return NodeResult{}, err
	}

	status, ok := scope.Status()
	if !ok {
		return NodeResult{}, cognitive.ErrMethodRequired
	}

	if status != objective.NeedsAssessment {
		return NodeResult{}, ErrAssistanceNotNeeded
	}

	input, err := scope.Evidence()
	if err != nil {
		return NodeResult{}, err
	}

	evidence, err := statements(input)
	if err != nil {
		return NodeResult{}, err
	}

	stamp := scope.Stamp()
	info := scope.Context()

	doc := RequestDocument{
		Root:             stamp.Root,
		Scope:            &stamp,
		HistorySequence:  h.Sequence(),
		Node:             &info.Node,
		Statements:       evidence,
		PriorResponses:   scope.Responses(),
		InheritedAnswers: info.InheritedAnswers,
	}

	var result NodeResult

	preview := func(
		review objective.Review,
		questions []objective.QuestionSpec,
	) (objective.Assessment, error) {
		next, entry, err := h.Prepare(
			root,
			h.Sequence(),
			cognitive.HistoryChange{
				Kind: cognitive.RecordNodeReview,
				At:   at,
				Scope: &cognitive.ScopeChange{
					NodeID:   nodeID,
					Expected: stamp,
					Review: &cognitive.ScopedReview{
						Source:    stamp,
						Review:    review,
						Questions: questions,
					},
				},
			},
		)
		if err != nil {
			return objective.Assessment{}, err
		}

		s, err := next.CurrentScope(root, nodeID)
		if err != nil {
			return objective.Assessment{}, err
		}

		a, _ := s.Assessment()

		result = NodeResult{
			Source:                  stamp,
			ExpectedHistorySequence: h.Sequence(),
			Entry:                   entry,
			Assessment:              a,
		}

		if q, ok := s.NextQuestion(); ok {
			result.NextQuestion = &q
		}

		return a, nil
	}

	if err = d.evaluate(ctx, doc, source, preview); err != nil {
		return NodeResult{}, err
	}

	return result, nil
}

func (d *Driver) check(ctx context.Context, at time.Time) error {
	if d == nil || d.provider == nil || ctx == nil || at.IsZero() {
		return ErrInvalidDriver
	}

	return ctx.Err()
}

type reviewPreview func(
	objective.Review,
	[]objective.QuestionSpec,
) (objective.Assessment, error)

func (d *Driver) evaluate(
	ctx context.Context,
	doc RequestDocument,
	source objective.SourceStamp,
	preview reviewPreview,
) error {
	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	doc.Stage = AssessStage

	req, err := newRequest(doc)
	if err != nil {
		return err
	}

	if err = ctx.Err(); err != nil {
		return err
	}

	response, err := d.provider.Assess(ctx, req)

	if e := ctx.Err(); e != nil {
		return e
	}

	if err != nil {
		return ErrProviderFailure
	}

	if response.RequestDigest != req.Digest() ||
		len(response.Findings) > len(objective.Rubric()) {
		return ErrInvalidResponse
	}

	review := objective.Review{
		Source:   source,
		Findings: append([]objective.Finding(nil), response.Findings...),
	}

	assessment, err := preview(review, nil)
	if err != nil {
		return err
	}

	// Go owns the gate. Unknown coverage does not authorize questioning;
	// the dormant and clarification states come from the existing rubric.
	if assessment.Decision != objective.Clarify ||
		len(doc.PriorResponses) >= objective.MaxClarificationResponses {
		return ctx.Err()
	}

	doc.Stage = QuestionStage
	doc.Assessment = &assessment

	req, err = newRequest(doc)
	if err != nil {
		return err
	}

	if err = ctx.Err(); err != nil {
		return err
	}

	questions, err := d.provider.Questions(ctx, req)

	if e := ctx.Err(); e != nil {
		return e
	}

	if err != nil {
		return ErrProviderFailure
	}

	if questions.RequestDigest != req.Digest() ||
		len(questions.Questions) > objective.MaxClarificationResponses {
		return ErrInvalidResponse
	}

	_, err = preview(review, questions.Questions)
	if err != nil {
		return err
	}

	return ctx.Err()
}
