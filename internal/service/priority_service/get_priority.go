package priority_service

import (
	"context"
	"fmt"
	"main_queue/internal/dto"
	"main_queue/internal/repository/inmemory"
	"math"

	"github.com/samber/lo"
)

func (s *Service) GetPriorityForNamespace(ctx context.Context, headers map[string]string, namespace string) (string, error) {
	rules, err := inmemory.GetRulesOfNamespace(namespace)

	if err != nil {
		return "", fmt.Errorf("rules for namespace %s not found %w", namespace, err)
	}

	if len(rules.HeaderRules) == 0 {
		return rules.DefaultPriority, nil
	}

	priorityToIndex := make(map[string]int, len(rules.PriorityScale))

	for i, scalePriority := range rules.PriorityScale {
		priorityToIndex[scalePriority] = i
	}

	headerToPriority := s.getPriorityForHeaders(rules.HeaderRules, headers, priorityToIndex)

	if len(headerToPriority) == 0 {
		return "", nil
	}

	switch rules.Strategy.StrategyType {
	case dto.MAX:
		return rules.PriorityScale[lo.Max(lo.Values(headerToPriority))], nil
	case dto.MIN:
		return rules.PriorityScale[lo.Min(lo.Values(headerToPriority))], nil
	case dto.FIRSTMATCH:
		for _, headerInOrder := range rules.Strategy.HeaderOrder {
			if priority, ok := headerToPriority[headerInOrder]; ok {
				return rules.PriorityScale[priority], nil
			}
		}

		return "", fmt.Errorf("not found any headers from header_order in passed headers %w", ErrInvalidOperation)
	case dto.AVG:
		var avgPriority float64

		for _, priority := range headerToPriority {
			avgPriority += float64(priority)
		}

		avgPriority /= float64(len(headerToPriority))

		switch *rules.Strategy.AvgAlgorithm {
		case dto.Round:
			return rules.PriorityScale[int(math.Round(avgPriority))], nil
		case dto.Ceil:
			return rules.PriorityScale[int(math.Ceil(avgPriority))], nil
		case dto.Floor:
			return rules.PriorityScale[int(math.Floor(avgPriority))], nil
		default:
			return "", fmt.Errorf("some strange case %d while calculating AVG %w", *rules.Strategy.AvgAlgorithm, ErrInvalidOperation)
		}
	default:
		return "", fmt.Errorf("some strange case %d while calculating result priority %w", rules.Strategy.StrategyType, ErrInvalidOperation)
	}
}

func (s *Service) getPriorityForHeaders(headerRules map[string]dto.HeaderRule, headers map[string]string, priorityToIndex map[string]int) map[string]int {
	headerToPriority := make(map[string]string, len(headers))

	for headerName, headerValue := range headers {
		if headerRule, ok := headerRules[headerName]; ok {
			if priority, ok := headerRule.ValueToPriority[headerValue]; ok {
				headerToPriority[headerName] = priority
			} else {
				headerToPriority[headerName] = headerRule.DefaultPriority
			}
		}
	}

	headerToNumberPriority := make(map[string]int, len(headers))

	for header, priority := range headerToPriority {
		headerToNumberPriority[header] = priorityToIndex[priority]
	}

	return headerToNumberPriority
}
