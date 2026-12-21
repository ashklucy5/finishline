package intake

import (
	"fmt"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type SuggestedDependency struct {
	Predecessor string              `json:"predecessor"`
	Successor   string              `json:"successor"`
	Reason      string              `json:"reason"`
	Type        task.DependencyType `json:"type,omitempty"`
	LagMinutes  int                 `json:"lag_minutes,omitempty"`
}

type GraphPreview struct {
	PatternVersion    int                   `json:"pattern_version"`
	Advisory          bool                  `json:"advisory"`
	Dependencies      []SuggestedDependency `json:"dependencies"`
	Layers            [][]string            `json:"candidate_layers"`
	CriticalPathState string                `json:"critical_path_state"`
}

type dependencyPattern struct {
	from, to, reason string
}

// These patterns are optional sequencing advice for the exact version of
// the existing built-in playbooks. Neither milestone grouping nor list order
// establishes a hard dependency. The user must review each suggested edge.
var dependencyPatterns = map[string][]dependencyPattern{
	"thesis-project": {
		{"clarify-research-topic", "define-research-objectives", "Identify the topic before defining objectives."},
		{"define-research-objectives", "develop-methodology", "Use the objectives to choose a method."},
		{"develop-methodology", "collect-research-material", "Establish the method before collecting material."},
		{"collect-research-material", "analyze-research-results", "Obtain the material needed for analysis."},
		{"analyze-research-results", "prepare-thesis-draft", "Use the research results in the draft."},
		{"prepare-thesis-draft", "review-supervisor-feedback", "A draft can support the feedback review."},
		{"review-supervisor-feedback", "prepare-submission", "Review feedback before final submission."},
	},
	"software-project": {
		{"define-product-objective", "define-project-scope", "Set the intended outcome before choosing scope."},
		{"identify-target-users", "define-project-scope", "Use target-user requirements to define scope."},
		{"define-project-scope", "select-technical-approach", "Choose technology against the agreed scope."},
		{"select-technical-approach", "design-system-structure", "Use the selected approach when designing the system."},
		{"design-system-structure", "implement-core-functionality", "Establish the structure before implementation."},
		{"implement-core-functionality", "integrate-components", "Build the components before integration."},
		{"integrate-components", "validate-functionality", "Validate the integrated behavior."},
		{"validate-functionality", "prepare-release", "Review test results before preparing release."},
	},
	"job-search": {
		{"clarify-target-roles", "identify-opportunities", "Use the target role to focus the search."},
		{"identify-location-preferences", "identify-opportunities", "Use location preferences to narrow opportunities."},
		{"identify-opportunities", "review-role-requirements", "Identify a role before reviewing its requirements."},
		{"review-role-requirements", "submit-applications", "Review requirements before applying."},
		{"review-existing-resume", "submit-applications", "Review the resume before using it."},
	},
}

func buildGraph(draft decomposition.Draft) (*GraphPreview, error) {
	out := &GraphPreview{PatternVersion: 1, Advisory: true, Dependencies: []SuggestedDependency{}, Layers: [][]string{}, CriticalPathState: "task_estimates_required"}
	if draft.Source.TemplateVersion != (templates.Version{Major: 1}) {
		out.CriticalPathState = "dependency_pattern_not_available_for_version"
		return out, nil
	}
	patterns, ok := dependencyPatterns[draft.Source.TemplateID]
	if !ok {
		out.CriticalPathState = "dependency_pattern_not_available"
		return out, nil
	}
	ids := make(map[string]id.UUID, len(draft.Tasks))
	local := make(map[id.UUID]string, len(draft.Tasks))
	nodes := make([]graph.Node, 0, len(draft.Tasks))
	for _, t := range draft.Tasks {
		k := localID(draft.Source.TemplateID + "|task|" + t.ID)
		ids[t.ID], local[k] = k, t.ID
		nodes = append(nodes, graph.Node{ID: k, State: graph.NodePending})
	}
	deps := make([]task.TaskDependency, 0, len(patterns))
	for _, p := range patterns {
		from, fromOK := ids[p.from]
		to, toOK := ids[p.to]
		if !fromOK || !toOK {
			return nil, fmt.Errorf("invalid dependency pattern for %s", draft.Source.TemplateID)
		}
		dep, err := task.NewTaskDependency(from, to, task.DependencyFinishToStart, 0)
		if err != nil {
			return nil, err
		}
		deps = append(deps, *dep)
		out.Dependencies = append(out.Dependencies, SuggestedDependency{Predecessor: p.from, Successor: p.to, Reason: p.reason})
	}
	g, err := graph.NewGraph(nodes, deps)
	if err != nil {
		return nil, err
	}
	analysis, err := g.Analyze(graph.AnalysisInput{})
	if err != nil {
		return nil, err
	}
	for _, layer := range analysis.TopologicalLayers {
		names := make([]string, 0, len(layer))
		for _, key := range layer {
			names = append(names, local[key])
		}
		out.Layers = append(out.Layers, names)
	}
	return out, nil
}
