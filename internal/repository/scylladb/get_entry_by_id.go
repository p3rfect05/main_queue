package scylladb

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"priorityMQ/gen/scylladb_schema"
	"priorityMQ/internal/dto"
)

func (s *Storage) GetEntryById(ctx context.Context, id uuid.UUID) (dto.Message, error) {
	var message scylladb_schema.MessagesByIdStruct

	err := s.session.
		Query(scylladb_schema.MessagesById.Get()).
		WithContext(ctx).
		BindStruct(scylladb_schema.MessagesByIdStruct{
			MessageId: id,
		}).
		GetRelease(&message)

	if err != nil {
		return dto.Message{}, fmt.Errorf("error get entry by id from scylla: %w", err)
	}

	return dto.Message{
		Id:        message.MessageId,
		Priority:  int(message.Priority),
		CreatedAt: message.CreatedAt,
		Payload:   message.Payload,
	}, nil
}
