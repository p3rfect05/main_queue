package scylladb

import (
	"context"
	"fmt"
	"priorityMQ/gen/scylladb_schema"
	"priorityMQ/internal/dto"
)

func (s *Storage) PostEntry(ctx context.Context, msg dto.Message) error {
	err := s.session.
		Query(scylladb_schema.MessagesById.Insert()).
		WithContext(ctx).
		BindStruct(scylladb_schema.MessagesByIdStruct{
			CreatedAt: msg.CreatedAt,
			MessageId: msg.Id,
			Payload:   msg.Payload,
			Priority:  int32(msg.Priority),
		}).
		ExecRelease()

	if err != nil {
		return fmt.Errorf("error post entry to scylla: %w", err)
	}

	return nil
}
