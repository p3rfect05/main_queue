package queue_service

import (
	"context"
	"main_queue/internal/dto"

	"github.com/google/uuid"
)

type Service struct {
	postgresStorage PostgresStorage
}

type PostgresStorage interface {
	PostEntry(ctx context.Context, msg dto.Message) error
	AckEntries(ctx context.Context, ids ...uuid.UUID) error
	GetEntriesByPriority(ctx context.Context, namespace, priority string, numberOfEntries int) ([]dto.Message, error)
}

func New(postgresStorage PostgresStorage) *Service {
	return &Service{
		postgresStorage: postgresStorage,
	}
}
