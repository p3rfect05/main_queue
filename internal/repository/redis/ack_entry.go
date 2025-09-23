package redis

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

func (s *Storage) AckEntries(ctx context.Context, ids ...uuid.UUID) error {
	if len(ids) == 0 {
		return fmt.Errorf("ids is empty")
	}

	_, err := s.redis.SRem(ctx, inflightMessageQueueKey, lo.Map(ids, func(item uuid.UUID, _ int) any {
		return item.String()
	})).Result()

	if err != nil {
		return fmt.Errorf("ack entries in redis: %w", err)
	}

	return nil
}
