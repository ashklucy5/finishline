package rules

import (
	"sort"
	"sync"
)

// Registry stores immutable rule versions. Registering a new version never
// overwrites an older version; callers can request either an exact version
// or the latest registered version.
type Registry struct {
	mu    sync.RWMutex
	rules map[string]map[Version]*Rule
}

func NewRegistry() *Registry {
	return &Registry{
		rules: make(map[string]map[Version]*Rule),
	}
}

// Register adds a rule version. The same identifier and version cannot be
// registered twice, even if the supplied definitions differ.
func (registry *Registry) Register(rule *Rule) error {
	if registry == nil || rule == nil || rule.evaluator == nil {
		return ErrInvalidRuleDefinition
	}

	registry.mu.Lock()
	defer registry.mu.Unlock()

	if registry.rules == nil {
		registry.rules = make(map[string]map[Version]*Rule)
	}

	versions, exists := registry.rules[rule.ID()]

	if !exists {
		versions = make(map[Version]*Rule)
		registry.rules[rule.ID()] = versions
	}

	if _, exists := versions[rule.Version()]; exists {
		return ErrDuplicateRule
	}

	versions[rule.Version()] = rule
	return nil
}

// Get retrieves one exact immutable rule version.
func (registry *Registry) Get(
	ruleID string,
	version Version,
) (*Rule, error) {
	if registry == nil {
		return nil, ErrRuleNotFound
	}

	registry.mu.RLock()
	defer registry.mu.RUnlock()

	versions, exists := registry.rules[ruleID]
	if !exists {
		return nil, ErrRuleNotFound
	}

	rule, exists := versions[version]
	if !exists {
		return nil, ErrRuleNotFound
	}

	return rule, nil
}

// Latest retrieves the highest registered semantic version for a rule ID.
func (registry *Registry) Latest(ruleID string) (*Rule, error) {
	if registry == nil {
		return nil, ErrRuleNotFound
	}

	registry.mu.RLock()
	defer registry.mu.RUnlock()

	versions, exists := registry.rules[ruleID]

	if !exists || len(versions) == 0 {
		return nil, ErrRuleNotFound
	}

	var latest *Rule

	for _, rule := range versions {
		if latest == nil ||
			rule.Version().Compare(latest.Version()) > 0 {
			latest = rule
		}
	}

	return latest, nil
}

// List returns all registered rules in deterministic ID/version order.
func (registry *Registry) List() []*Rule {
	if registry == nil {
		return nil
	}

	registry.mu.RLock()
	defer registry.mu.RUnlock()

	result := make([]*Rule, 0)

	for _, versions := range registry.rules {
		for _, rule := range versions {
			result = append(result, rule)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].ID() != result[j].ID() {
			return result[i].ID() < result[j].ID()
		}

		return result[i].Version().Compare(
			result[j].Version(),
		) < 0
	})

	return result
}

// Count returns the number of registered immutable rule versions.
func (registry *Registry) Count() int {
	if registry == nil {
		return 0
	}

	registry.mu.RLock()
	defer registry.mu.RUnlock()

	count := 0

	for _, versions := range registry.rules {
		count += len(versions)
	}

	return count
}
