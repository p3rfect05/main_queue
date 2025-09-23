package queue_service

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"priorityMQ/internal/dto"
	"time"
)

func (s *Service) PostEntries(ctx context.Context, payloads ...string) error {
	msgs := lo.Map(payloads, func(payload string, _ int) dto.Message {
		return dto.Message{
			Payload:   payload,
			Priority:  0,
			CreatedAt: time.Now(),
			Id:        uuid.New(),
		}
	})

	err := s.scyllaStorage.PostEntries(ctx, msgs...)

	if err != nil {
		return fmt.Errorf("error post entries to scylladb: %w", err)
	}

	err = s.redisStorage.PostEntries(ctx, msgs...)

	if err != nil {
		return fmt.Errorf("error post entries to redis: %w", err)
	}

	return nil
}
