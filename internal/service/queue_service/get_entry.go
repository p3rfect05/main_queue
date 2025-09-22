package queue_service

import (
	"context"
	"fmt"
	"priorityMQ/internal/dto"
)

func (s *Service) GetEntriesByPriority(ctx context.Context, priority int) ([]dto.Message, error) {
	ids, err := s.fdbStorage.GetEntriesIdsByPriority(ctx, priority)

	if err != nil {
		return nil, fmt.Errorf("error get entries by priority from fdb: %w", err)
	}

	entries, err := s.scyllaStorage.GetEntriesById(ctx, ids...)

	if err != nil {
		return nil, fmt.Errorf("error get entries by ids from scylla: %w", err)
	}

	return entries, nil
}
