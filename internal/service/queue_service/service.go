package queue_service

import (
	"context"
	"main_queue/internal/dto"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	postgresStorage PostgresStorage
}

type PostgresStorage interface {
	PostEntry(ctx context.Context, msg dto.Message) error
	AckEntries(ctx context.Context, ids ...uuid.UUID) error
	GetEntriesByPriority(ctx context.Context, namespace, priority string, numberOfEntries int) ([]uuid.UUID, error)
	RequeueExpired(ctx context.Context, timeout time.Duration, batchSize int) (int, error)
	GetMessageContentById(ctx context.Context, id uuid.UUID) ([]byte, error)
}

func New(postgresStorage PostgresStorage) *Service {
	return &Service{
		postgresStorage: postgresStorage,
	}
}
