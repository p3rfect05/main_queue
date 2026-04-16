package rules_service

import (
	"context"
	"fmt"
	"main_queue/internal/dto"
	"slices"

	"github.com/samber/lo"
)

func containsAll[T comparable](a, b []T) bool {
	set := make(map[T]struct{}, len(a))
	for _, v := range a {
		set[v] = struct{}{}
	}

	for _, v := range b {
		if _, ok := set[v]; !ok {
			return false
		}
	}
	return true
}

func (s *Service) Validate(ctx context.Context, rules dto.NamespaceRules) error {
	if !rules.Strategy.StrategyType.IsValid() {
		return fmt.Errorf("invalid type of strategy %v %w", rules.Strategy.StrategyType, ErrInvalidOperation)
	}

	headerOrder := rules.Strategy.HeaderOrder
	headers := lo.Keys(rules.HeaderRules)

	slices.Sort(headerOrder)
	slices.Sort(headers)

	if rules.Strategy.StrategyType == dto.AVG {
		if rules.Strategy.AvgAlgorithm == nil {
			return fmt.Errorf("empty avg strategy %w", ErrInvalidOperation)
		}

		if !rules.Strategy.AvgAlgorithm.IsValid() {
			return fmt.Errorf("invalid type of avg strategy %v %w", rules.Strategy.AvgAlgorithm, ErrInvalidOperation)
		}

		if !slices.Equal(headers, headerOrder) {
			return fmt.Errorf("WHEN AVG header order should contain all of headers %w", ErrInvalidOperation)
		}
	} else if rules.Strategy.StrategyType == dto.FIRSTMATCH {
		if !containsAll(headers, headerOrder) {
			return fmt.Errorf("when FIRSTMATCH header order should be subset of headers")
		}
	}

	priorities := lo.SliceToMap(rules.PriorityScale, func(p string) (string, struct{}) {
		return p, struct{}{}
	})

	if _, ok := priorities[rules.DefaultPriority]; !ok {
		return fmt.Errorf("default priority for set of rules is invalid %s %w", rules.DefaultPriority, ErrInvalidOperation)
	}

	for _, headerRule := range rules.HeaderRules {
		if _, ok := priorities[headerRule.DefaultPriority]; !ok {
			return fmt.Errorf("default priority for header rule is invalid %s %w", headerRule.DefaultPriority, ErrInvalidOperation)
		}

		for _, valuePriority := range headerRule.ValueToPriority {
			if _, ok := priorities[valuePriority]; !ok {
				return fmt.Errorf("priority for value of header rule is invalid %s %w", valuePriority, ErrInvalidOperation)
			}
		}
	}

	return nil
}
