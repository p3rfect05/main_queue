package queue_service

import (
	"context"
	"priorityMQ/internal/dto"
)

type Service struct {
	scyllaStorage ScyllaStorage
	fdbStorage    FDBStorage
}

type ScyllaStorage interface {
	PostEntries(ctx context.Context, msgs ...dto.Message) error
	GetEntriesById(ctx context.Context, ids ...int) ([]dto.Message, error)
}

type FDBStorage interface {
	PostEntries(ctx context.Context, msgs ...dto.Message) error
	GetEntriesIdsByPriority(ctx context.Context, priority int) ([]int, error)
}

func New(scyllaStorage ScyllaStorage, fdbStorage FDBStorage) *Service {
	return &Service{
		scyllaStorage: scyllaStorage,
		fdbStorage:    fdbStorage,
	}
}
