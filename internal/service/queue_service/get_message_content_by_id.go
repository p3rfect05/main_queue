package queue_service

import (
	"context"
	"errors"
	"fmt"
	"main_queue/internal/repository"

	"github.com/google/uuid"
)

func (s *Service) GetMessageContentById(ctx context.Context, id uuid.UUID) ([]byte, error) {
	content, err := s.postgresStorage.GetMessageContentById(ctx, id)

	switch {
	case err == nil:
	case errors.Is(err, repository.ErrRecordNotFound):
		return nil, fmt.Errorf("error getting payload by id %v %w", id, ErrRecordNotFound)
	default:
		return nil, fmt.Errorf("error getting payload by id %v %w", id, err)
	}

	return content, nil
}
