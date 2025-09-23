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
	PostEntries(ctx context.Context, msg ...dto.Message) error
	GetEntriesByIds(ctx context.Context, ids ...uuid.UUID) ([]dto.Message, error)
}

type RedisStorage interface {
	PostEntries(ctx context.Context, msg ...dto.Message) error
	GetEntriesIdsByPriority(ctx context.Context, priority int) ([]uuid.UUID, error)
	AckEntries(ctx context.Context, ids ...uuid.UUID) error
}

func New(scyllaStorage ScyllaStorage, redisStorage RedisStorage) *Service {
	return &Service{
		scyllaStorage: scyllaStorage,
		redisStorage:  redisStorage,
	}
}
