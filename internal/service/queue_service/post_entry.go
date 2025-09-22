package queue_service

import (
	"context"
	"fmt"
	"priorityMQ/internal/dto"
)

func (s *Service) PostEntries(ctx context.Context, msgs []dto.Message) error {
	err := s.scyllaStorage.PostEntries(ctx, msgs...)

	if err != nil {
		return fmt.Errorf("error post entries to scylla: %w", err)
	}

	err = s.fdbStorage.PostEntries(ctx, msgs...)

	if err != nil {
		return fmt.Errorf("error post entries to fdb: %w", err)
	}

	return nil
}
