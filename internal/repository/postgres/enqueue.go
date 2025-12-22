package postgres

import (
	"context"
	"fmt"
	"main_queue/internal/dto"

	"github.com/jackc/pgx/v5"
)

func (s *Storage) PostEntry(ctx context.Context, msg dto.Message) error {
	tx, err := s.pgxPool.BeginTx(ctx, pgx.TxOptions{})

	if err != nil {
		return fmt.Errorf("error starting transcation %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	query1, args1, err := s.queryBuilder.
		Insert("messages").
		Columns("id", "namespace", "priority").
		Values(msg.Id, msg.Namespace, msg.Priority).
		ToSql()

	if err != nil {
		return fmt.Errorf("error building insert into messages query %w", err)
	}

	_, err = tx.Exec(ctx, query1, args1...)

	if err != nil {
		return fmt.Errorf("error inserting into messages query %w", err)
	}

	query2, args2, err := s.queryBuilder.
		Insert("payloads").
		Columns("id", "payload").
		Values(msg.Id, msg.Payload).
		ToSql()

	if err != nil {
		return fmt.Errorf("error building insert into payloads query %w", err)
	}

	_, err = tx.Exec(ctx, query2, args2...)

	if err != nil {
		return fmt.Errorf("error inserting into payloads query %w", err)
	}

	return tx.Commit(ctx)
}
