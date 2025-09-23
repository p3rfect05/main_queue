package redis

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"priorityMQ/internal/dto"
	"strconv"
)

const messageQueueKey = "priority-messages"

func (s *Storage) PostEntries(ctx context.Context, msgs ...dto.Message) error {
	if len(msgs) == 0 {
		return fmt.Errorf("no messages to post")
	}

	cmds, err := s.redis.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for _, msg := range msgs {
			pipe.SAdd(ctx, messageQueueKey+strconv.Itoa(msg.Priority), msg.Id.String())
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("post entries to redis: %w", err)
	}

	for _, cmd := range cmds {
		if cmd.Err() != nil {
			return fmt.Errorf("post entries to redis: %w", cmd.Err())
		}
	}

	return nil
}
