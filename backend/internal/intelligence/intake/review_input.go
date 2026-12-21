package intake

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/parsing"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	maxReviewedWorkItems = 256
	maxReviewedEdges     = 1024
	maxReviewedMinutes   = 525600
)

type ReviewOutline struct {
	FactRequirements []templates.FactRequirement  `json:"fact_requirements"`
	WorkItems        []templates.WorkItemTemplate `json:"work_items"`
}

type EstimateRange struct {
	OptimisticMinutes  int `json:"optimistic_minutes"`
	LikelyMinutes      int `json:"likely_minutes"`
	PessimisticMinutes int `json:"pessimistic_minutes"`
}

func (r EstimateRange) IsValid() bool {
	return r.OptimisticMinutes > 0 &&
		r.OptimisticMinutes <= r.LikelyMinutes &&
		r.LikelyMinutes <= r.PessimisticMinutes &&
		r.PessimisticMinutes <= maxReviewedMinutes
}

type ReviewInput struct {
	Title       string `json:"title"`
	PlaybookID  string `json:"playbook_id"`
	Scope       string `json:"scope"`
	Done        string `json:"done"`
	Progress    string `json:"progress,omitempty"`
	Constraints string `json:"constraints,omitempty"`
	TargetDate  string `json:"target_date,omitempty"`

	Answers map[string]string `json:"answers"`

	// A custom outline or an edited copy of a built-in playbook.
	Outline *ReviewOutline `json:"outline,omitempty"`

	// Nil retains the original built-in dependency pattern.
	// An explicit empty slice confirms an independent task graph.
	Dependencies *[]SuggestedDependency `json:"dependencies,omitempty"`

	// Legacy likely-only estimates remain supported.
	TaskMinutes map[string]int `json:"task_minutes"`

	// Full estimates take the place of likely-only estimates
	// for the corresponding task.
	TaskEstimates map[string]EstimateRange `json:"task_estimates,omitempty"`

	// User-confirmed canonical life-area assignments.
	TaskLifeAreas map[string]string `json:"task_life_areas,omitempty"`

	MaxFocusMinutes     int `json:"max_focus_minutes"`
	BufferBeforeMinutes int `json:"buffer_before_minutes"`
	BreakAfterMinutes   int `json:"break_after_minutes"`
}

func validReviewText(value string, maxBytes int) bool {
	return utf8.ValidString(value) &&
		!strings.ContainsRune(value, 0) &&
		len(value) <= maxBytes
}

func NormalizeReviewInput(input ReviewInput) (ReviewInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.PlaybookID = strings.TrimSpace(input.PlaybookID)
	input.Scope = strings.TrimSpace(input.Scope)
	input.Done = strings.TrimSpace(input.Done)
	input.Progress = strings.TrimSpace(input.Progress)
	input.Constraints = strings.TrimSpace(input.Constraints)
	input.TargetDate = strings.TrimSpace(input.TargetDate)

	if input.Title == "" ||
		input.PlaybookID == "" ||
		input.Scope == "" ||
		input.Done == "" ||
		len([]rune(input.Title)) > 200 {
		return ReviewInput{}, fmt.Errorf(
			"%w: title, playbook, scope and definition of done are required",
			ErrInvalidInput,
		)
	}

	for _, value := range []string{
		input.Title,
		input.PlaybookID,
		input.Scope,
		input.Done,
		input.Progress,
		input.Constraints,
		input.TargetDate,
	} {
		if !validReviewText(value, 8000) {
			return ReviewInput{}, ErrInvalidInput
		}
	}

	if len(input.Answers) > maxReviewedWorkItems ||
		len(input.TaskMinutes) > maxReviewedWorkItems ||
		len(input.TaskEstimates) > maxReviewedWorkItems ||
		len(input.TaskLifeAreas) > maxReviewedWorkItems {
		return ReviewInput{}, ErrInvalidInput
	}

	answers := make(map[string]string, len(input.Answers))

	for key, value := range input.Answers {
		value = strings.TrimSpace(value)

		if key == "" ||
			value == "" ||
			!validReviewText(key, 128) ||
			!validReviewText(value, 4000) {
			return ReviewInput{}, ErrInvalidInput
		}

		answers[key] = value
	}

	minutes := make(map[string]int, len(input.TaskMinutes))

	for key, value := range input.TaskMinutes {
		if key == "" || value < 1 || value > maxReviewedMinutes {
			return ReviewInput{}, fmt.Errorf(
				"%w: invalid task duration for %q",
				ErrInvalidInput,
				key,
			)
		}

		minutes[key] = value
	}

	var ranges map[string]EstimateRange

	if len(input.TaskEstimates) > 0 {
		ranges = make(
			map[string]EstimateRange,
			len(input.TaskEstimates),
		)
	}

	for key, value := range input.TaskEstimates {
		if key == "" || !value.IsValid() {
			return ReviewInput{}, fmt.Errorf(
				"%w: invalid duration range for %q",
				ErrInvalidInput,
				key,
			)
		}

		if _, exists := minutes[key]; exists {
			return ReviewInput{}, fmt.Errorf(
				"%w: task %q has both a likely-only and a range estimate",
				ErrInvalidInput,
				key,
			)
		}

		ranges[key] = value
	}

	var areas map[string]string

	if len(input.TaskLifeAreas) > 0 {
		areas = make(map[string]string, len(input.TaskLifeAreas))
	}

	for key, value := range input.TaskLifeAreas {
		area, err := id.Parse(strings.TrimSpace(value))
		if key == "" || err != nil || area.IsZero() {
			return ReviewInput{}, fmt.Errorf(
				"%w: invalid life area for task %q",
				ErrInvalidInput,
				key,
			)
		}

		areas[key] = area.String()
	}

	for _, value := range []int{
		input.MaxFocusMinutes,
		input.BufferBeforeMinutes,
		input.BreakAfterMinutes,
	} {
		if value < 0 || value > 1440 {
			return ReviewInput{}, ErrInvalidInput
		}
	}

	if input.PlaybookID == "custom" && input.Outline == nil {
		return ReviewInput{}, fmt.Errorf(
			"%w: custom projects require an outline",
			ErrInvalidInput,
		)
	}

	if input.Outline != nil {
		outline, err := normalizeReviewOutline(*input.Outline)
		if err != nil {
			return ReviewInput{}, err
		}

		input.Outline = &outline

		if input.Dependencies == nil {
			return ReviewInput{}, fmt.Errorf(
				"%w: edited or custom outlines require explicit dependencies",
				ErrInvalidInput,
			)
		}
	}

	if input.Dependencies != nil {
		if len(*input.Dependencies) > maxReviewedEdges {
			return ReviewInput{}, ErrInvalidInput
		}

		edges := append(
			[]SuggestedDependency{},
			(*input.Dependencies)...,
		)

		for index := range edges {
			edge := &edges[index]

			edge.Predecessor = strings.TrimSpace(edge.Predecessor)
			edge.Successor = strings.TrimSpace(edge.Successor)
			edge.Reason = strings.TrimSpace(edge.Reason)

			if edge.Type == "" {
				edge.Type = task.DependencyFinishToStart
			}

			if edge.Reason == "" {
				edge.Reason = "User-specified dependency."
			}

			if edge.Predecessor == "" ||
				edge.Successor == "" ||
				edge.Predecessor == edge.Successor ||
				!edge.Type.IsValid() ||
				edge.LagMinutes < 0 ||
				edge.LagMinutes > maxReviewedMinutes ||
				!validReviewText(edge.Reason, 1000) {
				return ReviewInput{}, ErrInvalidInput
			}
		}

		sort.Slice(edges, func(i, j int) bool {
			if edges[i].Predecessor != edges[j].Predecessor {
				return edges[i].Predecessor < edges[j].Predecessor
			}

			return edges[i].Successor < edges[j].Successor
		})

		input.Dependencies = &edges
	}

	input.Answers = answers
	input.TaskMinutes = minutes
	input.TaskEstimates = ranges
	input.TaskLifeAreas = areas

	return input, nil
}

func normalizeReviewOutline(
	outline ReviewOutline,
) (ReviewOutline, error) {
	if len(outline.WorkItems) == 0 ||
		len(outline.WorkItems) > maxReviewedWorkItems ||
		len(outline.FactRequirements) > maxReviewedWorkItems {
		return ReviewOutline{}, ErrInvalidInput
	}

	for _, item := range outline.WorkItems {
		for _, value := range []string{
			item.ID,
			item.Title,
			item.Description,
			item.ParentID,
		} {
			if !validReviewText(value, 8000) {
				return ReviewOutline{}, ErrInvalidInput
			}
		}
	}

	for _, requirement := range outline.FactRequirements {
		for _, value := range []string{
			requirement.Key,
			requirement.Prompt,
			requirement.Description,
		} {
			if !validReviewText(value, 4000) {
				return ReviewOutline{}, ErrInvalidInput
			}
		}
	}

	template, err := templates.NewProjectTemplate(
		templates.ProjectTemplateDocument{
			SchemaVersion:    templates.CurrentSchemaVersion,
			ID:               "custom-outline",
			Version:          templates.Version{Major: 1},
			Domain:           templates.ProjectDomainGeneral,
			Name:             "Reviewed project outline",
			FactRequirements: outline.FactRequirements,
			WorkItems:        outline.WorkItems,
		},
	)
	if err != nil {
		return ReviewOutline{}, err
	}

	document := template.Document()

	taskCount := 0

	for _, item := range document.WorkItems {
		if item.Kind == templates.WorkItemKindTask {
			taskCount++
		}
	}

	if taskCount == 0 {
		return ReviewOutline{}, fmt.Errorf(
			"%w: outline must contain at least one task",
			ErrInvalidInput,
		)
	}

	return ReviewOutline{
		FactRequirements: document.FactRequirements,
		WorkItems:        document.WorkItems,
	}, nil
}

func resolveReviewOutline(
	input ReviewInput,
) (*templates.ProjectTemplate, ReviewOutline, error) {
	var selected *templates.ProjectTemplate

	if input.PlaybookID != "custom" {
		examples, err := templates.LoadBuiltInExamples()
		if err != nil {
			return nil, ReviewOutline{}, err
		}

		for _, example := range examples {
			if example.ID() == input.PlaybookID {
				selected = example
				break
			}
		}

		if selected == nil {
			return nil, ReviewOutline{}, fmt.Errorf(
				"%w: unknown playbook %q",
				ErrInvalidInput,
				input.PlaybookID,
			)
		}
	}

	if input.Outline != nil {
		// Modified templates are no longer represented as
		// unchanged built-in playbook documents.
		return nil, *input.Outline, nil
	}

	if selected == nil {
		return nil, ReviewOutline{}, ErrInvalidInput
	}

	document := selected.Document()

	return selected, ReviewOutline{
		FactRequirements: document.FactRequirements,
		WorkItems:        document.WorkItems,
	}, nil
}

// EstimateForTask is shared by review, forecasting and approval.
func EstimateForTask(
	input ReviewInput,
	key string,
) (*task.DurationEstimate, error) {
	value, hasRange := input.TaskEstimates[key]
	minutes, hasLikely := input.TaskMinutes[key]

	if hasRange && hasLikely {
		return nil, ErrInvalidInput
	}

	if hasRange {
		if !value.IsValid() {
			return nil, ErrInvalidInput
		}

		return task.NewDurationEstimate(
			value.OptimisticMinutes,
			value.LikelyMinutes,
			value.PessimisticMinutes,
		)
	}

	if hasLikely {
		if minutes < 1 || minutes > maxReviewedMinutes {
			return nil, ErrInvalidInput
		}

		return task.NewLikelyDurationEstimate(minutes)
	}

	return nil, nil
}

func LifeAreaForTask(
	input ReviewInput,
	key string,
) (*id.UUID, error) {
	value, exists := input.TaskLifeAreas[key]
	if !exists {
		return nil, nil
	}

	area, err := id.Parse(value)
	if err != nil || area.IsZero() {
		return nil, ErrInvalidInput
	}

	return &area, nil
}

func parseReviewFact(
	kind facts.ValueType,
	value string,
) (facts.Value, error) {
	switch kind {
	case facts.ValueTypeString:
		return facts.NewStringValue(value)

	case facts.ValueTypeBoolean:
		switch value {
		case "true":
			return facts.NewBooleanValue(true), nil

		case "false":
			return facts.NewBooleanValue(false), nil
		}

	case facts.ValueTypeInteger:
		number, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return facts.Value{}, err
		}

		return facts.NewIntegerValue(number), nil

	case facts.ValueTypeDecimal:
		number, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return facts.Value{}, err
		}

		return facts.NewDecimalValue(number)

	case facts.ValueTypeDate:
		date, err := time.Parse("2006-01-02", value)
		if err != nil {
			return facts.Value{}, err
		}

		return facts.NewDateValue(
			date.Year(),
			date.Month(),
			date.Day(),
		)

	case facts.ValueTypeTimestamp:
		timestamp, err := time.Parse(time.RFC3339Nano, value)
		if err != nil {
			return facts.Value{}, err
		}

		return facts.NewTimestampValue(timestamp)

	case facts.ValueTypeDuration:
		minutes, err := parsing.ParseDurationMinutes(value)
		if err != nil || minutes > maxReviewedMinutes {
			return facts.Value{}, ErrInvalidInput
		}

		return facts.NewDurationValue(
			time.Duration(minutes) * time.Minute,
		)
	}

	return facts.Value{}, ErrInvalidInput
}
