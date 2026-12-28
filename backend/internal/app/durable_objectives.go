package app

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	draftsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrObjectiveNotEligible = errors.New("objective has no eligible manual change or deadline action")
	ErrObjectivePrivate     = errors.New("sharing of objective task changes or deadline is not enabled")
)

type ObjectiveIntake struct {
	Evaluation       semantic.EvaluationInputV2 `json:"evaluation"`
	LifeAreaID       string                     `json:"life_area_id,omitempty"`
	Deadline         *taskdomain.Deadline       `json:"deadline,omitempty"`
	ShareTaskChanges bool                       `json:"share_task_changes"`
	ShareDeadline    bool                       `json:"share_deadline"`
	// Internal local tracking, never sent to providers.
	ManualEvent     string `json:"manual_event,omitempty"`
	FactsDigest     string `json:"facts_digest,omitempty"`
	SharedTaskFacts string `json:"shared_task_facts,omitempty"`
}

type DurableObjectiveService struct {
	repo        *draftsqlite.Repository
	credentials AIProviderCredentialReader
	now         func() time.Time
	factory     func(draftsqlite.FreeAllocation, []byte) (semantic.EvaluationProviderV2, func() error, error)
}

func (a *Application) SetDurableObjectives(repo *draftsqlite.Repository) error {
	if a == nil || repo == nil || a.durableObjectives != nil {
		return ErrAIProviderRuntimeUnavailable
	}
	a.durableObjectives = &DurableObjectiveService{repo: repo, credentials: a.aiProviderCredentials, now: time.Now, factory: durableProvider}
	return nil
}

func (a *Application) DurableObjectives() (*DurableObjectiveService, error) {
	if a == nil || a.durableObjectives == nil {
		return nil, ErrAIProviderRuntimeUnavailable
	}
	return a.durableObjectives, nil
}

func durableProvider(g draftsqlite.FreeAllocation, key []byte) (semantic.EvaluationProviderV2, func() error, error) {
	generator, err := semantic.NewRegisteredOpenAICompatibleGenerator(semantic.ProviderID(g.Provider), g.Model, key)
	if err != nil {
		return nil, nil, err
	}
	p, err := semantic.NewJSONEvaluationProviderV2(generator)
	if err != nil {
		_ = generator.Close()
		return nil, nil, err
	}
	return p, generator.Close, nil
}

func (a *Application) RecoverExpiredAI(ctx context.Context) error {
	s, err := a.DurableObjectives()
	if err != nil {
		return err
	}
	_, err = s.repo.RecoverExpired(ctx, s.now())
	return err
}

func cloneIntake(i ObjectiveIntake) (ObjectiveIntake, error) {
	raw, err := json.Marshal(i)
	if err != nil {
		return ObjectiveIntake{}, err
	}
	var result ObjectiveIntake
	err = json.Unmarshal(raw, &result)
	return result, err
}

func normalizeIntake(i ObjectiveIntake, zone string) (ObjectiveIntake, error) {
	i, err := cloneIntake(i)
	if err != nil {
		return i, err
	}
	i.Evaluation.TaskTitle = strings.TrimSpace(i.Evaluation.TaskTitle)
	i.Evaluation.Context.Text = strings.TrimSpace(i.Evaluation.Context.Text)
	i.Evaluation.How.Text = strings.TrimSpace(i.Evaluation.How.Text)
	for n := range i.Evaluation.Goals {
		g := &i.Evaluation.Goals[n]
		g.Title = strings.TrimSpace(g.Title)
		g.Outcome = strings.TrimSpace(g.Outcome)
		for k := range g.SuccessCriteria {
			g.SuccessCriteria[k] = strings.TrimSpace(g.SuccessCriteria[k])
		}
		if len(g.SuccessCriteria) == 0 {
			g.SuccessCriteria = nil
		}
	}
	for n := range i.Evaluation.Constraints {
		i.Evaluation.Constraints[n].Value = strings.TrimSpace(i.Evaluation.Constraints[n].Value)
	}
	for n := range i.Evaluation.PriorResponses {
		p := &i.Evaluation.PriorResponses[n]
		p.Prompt = strings.TrimSpace(p.Prompt)
		p.Answer = strings.TrimSpace(p.Answer)
	}
	if len(i.Evaluation.Goals) == 0 {
		i.Evaluation.Goals = nil
	}
	if len(i.Evaluation.Constraints) == 0 {
		i.Evaluation.Constraints = nil
	}
	if len(i.Evaluation.PriorResponses) == 0 {
		i.Evaluation.PriorResponses = nil
	}
	if i.Evaluation.TimeZone != nil && i.Evaluation.TimeZone.Confirmed && i.Evaluation.TimeZone.IANA != zone {
		return i, drafts.ErrInvalid
	}
	if _, err := time.LoadLocation(zone); err != nil || zone == "Local" {
		return i, drafts.ErrInvalid
	}
	if err := i.Deadline.Validate(); err != nil {
		return i, err
	}
	if i.LifeAreaID != "" {
		if _, err := id.Parse(i.LifeAreaID); err != nil {
			return i, err
		}
	}
	if len(i.Evaluation.Goals) > 0 && i.LifeAreaID == "" {
		return i, errors.New("life area required for objective goals")
	}
	_, err = objectiveRequest(i, false)
	return i, err
}

func objectiveRequest(i ObjectiveIntake, deadlineOnly bool) (semantic.EvaluationRequestV2, error) {
	input, err := cloneIntake(i)
	if err != nil {
		return semantic.EvaluationRequestV2{}, err
	}
	v := input.Evaluation
	if i.ShareTaskChanges && i.SharedTaskFacts != "" {
		v.PriorResponses = append(v.PriorResponses, semantic.EvaluationPriorResponseInputV2{
			Prompt: "Current manually edited objective work", Answer: i.SharedTaskFacts, ShareWithProvider: true,
		})
	}
	if i.ShareDeadline && i.Deadline != nil {
		raw, err := json.Marshal(i.Deadline)
		if err != nil {
			return semantic.EvaluationRequestV2{}, err
		}
		prompt := "Confirmed objective deadline"
		if deadlineOnly {
			prompt = "User explicitly requests a deadline feasibility suggestion"
		}
		v.PriorResponses = append(v.PriorResponses, semantic.EvaluationPriorResponseInputV2{
			Prompt: prompt, Answer: string(raw), ShareWithProvider: true,
		})
	}
	return semantic.NewEvaluationRequestV2(v)
}

func readIntake(a drafts.Aggregate) (ObjectiveIntake, error) {
	var i ObjectiveIntake
	r := a.Revisions[len(a.Revisions)-1]
	if err := json.Unmarshal([]byte(r.InputJSON), &i); err != nil {
		return i, err
	}
	return normalizeIntake(i, a.Draft.Timezone)
}

func (s *DurableObjectiveService) Create(ctx context.Context, i ObjectiveIntake, zone, actor string) (drafts.Aggregate, error) {
	i.ManualEvent = ""
	i.FactsDigest = ""
	i.SharedTaskFacts = ""
	i, err := normalizeIntake(i, zone)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	raw, err := json.Marshal(i)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	at := s.now()
	draftID, err := id.NewUUIDv7At(at)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	return s.repo.Create(ctx, drafts.CreateCommand{ID: draftID, Timezone: zone, Actor: actor, InputJSON: string(raw), At: at})
}

func (s *DurableObjectiveService) Load(ctx context.Context, draftID id.UUID) (drafts.Aggregate, error) {
	return s.repo.Load(ctx, draftID)
}
func (s *DurableObjectiveService) List(ctx context.Context) ([]id.UUID, error) {
	return s.repo.ListObjectives(ctx)
}
func (s *DurableObjectiveService) Reject(ctx context.Context, draftID id.UUID, revision int64, actor, reason string) (drafts.Aggregate, error) {
	return s.repo.Reject(ctx, drafts.ResolveCommand{ID: draftID, ExpectedRevision: revision, Actor: actor, Reason: reason, At: s.now()})
}

func (s *DurableObjectiveService) Edit(ctx context.Context, draftID id.UUID, revision int64, actor string, i ObjectiveIntake) (drafts.Aggregate, error) {
	a, err := s.repo.Load(ctx, draftID)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	if a.Draft.CurrentRevision != revision {
		return drafts.Aggregate{}, drafts.ErrStale
	}
	previous, err := readIntake(a)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	i.ManualEvent = previous.ManualEvent
	i.FactsDigest = previous.FactsDigest
	i.SharedTaskFacts = previous.SharedTaskFacts
	if !i.ShareTaskChanges {
		i.SharedTaskFacts = ""
	}
	// After approval the canonical deadline, not a draft text edit, controls
	// the deadline action. Other intake edits remain local proposals.
	if a.Approval != nil {
		i.Deadline = previous.Deadline
	}
	i, err = normalizeIntake(i, a.Draft.Timezone)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	raw, err := json.Marshal(i)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	return s.repo.AppendManualInput(ctx, drafts.EditCommand{
		ID: draftID, ExpectedRevision: revision, Kind: drafts.ManualChange, Actor: actor,
		InputJSON: string(raw), At: s.now(),
	})
}

func deadlineFromFact(f draftsqlite.TaskFact) *taskdomain.Deadline {
	if f.DeadlineKind == "" {
		return nil
	}
	d := &taskdomain.Deadline{Kind: taskdomain.DeadlineKind(f.DeadlineKind)}
	if f.DueAt >= 0 {
		v := time.UnixMilli(f.DueAt).UTC()
		d.DueAt = &v
	} else if f.DueDate != "" {
		v := f.DueDate
		d.DueDate = &v
	}
	if f.FlexibleUntil >= 0 {
		v := time.UnixMilli(f.FlexibleUntil).UTC()
		d.FlexibleUntil = &v
	}
	return d
}

type sharedTaskFact struct {
	Alias    string               `json:"alias"`
	Title    string               `json:"title"`
	Status   string               `json:"status"`
	Estimate int64                `json:"estimate_minutes"`
	Priority int                  `json:"priority"`
	Deadline *taskdomain.Deadline `json:"deadline,omitempty"`
}

func sharedFacts(facts []draftsqlite.TaskFact, shareDeadline bool) (string, error) {
	values := make([]sharedTaskFact, 0, len(facts))
	for idx, f := range facts {
		v := sharedTaskFact{Alias: fmt.Sprintf("work_%02d", idx+1), Title: f.Title, Status: f.Status, Estimate: f.Estimate, Priority: f.Priority}
		if shareDeadline {
			v.Deadline = deadlineFromFact(f)
		}
		values = append(values, v)
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return "", err
	}
	if len(raw) > semantic.MaxEvaluationV2TextBytes {
		return "", drafts.ErrInvalid
	}
	return string(raw), nil
}

func digestString(d drafts.Digest) string { return hex.EncodeToString(d[:]) }

// RefreshManualChanges is a local-only detector. It requires an atomic
// manual-origin event, then compares its actual current task facts to the
// approved/previous snapshot. Time-derived status alone cannot trigger it.
func (s *DurableObjectiveService) RefreshManualChanges(ctx context.Context, draftID id.UUID) (drafts.Aggregate, error) {
	a, err := s.repo.Load(ctx, draftID)
	if err != nil {
		return a, err
	}
	if a.Draft.Status != drafts.Approved {
		return a, nil
	}
	i, err := readIntake(a)
	if err != nil {
		return a, err
	}
	state, err := s.repo.ApprovedState(ctx, a)
	if err != nil {
		return a, err
	}
	if state.Root.Status == "completed" || state.Root.Status == "cancelled" {
		return a, ErrObjectiveNotEligible
	}
	if state.ManualEvent == "" || state.ManualEvent == i.ManualEvent {
		return a, nil
	}
	fingerprint, err := draftsqlite.FactsDigest(state.Tasks)
	if err != nil {
		return a, err
	}
	last := i.FactsDigest
	if last == "" {
		last = state.Baseline
	}
	if digestString(fingerprint) == last {
		return a, nil
	}
	// Never send unapproved task details. The user must opt into the
	// narrowly scoped, ID-free task fact projection.
	if !i.ShareTaskChanges {
		return a, ErrObjectivePrivate
	}
	i.FactsDigest = digestString(fingerprint)
	i.ManualEvent = state.ManualEvent
	i.SharedTaskFacts, err = sharedFacts(state.Tasks, i.ShareDeadline)
	if err != nil {
		return a, err
	}
	i.Deadline = deadlineFromFact(state.Root)
	raw, err := json.Marshal(i)
	if err != nil {
		return a, err
	}
	return s.repo.AppendManualInput(ctx, drafts.EditCommand{
		ID: draftID, ExpectedRevision: a.Draft.CurrentRevision, Kind: drafts.ManualChange,
		Actor: "user", Summary: "Detected explicitly recorded manual task edits",
		InputJSON: string(raw), At: s.now(),
	})
}

type ObjectiveEligibility struct {
	Revision           int64         `json:"revision"`
	ManualReassessment bool          `json:"manual_reassessment"`
	DeadlineSuggestion bool          `json:"deadline_suggestion"`
	DeadlineKey        drafts.Digest `json:"deadline_key"`
}

func deadlineApproaching(d *taskdomain.Deadline, zone string, now time.Time) bool {
	if d == nil {
		return false
	}
	var target time.Time
	if d.DueAt != nil {
		target = *d.DueAt
	} else if d.DueDate != nil {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			return false
		}
		day, err := time.ParseInLocation("2006-01-02", *d.DueDate, loc)
		if err != nil {
			return false
		}
		target = day.AddDate(0, 0, 1)
	} else {
		return false
	}
	// A 24-hour approaching window; expired deadlines remain eligible.
	return !target.After(now.Add(24 * time.Hour))
}

func (s *DurableObjectiveService) Eligibility(ctx context.Context, draftID id.UUID) (ObjectiveEligibility, error) {
	a, err := s.RefreshManualChanges(ctx, draftID)
	if errors.Is(err, ErrObjectivePrivate) || errors.Is(err, ErrObjectiveNotEligible) {
		if errors.Is(err, ErrObjectiveNotEligible) {
			return ObjectiveEligibility{Revision: a.Draft.CurrentRevision}, nil
		}
		a, err = s.repo.Load(ctx, draftID)
	}
	if err != nil {
		return ObjectiveEligibility{}, err
	}
	out := ObjectiveEligibility{Revision: a.Draft.CurrentRevision}
	if a.Draft.Status == drafts.Rejected {
		return out, nil
	}
	i, err := readIntake(a)
	if err != nil {
		return out, err
	}
	deadline := i.Deadline
	if a.Approval != nil {
		state, err := s.repo.ApprovedState(ctx, a)
		if err != nil {
			return out, err
		}
		if state.Root.Status == "completed" || state.Root.Status == "cancelled" {
			return out, nil
		}
		deadline = deadlineFromFact(state.Root)
	}
	request, err := objectiveRequest(i, false)
	if err != nil {
		return out, err
	}
	last, exists, err := s.repo.LatestDispatchedDigest(ctx, draftID)
	if err != nil {
		return out, err
	}
	// A deadline suggestion does not erase an unprocessed preceding manual
	// input revision. Look back to its most recent input-origin revision.
	for n := len(a.Revisions) - 1; n >= 0; n-- {
		kind := a.Revisions[n].Kind
		if kind == drafts.ManualChange || kind == drafts.InputEdited {
			out.ManualReassessment = !exists || last != drafts.Digest(request.Digest())
			break
		}
		if kind == drafts.Created || kind == drafts.InitialAIEvaluated || kind == drafts.DailyAIUpdated || kind == drafts.CombinedUpdate {
			break
		}
	}
	if i.ShareDeadline && deadlineApproaching(deadline, a.Draft.Timezone, s.now()) {
		raw, err := json.Marshal(deadline)
		if err != nil {
			return out, err
		}
		out.DeadlineKey = drafts.HashJSON("deadline-v1:" + string(raw))
		done, err := s.repo.TriggerSucceeded(ctx, draftID, out.DeadlineKey)
		if err != nil {
			return out, err
		}
		out.DeadlineSuggestion = !done
	}
	return out, nil
}

type DurableEvaluationCommand struct {
	DraftID               id.UUID
	ExpectedRevision      int64
	ExpectedRequestDigest string
	Kind                  string
	Actor                 string
	Grants                []draftsqlite.FreeAllocation
}

func (s *DurableObjectiveService) Evaluate(ctx context.Context, c DurableEvaluationCommand) (drafts.Aggregate, error) {
	if s == nil || s.repo == nil || s.credentials == nil || s.factory == nil {
		return drafts.Aggregate{}, ErrAIProviderRuntimeUnavailable
	}
	if c.Kind != "initial_evaluation" && c.Kind != "manual_change" && c.Kind != "deadline_suggestion" {
		return drafts.Aggregate{}, drafts.ErrInvalid
	}
	a, err := s.repo.Load(ctx, c.DraftID)
	if err != nil {
		return a, err
	}
	if a.Draft.CurrentRevision != c.ExpectedRevision {
		return a, drafts.ErrStale
	}
	i, err := readIntake(a)
	if err != nil {
		return a, err
	}
	kind, trigger := draftsqlite.InitialEvaluation, "creation"
	var triggerDigest *drafts.Digest
	if c.Kind != "initial_evaluation" {
		eligible, err := s.Eligibility(ctx, c.DraftID)
		if err != nil {
			return a, err
		}
		if eligible.Revision != c.ExpectedRevision {
			return a, drafts.ErrStale
		}
		kind, trigger = draftsqlite.DailyUpdate, c.Kind
		if c.Kind == "manual_change" {
			if !eligible.ManualReassessment {
				return a, ErrObjectiveNotEligible
			}
		} else {
			if !eligible.DeadlineSuggestion {
				return a, ErrObjectiveNotEligible
			}
			key := eligible.DeadlineKey
			triggerDigest = &key
			if a.Approval != nil {
				state, err := s.repo.ApprovedState(ctx, a)
				if err != nil {
					return a, err
				}
				i.Deadline = deadlineFromFact(state.Root)
			}
			if !deadlineApproaching(i.Deadline, a.Draft.Timezone, s.now()) {
				return a, ErrObjectiveNotEligible
			}
			raw, err := json.Marshal(i.Deadline)
			if err != nil {
				return a, err
			}
			if drafts.HashJSON("deadline-v1:"+string(raw)) != *triggerDigest {
				return a, drafts.ErrStale
			}
		}
	}
	request, err := objectiveRequest(i, c.Kind == "deadline_suggestion")
	if err != nil {
		return a, err
	}
	if c.ExpectedRequestDigest != "" &&
		c.ExpectedRequestDigest != request.DigestHex() {

		return a, drafts.ErrStale
	}

	inputRaw, err := json.Marshal(i)
	if err != nil {
		return a, err
	}
	if trigger == "manual_change" {
		d := drafts.HashJSON("manual-v1:" + request.DigestHex())
		triggerDigest = &d
	}
	grants, err := s.eligibleGrants(ctx, c.Grants, kind)
	if err != nil {
		return a, err
	}
	if len(grants) == 0 {
		return a, draftsqlite.ErrFreeAllocation
	}
	operationID, err := id.NewUUIDv7At(s.now())
	if err != nil {
		return a, err
	}
	for index, g := range grants {
		reservation := draftsqlite.ReserveCommand{
			OperationID: operationID, DraftID: c.DraftID, ExpectedRevision: c.ExpectedRevision,
			Kind: kind, Trigger: trigger, Actor: c.Actor, IdempotencyKey: operationID.String(),
			RequestDigest: drafts.Digest(request.Digest()), TriggerDigest: triggerDigest,
			RequestedProvider: "auto", Provider: g.Provider, Model: g.Model, At: s.now(), Grant: &g,
			GroqUnavailable: kind == draftsqlite.InitialEvaluation && g.Provider != "groq",
		}
		ticket, err := s.repo.ReserveRequest(ctx, reservation)
		if errors.Is(err, draftsqlite.ErrFreeAllocation) {
			continue
		}
		if err != nil {
			return a, err
		}
		safe, err := s.executeTicket(ctx, ticket, g, request, string(inputRaw), kind == draftsqlite.InitialEvaluation && g.Provider == "groq")
		if err == nil {
			return s.repo.Load(ctx, c.DraftID)
		}
		if !safe {
			return a, err
		}
		// Only the first known-safe Groq failure may reach this loop.
		for _, fallback := range grants[index+1:] {
			if fallback.Provider == "groq" {
				continue
			}
			next, allocateErr := s.repo.ReserveFreeFallback(ctx, operationID, fallback.Provider, fallback.Model, s.now(), fallback)
			if errors.Is(allocateErr, draftsqlite.ErrFreeAllocation) {
				continue
			}
			if allocateErr != nil {
				return a, allocateErr
			}
			_, finishErr := s.executeTicket(ctx, next, fallback, request, string(inputRaw), false)
			if finishErr != nil {
				return a, finishErr
			}
			return s.repo.Load(ctx, c.DraftID)
		}
		settle, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		closeErr := s.repo.CloseWithoutFallback(settle, operationID, s.now())
		cancel()
		return a, errors.Join(err, closeErr)
	}
	return a, draftsqlite.ErrFreeAllocation
}

func (s *DurableObjectiveService) eligibleGrants(
	ctx context.Context,
	grants []draftsqlite.FreeAllocation,
	kind string,
) ([]draftsqlite.FreeAllocation, error) {
	stored, err := s.credentials.FallbackOrder(ctx)
	if err != nil {
		return nil, err
	}

	order, err := normalizeAIProviderOrder(
		stored,
		AIProviderAuto,
	)
	if err != nil {
		return nil, err
	}

	providers := make([]AIProviderChoice, 0, len(order))

	if kind == draftsqlite.InitialEvaluation {
		for _, provider := range order {
			if provider == AIProviderGroq {
				providers = append(providers, provider)
				break
			}
		}
	}

	for _, provider := range order {
		if provider != AIProviderGroq {
			providers = append(providers, provider)
		}
	}

	now := s.now()

	result := make(
		[]draftsqlite.FreeAllocation,
		0,
		len(providers),
	)

	for _, provider := range providers {
		name := string(provider)

		for _, grant := range grants {
			if !grant.Valid(name, grant.Model, now) {
				continue
			}

			has, err := s.credentials.Has(ctx, name)
			if err != nil {
				return nil, err
			}

			if has {
				result = append(result, grant)
			}

			break
		}
	}

	return result, nil
}

func (s *DurableObjectiveService) executeTicket(ctx context.Context, ticket draftsqlite.AttemptTicket, g draftsqlite.FreeAllocation,
	request semantic.EvaluationRequestV2, inputJSON string, allowFallback bool) (bool, error) {
	release := func(cause error) (bool, error) {
		settle, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return false, errors.Join(cause, s.repo.ReleaseUnsent(settle, ticket, s.now()))
	}
	key, err := s.credentials.Load(ctx, g.Provider)
	if err != nil {
		return release(err)
	}
	p, closeProvider, err := s.factory(g, key)
	clear(key)
	if err != nil {
		return release(err)
	}
	if closeProvider != nil {
		defer closeProvider()
	}
	if p == nil {
		return release(ErrAIProviderRuntimeUnavailable)
	}
	if err := s.repo.MarkFreeDispatched(ctx, ticket, g, s.now()); err != nil {
		return release(err)
	}
	attemptCtx, cancel := context.WithTimeout(ctx, aiProviderEvaluationTimeout)
	response, providerErr := p.Evaluate(attemptCtx, request)
	if e := attemptCtx.Err(); e != nil {
		providerErr = e
	}
	cancel()
	result := draftsqlite.Completion{At: s.now(), Outcome: "evaluation_failed"}
	if providerErr == nil {
		doc := durableProposalDocument(response)
		raw, err := json.Marshal(doc)
		if err == nil {
			_, err = semantic.DecodeEvaluationV2(request, raw)
		}
		if err == nil {
			result.Outcome = "success"
			result.ProposalJSON = string(raw)
			result.RequestDigest = drafts.Digest(response.RequestDigest)
			result.ResultInputJSON = inputJSON
		} else {
			providerErr = err
		}
	}
	if providerErr != nil {
		var pe semantic.ProviderError
		switch {
		case errors.Is(providerErr, context.Canceled) || errors.Is(providerErr, context.DeadlineExceeded):
			result.Outcome = "timeout_or_uncertain"
		case errors.As(providerErr, &pe):
			result.Outcome = string(pe.Kind)
			result.HTTPStatus = pe.StatusCode
			result.FallbackSafe = allowFallback && pe.FallbackSafe
		default:
			result.Outcome = safeAIObjectiveEvaluationV2ProviderOutcome(providerErr)
			if result.Outcome == "" || result.Outcome == "failed" {
				result.Outcome = "evaluation_failed"
			}
		}
	}
	settle, finishCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer finishCancel()
	if err := s.repo.FinishRequest(settle, ticket, result); err != nil {
		return false, err
	}
	if providerErr != nil {
		return result.FallbackSafe, fmt.Errorf("AI evaluation %s", result.Outcome)
	}
	return false, nil
}

func durableSlice[T any](values []T) []T { return append(make([]T, 0, len(values)), values...) }

// DecodeEvaluationV2 keeps nil for empty slices in its domain representation.
// The provider envelope requires actual JSON arrays, never null.
func durableProposalDocument(response semantic.EvaluationResponseV2) semantic.EvaluationResponseDocumentV2 {
	doc := semantic.EvaluationResponseDocumentV2{
		Version: semantic.EvaluationProtocolVersionV2, RequestDigest: hex.EncodeToString(response.RequestDigest[:]),
		Findings: durableSlice(response.Findings), GoalAssessments: durableSlice(response.GoalAssessments),
		Questions: durableSlice(response.Questions), Plan: response.Plan,
	}
	for k := range doc.GoalAssessments {
		doc.GoalAssessments[k].EvidenceRefs = durableSlice(doc.GoalAssessments[k].EvidenceRefs)
	}
	for k := range doc.Questions {
		doc.Questions[k].Suggestions = durableSlice(doc.Questions[k].Suggestions)
	}
	doc.Plan.Assumptions = durableSlice(doc.Plan.Assumptions)
	doc.Plan.Risks = durableSlice(doc.Plan.Risks)
	doc.Plan.Actions = durableSlice(doc.Plan.Actions)
	doc.Plan.Routes = durableSlice(doc.Plan.Routes)
	for k := range doc.Plan.Actions {
		v := &doc.Plan.Actions[k]
		v.GoalRefs = durableSlice(v.GoalRefs)
		v.After = durableSlice(v.After)
		v.ExternalWaits = durableSlice(v.ExternalWaits)
	}
	for k := range doc.Plan.Routes {
		doc.Plan.Routes[k].ActionIDs = durableSlice(doc.Plan.Routes[k].ActionIDs)
	}
	return doc
}
