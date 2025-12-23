package queue_service

import (
	"context"
	"fmt"
	"main_queue/internal/dto"
	"time"

	"github.com/google/uuid"
)

func (s *Service) PostEntry(ctx context.Context, namespace string, headers map[string]string, payload []byte) error {
	err := s.postgresStorage.PostEntry(ctx, dto.Message{
		Payload:   payload,
		Priority:  "",
		Namespace: namespace,
		CreatedAt: time.Now(),
		Id:        uuid.New(),
	})

	if err != nil {
		return fmt.Errorf("error post entries to scylladb: %w", err)
	}

	//TODO resolve priority
	return nil
}
