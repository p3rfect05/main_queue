package rules_service

import (
	"context"
	"main_queue/internal/dto"
)

type Service struct {
	storage PostgresStorage
}

type PostgresStorage interface {
	SaveNamespaceRules(ctx context.Context, namespace string, rules dto.NamespaceRules) error
	GetRulesForAllNamespaces(ctx context.Context) (map[string]dto.NamespaceRules, error)
}

func New(storage PostgresStorage) *Service {
	return &Service{
		storage: storage,
	}
}
