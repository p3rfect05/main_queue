package rules_service

import (
	"context"
	"errors"
	"fmt"
	"main_queue/internal/dto"
	"main_queue/internal/repository"
	"main_queue/internal/repository/inmemory"
)

func (s *Service) GetRulesByNamespace(ctx context.Context, namespace string) (dto.NamespaceRules, error) {
	rules, err := inmemory.GetRulesOfNamespace(namespace)

	switch {
	case err == nil:
	case errors.Is(err, repository.ErrRecordNotFound):
		return dto.NamespaceRules{}, fmt.Errorf("rules by namespace %s not found %w", namespace, ErrRecordNotFound)
	default:
		return dto.NamespaceRules{}, fmt.Errorf("failed to get rules by namespace %s %w", namespace, err)
	}

	return rules, nil
}
