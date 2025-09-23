package scylladb

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"
	"priorityMQ/gen/scylladb_schema"
	"priorityMQ/internal/dto"
)

func (s *Storage) GetEntriesByIds(ctx context.Context, ids ...uuid.UUID) ([]dto.Message, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	g, ctx := errgroup.WithContext(ctx)

	g.SetLimit(1000)

	messages := make([]scylladb_schema.MessagesByIdStruct, len(ids))

	for i, id := range ids {
		id := id

		g.Go(func() error {
			return s.session.
				Query(scylladb_schema.MessagesById.Get()).
				WithContext(ctx).
				BindStruct(scylladb_schema.MessagesByIdStruct{
					MessageId: id,
				}).
				GetRelease(&messages[i])
		})
	}

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("error get entry by id from scylla: %w", err)
	}

	return lo.Map(messages, func(msg scylladb_schema.MessagesByIdStruct, _ int) dto.Message {
		return dto.Message{
			Id:        msg.MessageId,
			Payload:   msg.Payload,
			Priority:  int(msg.Priority),
			CreatedAt: msg.CreatedAt,
		}
	}), nil
}
