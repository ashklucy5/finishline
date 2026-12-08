package builtin

import corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"

// NewCoreRegistry creates a fresh registry containing the initial
// domain-independent built-in rules.
//
// Fact completeness and evidence suitability are configurable factories.
// They are deliberately not registered globally because their contracts
// depend on the specific fact set and evidence policy being evaluated.
func NewCoreRegistry() (*corerules.Registry, error) {
	registry := corerules.NewRegistry()

	deadlineRule, err := NewDeadlineClassificationRule()
	if err != nil {
		return nil, err
	}

	durationRule, err := NewDurationEstimateValidationRule()
	if err != nil {
		return nil, err
	}

	priorityRule, err := NewTaskPriorityValidationRule()
	if err != nil {
		return nil, err
	}

	for _, rule := range []*corerules.Rule{
		deadlineRule,
		durationRule,
		priorityRule,
	} {
		if err := registry.Register(rule); err != nil {
			return nil, err
		}
	}

	return registry, nil
}
