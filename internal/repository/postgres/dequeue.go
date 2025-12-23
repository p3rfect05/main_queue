package postgres

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) GetEntriesByPriority(ctx context.Context, namespace, priority string, numberOfMessages int) ([]uuid.UUID, error) {
	if numberOfMessages <= 0 {
		return nil, nil
	}

	tx, err := s.pgxPool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("error starting transaction %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	picked := s.queryBuilder.
		Select("id", "seq").
		From("messages").
		Where(squirrel.Eq{"namespace": namespace, "state": "active", "priority": priority}).
		OrderBy("seq").
		Limit(uint64(numberOfMessages)).
		Suffix("FOR UPDATE SKIP LOCKED")

	// moved: переводим picked -> pending, возвращаем id+seq, чтобы сохранить FIFO при отдаче
	// затем выбираем payload через JOIN и сортируем по seq
	cte := squirrel.Expr(
		`WITH picked AS (?)
		 , moved AS (
		    UPDATE messages m
		       SET state = 'pending',
		           pending_at = now()
		      FROM picked
		     WHERE m.id = picked.id
		 RETURNING m.id, m.seq
		 )
		 SELECT id
		   FROM moved
		  ORDER seq`,
		picked,
	)

	query, args, err := cte.ToSql()
	if err != nil {
		return nil, fmt.Errorf("error building dequeue batch query %w", err)
	}

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error executing dequeue batch query %w", err)
	}

	defer rows.Close()

	out := make([]uuid.UUID, 0, numberOfMessages)

	for rows.Next() {
		var id uuid.UUID

		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("error scanning dequeue batch row %w", err)
		}

		out = append(out, id)
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error committing transaction %w", err)
	}

	return out, nil
}
