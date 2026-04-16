package priority_service

import (
	"context"
	"main_queue/internal/dto"
)

type Service struct {
	ruleService RuleService
}

type RuleService interface {
	GetRulesByNamespace(ctx context.Context, namespace string) (dto.NamespaceRules, error)
}

func New(ruleService RuleService) *Service {
	return &Service{
		ruleService: ruleService,
	}
}
