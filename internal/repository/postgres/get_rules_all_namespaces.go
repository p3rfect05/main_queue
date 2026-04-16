package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"main_queue/internal/dto"
)

func (s *Storage) GetRulesForAllNamespaces(ctx context.Context) (map[string]dto.NamespaceRules, error) {
	query, args, err := s.queryBuilder.
		Select("namespace", "rules").
		From("rules").
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("error building query for getting  rules for all namespaces %w", err)
	}

	rows, err := s.pgxPool.Query(ctx, query, args...)

	if err != nil {
		return nil, fmt.Errorf("error getting rules for all namespaces %w", err)
	}

	defer rows.Close()

	namespaceToRules := make(map[string]dto.NamespaceRules)

	for rows.Next() {
		var jsonRules []byte
		var namespace string

		if err = rows.Scan(&namespace, &jsonRules); err != nil {
			return nil, fmt.Errorf("error scanning rules and namespaces %w", err)
		}

		var rules dto.NamespaceRules

		err = json.Unmarshal(jsonRules, &rules)

		if err != nil {
			return nil, fmt.Errorf("error unmarshalling rules %w", err)
		}

		namespaceToRules[namespace] = rules
	}

	return namespaceToRules, nil
}
