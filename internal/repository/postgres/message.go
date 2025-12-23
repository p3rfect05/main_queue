package postgres

import (
	"context"
	"errors"
	"fmt"
	"main_queue/internal/repository"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) GetMessageContentById(ctx context.Context, id uuid.UUID) ([]byte, error) {
	query, args, err := s.queryBuilder.
		Select("payload").
		From("payloads").
		Where(squirrel.Eq{"id": id}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("error building query get payload by id %v %w", id, err)
	}

	var payload []byte

	err = s.pgxPool.QueryRow(ctx, query, args...).Scan(&payload)

	switch {
	case err == nil:
	case errors.Is(err, pgx.ErrNoRows):
		return nil, fmt.Errorf("error getting payload by id %v %w", id, repository.ErrRecordNotFound)
	default:
		return nil, fmt.Errorf("error getting payload by id %v %w", id, err)
	}

	return payload, nil
}
