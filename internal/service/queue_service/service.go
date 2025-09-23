package queue_service

import (
	"context"
	"github.com/google/uuid"
	"priorityMQ/internal/dto"
)

type Service struct {
	scyllaStorage ScyllaStorage
	redisStorage  RedisStorage
}

type ScyllaStorage interface {
	PostEntry(ctx context.Context, msg dto.Message) error
	GetEntryById(ctx context.Context, id uuid.UUID) (dto.Message, error)
}

type RedisStorage interface {
	PostEntry(ctx context.Context, msg dto.Message) error
	GetEntryIdByPriority(ctx context.Context, priority int) (uuid.UUID, error)
}

func New(scyllaStorage ScyllaStorage, redisStorage RedisStorage) *Service {
	return &Service{
		scyllaStorage: scyllaStorage,
		redisStorage:  redisStorage,
	}
}
