package postgres

import (
	"context"
	"github.com/google/uuid"
)

func (s *Storage) GetEntryIdByPriority(ctx context.Context, priority int) (uuid.UUID, error) {
	return uuid.Nil, nil
}
