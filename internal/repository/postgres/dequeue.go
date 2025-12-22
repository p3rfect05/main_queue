package postgres

import (
	"context"
	"fmt"
	"main_queue/internal/dto"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) GetEntriesByPriority(ctx context.Context, namespace, priority string, numberOfMessages int) ([]dto.Message, error) {
	if numberOfMessages <= 0 {
		return []dto.Message{}, nil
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
		 SELECT moved.id, p.payload
		   FROM moved
		   JOIN payloads p ON p.id = moved.id
		  ORDER BY moved.seq`,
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

	out := make([]dto.Message, 0, numberOfMessages)

	for rows.Next() {
		var id uuid.UUID
		var payload []byte

		if err := rows.Scan(&id, &payload); err != nil {
			return nil, fmt.Errorf("error scanning dequeue batch row %w", err)
		}

		out = append(out, dto.Message{
			Id:        id,
			Namespace: namespace,
			Priority:  priority,
			Payload:   payload,
		})
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error committing transaction %w", err)
	}

	return out, nil
}
