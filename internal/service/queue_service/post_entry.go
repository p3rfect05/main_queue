package queue_service

import (
	"context"
	"fmt"
	"priorityMQ/internal/dto"
)

func (s *Service) PostEntry(ctx context.Context, msg dto.Message) error {
	err := s.scyllaStorage.PostEntry(ctx, msg)

	if err != nil {
		return fmt.Errorf("error post entry to scylladb: %w", err)
	}

	err = s.redisStorage.PostEntry(ctx, msg)

	if err != nil {
		return fmt.Errorf("error post entry to redis: %w", err)
	}

	return nil
}
