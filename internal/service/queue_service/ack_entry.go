package queue_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *Service) AckEntries(ctx context.Context, ids ...uuid.UUID) error {
	err := s.postgresStorage.AckEntries(ctx, ids...)

	if err != nil {
		return fmt.Errorf("error ack entries in redis: %w", err)
	}

	return nil
}
