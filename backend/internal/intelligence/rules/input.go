package rules

import (
	"fmt"
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

// RuleInput is an immutable collection of facts supplied to one rule
// evaluation. Facts themselves expose read-only accessors.
type RuleInput struct {
	byKey map[string]*facts.Fact
}

// NewRuleInput validates and indexes the supplied facts by their stable keys.
func NewRuleInput(items ...*facts.Fact) (RuleInput, error) {
	indexed := make(map[string]*facts.Fact, len(items))

	for _, item := range items {
		if item == nil ||
			item.ID().IsZero() ||
			!validFactKey(item.Key()) ||
			!item.ValueType().IsValid() ||
			!item.Status().IsValid() {
			return RuleInput{}, ErrInvalidRuleInput
		}

		if _, exists := indexed[item.Key()]; exists {
			return RuleInput{}, fmt.Errorf(
				"%w: %s",
				ErrDuplicateRuleInput,
				item.Key(),
			)
		}

		indexed[item.Key()] = item
	}

	return RuleInput{byKey: indexed}, nil
}

// Fact retrieves a fact by its stable key.
func (input RuleInput) Fact(key string) (*facts.Fact, bool) {
	item, ok := input.byKey[key]
	return item, ok
}

// Facts returns all supplied facts in stable key order.
func (input RuleInput) Facts() []*facts.Fact {
	keys := make([]string, 0, len(input.byKey))

	for key := range input.byKey {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	result := make([]*facts.Fact, 0, len(keys))

	for _, key := range keys {
		result = append(result, input.byKey[key])
	}

	return result
}

func (input RuleInput) Len() int {
	return len(input.byKey)
}
