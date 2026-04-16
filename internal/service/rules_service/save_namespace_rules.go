package rules_service

import (
	"context"
	"fmt"
	"main_queue/internal/dto"
)

func (s *Service) SaveNamespaceRules(ctx context.Context, namespace string, rules dto.NamespaceRules) error {
	err := s.Validate(ctx, rules)
	if err != nil {
		return fmt.Errorf("error validating rules for namespace %s %w", namespace, err)
	}

	err = s.storage.SaveNamespaceRules(ctx, namespace, rules)

	if err != nil {
		return fmt.Errorf("error saving rules for namespace %s %w", namespace, err)
	}

	return nil
}
