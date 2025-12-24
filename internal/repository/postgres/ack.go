package postgres

import (
	"context"
	"fmt"
	"main_queue/internal/repository"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

func (s *Storage) AckEntries(ctx context.Context, ids ...uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	query, args, err := s.queryBuilder.
		Delete("messages").
		Where(squirrel.Eq{"id": ids, "state": "pending"}).
		ToSql()
	if err != nil {
		return fmt.Errorf("error building ack query %w", err)
	}

	res, err := s.pgxPool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("error executing ack query %w", err)
	}

	// Если хочешь строго: ошибка если нечего подтверждать
	if res.RowsAffected() == 0 {
		return repository.ErrRecordNotFound // либо свой ErrNotFound/ErrNotPending
	}

	return nil
}
