package queue_service

import (
	"context"
	"fmt"
	"main_queue/internal/dto"
)

func (s *Service) GetEntriesByPriority(ctx context.Context, namespace, priority string, numberOfMessages int) ([]dto.Message, error) {
	msgs, err := s.postgresStorage.GetEntriesByPriority(ctx, namespace, priority, numberOfMessages)

	if err != nil {
		return nil, fmt.Errorf("error get entries by priority from postgres: %w", err)
	}

	return msgs, nil
}
