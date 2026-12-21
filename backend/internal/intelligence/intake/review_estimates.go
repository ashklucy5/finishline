package intake

import (
	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const EstimatePriorVersion = 1

type EstimateSuggestion struct {
	TaskID     string         `json:"task_id"`
	Source     string         `json:"source"`
	Confidence string         `json:"confidence"`
	Reason     string         `json:"reason"`
	Range      *EstimateRange `json:"range,omitempty"`

	PriorVersion int `json:"prior_version,omitempty"`

	LifeAreaID        string `json:"life_area_id,omitempty"`
	HistoryTasks      int    `json:"history_tasks"`
	HistoryP75Minutes *int   `json:"history_p75_minutes,omitempty"`
	HistoryReason     string `json:"history_reason,omitempty"`

	RequiresConfirmation bool `json:"requires_confirmation"`
}

// These are versioned heuristic starting points for bounded work
// packages, not measured durations or project-wide guarantees.
//
// The user must confirm scope and replace inaccurate estimates.
var estimatePriors = map[string]map[string]EstimateRange{
	"thesis-project": {
		"clarify-research-topic":     {15, 45, 120},
		"define-research-objectives": {30, 60, 180},
		"review-relevant-literature": {60, 180, 600},
		"develop-methodology":        {60, 180, 600},
		"collect-research-material":  {60, 240, 1200},
		"analyze-research-results":   {60, 240, 1200},
		"prepare-thesis-draft":       {120, 480, 2400},
		"review-supervisor-feedback": {30, 90, 360},
		"prepare-submission":         {30, 90, 240},
	},

	"software-project": {
		"define-product-objective":     {15, 45, 120},
		"identify-target-users":        {30, 90, 300},
		"define-project-scope":         {30, 90, 300},
		"select-technical-approach":    {30, 120, 480},
		"design-system-structure":      {60, 180, 720},
		"implement-core-functionality": {120, 480, 2400},
		"integrate-components":         {60, 180, 720},
		"validate-functionality":       {60, 180, 720},
		"prepare-documentation":        {30, 90, 360},
		"prepare-release":              {30, 120, 480},
	},

	"job-search": {
		"clarify-target-roles":          {15, 45, 120},
		"identify-location-preferences": {15, 30, 90},
		"review-existing-resume":        {30, 60, 180},
		"prepare-portfolio":             {60, 180, 720},
		"identify-opportunities":        {30, 90, 240},
		"review-role-requirements":      {15, 30, 90},
		"submit-applications":           {15, 45, 120},
		"prepare-interviews":            {30, 120, 360},
		"record-follow-up":              {5, 15, 45},
	},
}

func templateEstimateSuggestion(
	document proposals.ProposalDocument,
	key string,
) EstimateSuggestion {
	out := EstimateSuggestion{
		TaskID:               key,
		Source:               "unknown",
		Confidence:           "unknown",
		Reason:               "No sufficiently grounded task estimate is available.",
		RequiresConfirmation: true,
	}

	if document.Source.Kind != decomposition.SourceKindTemplate ||
		document.Source.TemplateVersion == nil ||
		*document.Source.TemplateVersion != (templates.Version{Major: 1}) {
		return out
	}

	items, exists := estimatePriors[document.Source.TemplateID]
	if !exists {
		return out
	}

	value, exists := items[key]
	if !exists {
		return out
	}

	out.Source = "template_prior"
	out.Confidence = "limited"
	out.PriorVersion = EstimatePriorVersion
	out.Range = &value

	out.Reason = "Versioned heuristic for a bounded work package. Confirm the actual scope or split the work before accepting this estimate."

	return out
}

func PlaybookEstimateSuggestions(
	document proposals.ProposalDocument,
) []EstimateSuggestion {
	out := make(
		[]EstimateSuggestion,
		0,
		len(document.Tasks),
	)

	for _, item := range document.Tasks {
		out = append(
			out,
			templateEstimateSuggestion(document, item.LocalID),
		)
	}

	return out
}

// ReviewEstimateSuggestions uses the existing adaptive estimation
// engine. It never modifies ReviewInput, accepts estimates on behalf
// of the user, or writes canonical records.
func ReviewEstimateSuggestions(
	plan ReviewPlan,
	history []estimation.CompletedEffort,
) ([]EstimateSuggestion, error) {
	out := make([]EstimateSuggestion, 0)

	cache := make(map[id.UUID]estimation.Baseline)

	for _, item := range plan.Proposal.Tasks {
		confirmed, err := EstimateForTask(
			plan.Review,
			item.LocalID,
		)
		if err != nil {
			return nil, err
		}

		if confirmed != nil {
			continue
		}

		suggestion := templateEstimateSuggestion(
			plan.Proposal,
			item.LocalID,
		)

		area, err := LifeAreaForTask(
			plan.Review,
			item.LocalID,
		)
		if err != nil {
			return nil, err
		}

		if area == nil {
			out = append(out, suggestion)
			continue
		}

		baseline, exists := cache[*area]

		if !exists {
			candidate, err := task.NewTask(
				localID(plan.Proposal.ID+"|estimate|"+item.LocalID),
				task.TaskCreateParams{
					Title:      item.Title,
					Type:       task.TaskTypeTask,
					Priority:   task.TaskPriority3,
					LifeAreaID: area,
				},
				plan.Source.UpdatedAt,
			)
			if err != nil {
				return nil, err
			}

			baseline, err = estimation.Resolve(
				candidate,
				history,
			)
			if err != nil {
				return nil, err
			}

			cache[*area] = baseline
		}

		suggestion.LifeAreaID = area.String()
		suggestion.HistoryTasks = baseline.HistoryTasks
		suggestion.HistoryP75Minutes = baseline.HistoryP75Mins
		suggestion.HistoryReason = string(baseline.Reason)

		if baseline.Source == estimation.SourceHistory &&
			baseline.Estimate != nil &&
			baseline.Estimate.MinimumMinutes != nil &&
			baseline.Estimate.LikelyMinutes != nil &&
			baseline.Estimate.MaximumMinutes != nil {
			value := EstimateRange{
				OptimisticMinutes:  *baseline.Estimate.MinimumMinutes,
				LikelyMinutes:      *baseline.Estimate.LikelyMinutes,
				PessimisticMinutes: *baseline.Estimate.MaximumMinutes,
			}

			if value.IsValid() {
				suggestion.Source = "category_history"
				suggestion.Confidence = string(baseline.Confidence)
				suggestion.PriorVersion = 0
				suggestion.Range = &value

				suggestion.Reason = "Derived from comparable measured completed tasks in the explicitly selected life area. Confirm comparability before using this range."
			}
		}

		out = append(out, suggestion)
	}

	return out, nil
}
