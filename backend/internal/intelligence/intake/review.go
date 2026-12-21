package intake

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	capture "github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/clarification"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const ReviewVersion = 2

type ReviewedCriticality struct {
	TaskID                string `json:"task_id"`
	EstimatedMinutes      int64  `json:"estimated_minutes"`
	EarliestStartMinutes  int64  `json:"earliest_start_minutes"`
	EarliestFinishMinutes int64  `json:"earliest_finish_minutes"`
	TotalFloatMinutes     int64  `json:"total_float_minutes"`
	Critical              bool   `json:"critical"`
}

type EffortScenario struct {
	Kind                string `json:"kind"`
	WorkMinutes         int64  `json:"work_minutes"`
	CriticalPathMinutes int64  `json:"critical_path_minutes"`
}

type ReviewPlan struct {
	Version       int    `json:"version"`
	ReadOnly      bool   `json:"read_only"`
	CommitAllowed bool   `json:"commit_allowed"`
	Digest        string `json:"digest"`

	Source   Source      `json:"source"`
	TimeZone string      `json:"timezone"`
	Review   ReviewInput `json:"review"`

	EditableOutline ReviewOutline `json:"editable_outline"`

	Proposal proposals.ProposalDocument `json:"proposal"`
	Graph    GraphPreview               `json:"graph"`

	TargetAt *time.Time `json:"target_at,omitempty"`

	KnownWorkMinutes int      `json:"known_work_minutes"`
	MissingEstimates []string `json:"missing_estimates"`
	MissingRanges    []string `json:"missing_ranges"`

	CriticalPathMinutes *int64                `json:"critical_path_minutes,omitempty"`
	Criticality         []ReviewedCriticality `json:"criticality"`

	Scenarios []EffortScenario `json:"scenarios"`
	Notices   []string         `json:"notices"`
}

func PrepareCaptureReview(
	item *capture.CaptureItem,
	zone string,
	input ReviewInput,
	at time.Time,
) (ReviewPlan, error) {
	if item == nil ||
		item.ID().IsZero() ||
		item.Status() != capture.StatusInbox ||
		item.UpdatedAt().UnixMilli() < 1 ||
		at.IsZero() ||
		zone == "" ||
		zone == "Local" ||
		!validReviewText(item.RawText(), MaxCaptureBytes) {
		return ReviewPlan{}, ErrInvalidInput
	}

	loc, err := time.LoadLocation(zone)
	if err != nil {
		return ReviewPlan{}, err
	}

	input, err = NormalizeReviewInput(input)
	if err != nil {
		return ReviewPlan{}, err
	}

	selected, outline, err := resolveReviewOutline(input)
	if err != nil {
		return ReviewPlan{}, err
	}

	sum := sha256.Sum256([]byte(item.RawText()))

	out := ReviewPlan{
		Version:         ReviewVersion,
		ReadOnly:        true,
		CommitAllowed:   false,
		TimeZone:        zone,
		Review:          input,
		EditableOutline: outline,

		Source: Source{
			ID:             item.ID().String(),
			RawText:        item.RawText(),
			Kind:           item.Source(),
			Status:         item.Status(),
			CapturedAt:     item.CapturedAt().UTC(),
			UpdatedAt:      item.UpdatedAt().UTC(),
			RevisionMarker: item.UpdatedAt().UnixMilli(),
			Digest:         hex.EncodeToString(sum[:]),
		},

		MissingEstimates: []string{},
		MissingRanges:    []string{},
		Criticality:      []ReviewedCriticality{},
		Scenarios:        []EffortScenario{},

		Notices: []string{
			"All proposed work remains advisory until explicitly approved.",
			"Confirmed estimates are planning inputs, not measured effort.",
			"Unreviewed suggestions do not participate in approval.",
			"Scenario forecasts are not statistical confidence intervals or completion guarantees.",
			"External waits and competing unscheduled work remain unverified.",
		},
	}

	if input.TargetDate != "" {
		date, err := time.Parse("2006-01-02", input.TargetDate)
		if err != nil ||
			date.Year() < 1 ||
			date.Year() >= 9999 ||
			date.Format("2006-01-02") != input.TargetDate {
			return ReviewPlan{}, fmt.Errorf(
				"%w: target_date must be YYYY-MM-DD",
				ErrInvalidInput,
			)
		}

		target := time.Date(
			date.Year(),
			date.Month(),
			date.Day(),
			0, 0, 0, 0,
			loc,
		).AddDate(0, 0, 1).UTC()

		out.TargetAt = &target
	}

	identity, err := json.Marshal(struct {
		Source   Source
		TimeZone string
		Review   ReviewInput
		Version  int
	}{
		Source:   out.Source,
		TimeZone: zone,
		Review:   input,
		Version:  ReviewVersion,
	})
	if err != nil {
		return ReviewPlan{}, err
	}

	proposalID := localID(string(identity))

	inputFacts, needs, err := prepareReviewFacts(
		out,
		proposalID,
		at,
	)
	if err != nil {
		return ReviewPlan{}, err
	}

	ruleInput, err := rules.NewRuleInput(inputFacts...)
	if err != nil {
		return ReviewPlan{}, err
	}

	generator, err := clarification.NewGenerator(needs)
	if err != nil {
		return ReviewPlan{}, err
	}

	questions, err := generator.Generate(
		ruleInput,
		clarification.Options{IncludeHelpful: true},
	)
	if err != nil {
		return ReviewPlan{}, err
	}

	description := "Scope: " + input.Scope +
		"\nDefinition of done: " + input.Done

	if input.Progress != "" {
		description += "\nCurrent progress: " + input.Progress
	} else {
		out.Notices = append(
			out.Notices,
			"Current progress remains unconfirmed.",
		)
	}

	if input.Constraints != "" {
		description += "\nConstraints: " + input.Constraints
	} else {
		out.Notices = append(
			out.Notices,
			"Additional constraints remain unconfirmed.",
		)
	}

	objective := decomposition.Objective{
		Title:       input.Title,
		Description: description,
	}

	decomposer := decomposition.NewDecomposer()

	var draft decomposition.Draft

	if selected != nil {
		draft, err = decomposer.DecomposeFromTemplate(
			objective,
			selected,
			inputFacts,
		)
	} else {
		draft, err = decomposer.DecomposeFromOutline(
			objective,
			decomposition.Outline{
				FactRequirements: outline.FactRequirements,
				WorkItems:        outline.WorkItems,
			},
			inputFacts,
		)
	}

	if err != nil {
		return ReviewPlan{}, err
	}

	proposal, err := proposals.NewProposal(
		proposals.ProposalParams{
			ID:            proposalID,
			CreatedAt:     at,
			Draft:         draft,
			Clarification: questions,

			SourceRevisions: []proposals.SourceRevision{
				{
					EntityType: "capture_item",
					EntityID:   out.Source.ID,
					Revision:   out.Source.RevisionMarker,
					Fields:     []string{"raw_text", "status"},
				},
			},

			ReasonCodes: []string{
				"capture_reviewed_plan",
			},
		},
	)
	if err != nil {
		return ReviewPlan{}, err
	}

	out.Proposal = proposal.Document()

	if input.Dependencies == nil {
		graphView, err := buildGraph(draft)
		if err != nil {
			return ReviewPlan{}, err
		}

		out.Graph = *graphView
	} else {
		out.Graph = GraphPreview{
			PatternVersion: 0,
			Advisory:       true,
			Dependencies: append(
				[]SuggestedDependency{},
				(*input.Dependencies)...,
			),
			Layers:            [][]string{},
			CriticalPathState: "task_estimates_required",
		}

		reviewGraph, err := buildReviewedGraph(out)
		if err != nil {
			return ReviewPlan{}, err
		}

		analysis, err := reviewGraph.Graph.Analyze(
			graph.AnalysisInput{},
		)
		if err != nil {
			return ReviewPlan{}, err
		}

		for _, layer := range analysis.TopologicalLayers {
			names := make([]string, 0, len(layer))

			for _, key := range layer {
				names = append(names, reviewGraph.Local[key])
			}

			out.Graph.Layers = append(out.Graph.Layers, names)
		}
	}

	if err := populateReviewEffort(&out); err != nil {
		return ReviewPlan{}, err
	}

	out.Digest, err = reviewedPlanDigest(out)
	if err != nil {
		return ReviewPlan{}, err
	}

	return out, nil
}

func prepareReviewFacts(
	plan ReviewPlan,
	proposalID id.UUID,
	at time.Time,
) ([]*facts.Fact, []clarification.FactNeed, error) {
	requirements := make(map[string]bool)

	for _, requirement := range plan.EditableOutline.FactRequirements {
		requirements[requirement.Key] = true
	}

	for key := range plan.Review.Answers {
		if !requirements[key] {
			return nil, nil, fmt.Errorf(
				"%w: unknown answer %q",
				ErrInvalidInput,
				key,
			)
		}
	}

	inputFacts := make([]*facts.Fact, 0)
	needs := make([]clarification.FactNeed, 0)

	for _, requirement := range plan.EditableOutline.FactRequirements {
		answer, exists := plan.Review.Answers[requirement.Key]

		if requirement.ValueType == facts.ValueTypeDate &&
			strings.HasSuffix(requirement.Key, ".target_date") {
			if exists {
				return nil, nil, fmt.Errorf(
					"%w: use target_date instead of answer %q",
					ErrInvalidInput,
					requirement.Key,
				)
			}

			answer = plan.Review.TargetDate
			exists = answer != ""
		}

		if exists {
			value, err := parseReviewFact(
				requirement.ValueType,
				answer,
			)
			if err != nil {
				return nil, nil, fmt.Errorf(
					"invalid answer for %s: %w",
					requirement.Key,
					err,
				)
			}

			evidence, err := facts.NewEvidence(
				facts.EvidenceParams{
					Source:    facts.EvidenceSourceUserInput,
					Reference: "capture_review:" + plan.Source.ID,
					Field:     requirement.Key,
				},
			)
			if err != nil {
				return nil, nil, err
			}

			fact, err := facts.NewFact(
				localID(proposalID.String()+"|fact|"+requirement.Key),
				facts.FactParams{
					Key:       requirement.Key,
					ValueType: requirement.ValueType,
					Status:    facts.FactStatusConfirmed,
					Value:     value,
					Evidence:  []facts.Evidence{evidence},
				},
				at,
			)
			if err != nil {
				return nil, nil, err
			}

			inputFacts = append(inputFacts, fact)
		}

		prompt := requirement.Prompt
		if prompt == "" {
			prompt = "Please clarify " + requirement.Key + "."
		}

		reason := requirement.Description
		if reason == "" {
			reason = "Confirm this input before relying on the plan."
		}

		need := clarification.FactNeed{
			ID:         requirement.Key,
			FactKey:    requirement.Key,
			ValueType:  requirement.ValueType,
			Importance: clarification.ImportanceHelpful,
			Prompt:     prompt,
			Reason:     reason,
		}

		if requirement.RequiredForInstantiation {
			need.Importance = clarification.ImportanceRequired
			need.ScopeID = "intake.review"
			need.ScopeDescription = "Review the selected project outline"
		}

		needs = append(needs, need)
	}

	return inputFacts, needs, nil
}

func populateReviewEffort(plan *ReviewPlan) error {
	known := make(map[string]bool)

	for _, item := range plan.Proposal.Tasks {
		known[item.LocalID] = true

		estimate, err := EstimateForTask(
			plan.Review,
			item.LocalID,
		)
		if err != nil {
			return err
		}

		if estimate == nil {
			plan.MissingEstimates = append(
				plan.MissingEstimates,
				item.LocalID,
			)
			continue
		}

		plan.KnownWorkMinutes += *estimate.LikelyMinutes

		if estimate.MinimumMinutes == nil ||
			estimate.MaximumMinutes == nil {
			plan.MissingRanges = append(
				plan.MissingRanges,
				item.LocalID,
			)
		}
	}

	for key := range plan.Review.TaskMinutes {
		if !known[key] {
			return fmt.Errorf("%w: unknown task %q", ErrInvalidInput, key)
		}
	}

	for key := range plan.Review.TaskEstimates {
		if !known[key] {
			return fmt.Errorf("%w: unknown task %q", ErrInvalidInput, key)
		}
	}

	for key := range plan.Review.TaskLifeAreas {
		if !known[key] {
			return fmt.Errorf("%w: unknown task %q", ErrInvalidInput, key)
		}
	}

	if len(plan.MissingEstimates) != 0 ||
		plan.Graph.CriticalPathState != "task_estimates_required" {
		return nil
	}

	reviewGraph, err := buildReviewedGraph(*plan)
	if err != nil {
		return err
	}

	kinds := []string{"likely"}

	if len(plan.MissingRanges) == 0 {
		kinds = []string{
			"optimistic",
			"likely",
			"pessimistic",
		}
	}

	for _, kind := range kinds {
		durations := make(map[id.UUID]int64)

		var total int64

		for _, item := range plan.Proposal.Tasks {
			minutes, err := scenarioTaskMinutes(
				plan.Review,
				item.LocalID,
				kind,
			)
			if err != nil {
				return err
			}

			durations[reviewGraph.IDs[item.LocalID]] = int64(minutes)
			total += int64(minutes)
		}

		result, err := reviewGraph.Graph.AnalyzeCriticalPath(
			graph.CriticalPathInput{
				Durations: durations,
			},
		)
		if err != nil {
			return err
		}

		plan.Scenarios = append(
			plan.Scenarios,
			EffortScenario{
				Kind:                kind,
				WorkMinutes:         total,
				CriticalPathMinutes: result.ProjectDurationMinutes,
			},
		)

		if kind != "likely" {
			continue
		}

		duration := result.ProjectDurationMinutes
		plan.CriticalPathMinutes = &duration

		for _, item := range result.Tasks {
			plan.Criticality = append(
				plan.Criticality,
				ReviewedCriticality{
					TaskID:                reviewGraph.Local[item.TaskID],
					EstimatedMinutes:      item.DurationMinutes,
					EarliestStartMinutes:  item.EarliestStartMinutes,
					EarliestFinishMinutes: item.EarliestFinishMinutes,
					TotalFloatMinutes:     item.TotalFloatMinutes,
					Critical:              item.Critical,
				},
			)
		}
	}

	plan.Graph.CriticalPathState = "estimated"

	if len(plan.MissingRanges) != 0 {
		plan.Notices = append(
			plan.Notices,
			"Only the likely scenario is available because some tasks lack confirmed three-point estimates.",
		)
	}

	return nil
}

func scenarioTaskMinutes(
	input ReviewInput,
	key string,
	kind string,
) (int, error) {
	estimate, err := EstimateForTask(input, key)
	if err != nil {
		return 0, err
	}

	if estimate == nil {
		return 0, ErrInvalidInput
	}

	switch kind {
	case "likely":
		return *estimate.LikelyMinutes, nil

	case "optimistic":
		if estimate.MinimumMinutes != nil {
			return *estimate.MinimumMinutes, nil
		}

	case "pessimistic":
		if estimate.MaximumMinutes != nil {
			return *estimate.MaximumMinutes, nil
		}
	}

	return 0, ErrInvalidInput
}

func reviewedPlanDigest(plan ReviewPlan) (string, error) {
	plan.Digest = ""
	plan.Proposal.CreatedAt = time.Time{}

	data, err := json.Marshal(plan)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:]), nil
}

type reviewedGraph struct {
	Graph        *graph.Graph
	IDs          map[string]id.UUID
	Local        map[id.UUID]string
	Dependencies []task.TaskDependency
}

func buildReviewedGraph(plan ReviewPlan) (reviewedGraph, error) {
	out := reviewedGraph{
		IDs:          make(map[string]id.UUID),
		Local:        make(map[id.UUID]string),
		Dependencies: []task.TaskDependency{},
	}

	nodes := make([]graph.Node, 0, len(plan.Proposal.Tasks))

	for _, item := range plan.Proposal.Tasks {
		if _, exists := out.IDs[item.LocalID]; exists {
			return reviewedGraph{}, ErrInvalidInput
		}

		key := localID(plan.Proposal.ID + "|task|" + item.LocalID)

		out.IDs[item.LocalID] = key
		out.Local[key] = item.LocalID

		nodes = append(nodes, graph.Node{
			ID:    key,
			State: graph.NodePending,
		})
	}

	for _, edge := range plan.Graph.Dependencies {
		from, fromOK := out.IDs[edge.Predecessor]
		to, toOK := out.IDs[edge.Successor]

		if !fromOK || !toOK {
			return reviewedGraph{}, fmt.Errorf(
				"%w: unknown dependency endpoint %s -> %s",
				ErrInvalidInput,
				edge.Predecessor,
				edge.Successor,
			)
		}

		dependency, err := task.NewTaskDependency(
			from,
			to,
			edge.Type,
			edge.LagMinutes,
		)
		if err != nil {
			return reviewedGraph{}, err
		}

		out.Dependencies = append(
			out.Dependencies,
			*dependency,
		)
	}

	var err error

	out.Graph, err = graph.NewGraph(
		nodes,
		out.Dependencies,
	)
	if err != nil {
		return reviewedGraph{}, err
	}

	return out, nil
}
