package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"main_queue/internal/dto"

	"github.com/Masterminds/squirrel"
)

func (s *Storage) SaveNamespaceRules(ctx context.Context, namespace string, rules dto.NamespaceRules) error {
	jsonRules, err := json.Marshal(rules)

	if err != nil {
		return fmt.Errorf("could not marshall rules to json %w", err)
	}

	query, args, err := s.queryBuilder.
		Insert("rules").
		Columns("namespace", "rules").
		Values(namespace, squirrel.Expr("?::jsonb", jsonRules)).
		Suffix("ON CONFLICT (namespace) DO UPDATE SET rules = EXCLUDED.rules").
		ToSql()

	if err != nil {
		return fmt.Errorf("error building query for inserting rules for namespace %s %w", namespace, err)
	}

	_, err = s.pgxPool.Exec(ctx, query, args...)

	if err != nil {
		return fmt.Errorf("error exec insert rules for namespace %s %w", namespace, err)
	}

	return nil
}
