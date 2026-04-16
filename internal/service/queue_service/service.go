package queue_service

import (
	"context"
	"main_queue/internal/dto"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	postgresStorage PostgresStorage
	priorityService PriorityService
}

type PostgresStorage interface {
	PostEntry(ctx context.Context, msg dto.Message) error
	AckEntries(ctx context.Context, ids ...uuid.UUID) error
	GetEntriesByPriority(ctx context.Context, namespace, priority string, numberOfEntries int) ([]dto.Message, error)
	RequeueExpired(ctx context.Context, timeout time.Duration, batchSize int) (int, error)
	GetMessageContentById(ctx context.Context, id uuid.UUID) ([]byte, error)
}

type PriorityService interface {
	GetPriorityForNamespace(ctx context.Context, headers map[string]string, namespace string) (string, error)
}

func New(postgresStorage PostgresStorage, priorityService PriorityService) *Service {
	return &Service{
		priorityService: priorityService,
		postgresStorage: postgresStorage,
	}
}
