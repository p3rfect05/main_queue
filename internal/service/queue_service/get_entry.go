package queue_service

import (
	"context"
	"priorityMQ/internal/dto"
)

func (s *Service) GetEntry(ctx context.Context, priority int) (dto.Message, error) {
	return dto.Message{}, nil
}
