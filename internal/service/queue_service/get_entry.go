package queue_service

import (
	"context"
	"fmt"
	"priorityMQ/internal/dto"
)

func (s *Service) GetEntriesByPriority(ctx context.Context, priority int) ([]dto.Message, error) {
	ids, err := s.redisStorage.GetEntriesIdsByPriority(ctx, priority)

	if err != nil {
		return nil, fmt.Errorf("error get entries by priority from redis: %w", err)
	}

	entries, err := s.scyllaStorage.GetEntriesByIds(ctx, ids...)

	if err != nil {
		return nil, fmt.Errorf("error get entries by id from scylla: %w", err)
	}

	return entries, nil
}
