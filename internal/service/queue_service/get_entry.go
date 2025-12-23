package queue_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *Service) GetEntriesByPriority(ctx context.Context, namespace, priority string, numberOfMessages int) ([]uuid.UUID, error) {
	ids, err := s.postgresStorage.GetEntriesByPriority(ctx, namespace, priority, numberOfMessages)

	if err != nil {
		return nil, fmt.Errorf("error get entries by priority from postgres: %w", err)
	}

	return ids, nil
}
