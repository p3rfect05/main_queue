package postgres

import (
	"context"
	"priorityMQ/internal/dto"
)

func (s *Storage) PostEntry(ctx context.Context, msg dto.Message) error {
	return nil
}
