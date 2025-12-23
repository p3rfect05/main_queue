package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) RequeueExpired(ctx context.Context, timeout time.Duration, batchSize int) (int, error) {
	tx, err := s.pgxPool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return 0, fmt.Errorf("error starting transaction %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// interval как параметр (строкой), чтобы не собирать SQL руками с числом
	interval := fmt.Sprintf("%d milliseconds", timeout.Milliseconds())

	picked := s.queryBuilder.
		Select("id").
		From("messages").
		Where("state = 'pending' AND pending_at < now() - (?::interval)", interval).
		OrderBy("pending_at").
		Limit(uint64(batchSize)).
		Suffix("FOR UPDATE SKIP LOCKED")

	// Вариант "вернуть на место FIFO": seq не трогаем
	requeueExpr := squirrel.Expr(
		`WITH picked AS (?)
		 UPDATE messages m
		    SET state = 'active',
		        pending_at = NULL
		   FROM picked
		  WHERE m.id = picked.id`,
		picked,
	)

	requeueSQL, requeueArgs, err := requeueExpr.ToSql()
	if err != nil {
		return 0, fmt.Errorf("error building requeue query %w", err)
	}

	ct, err := tx.Exec(ctx, requeueSQL, requeueArgs...)
	if err != nil {
		return 0, fmt.Errorf("error executing requeue query %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("error committing transaction %w", err)
	}

	return int(ct.RowsAffected()), nil
}
