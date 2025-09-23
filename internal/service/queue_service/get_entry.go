package queue_service

import (
	"context"
	"fmt"
	"priorityMQ/internal/dto"
)

func (s *Service) GetEntryByPriority(ctx context.Context, priority int) (dto.Message, error) {
	id, err := s.redisStorage.GetEntryIdByPriority(ctx, priority)

	if err != nil {
		return dto.Message{}, fmt.Errorf("error get entry by priority from redis: %w", err)
	}

	entry, err := s.scyllaStorage.GetEntryById(ctx, id)

	if err != nil {
		return dto.Message{}, fmt.Errorf("error get entry by id from scylla: %w", err)
	}

	return entry, nil
}
