package scylladb

import (
	"context"
	"fmt"
	"golang.org/x/sync/errgroup"
	"priorityMQ/gen/scylladb_schema"
	"priorityMQ/internal/dto"
)

func (s *Storage) PostEntries(ctx context.Context, msg ...dto.Message) error {
	if len(msg) == 0 {
		return fmt.Errorf("no messages to post")
	}

	g, ctx := errgroup.WithContext(ctx)

	g.SetLimit(1000)

	for _, m := range msg {
		m := m

		g.Go(func() error {
			return s.session.
				Query(scylladb_schema.MessagesById.Insert()).
				WithContext(ctx).
				BindStruct(scylladb_schema.MessagesByIdStruct{
					CreatedAt: m.CreatedAt,
					MessageId: m.Id,
					Payload:   m.Payload,
					Priority:  int32(m.Priority),
				}).
				ExecRelease()
		})
	}

	if err := g.Wait(); err != nil {
		return fmt.Errorf("error post entry to scylla: %w", err)
	}

	return nil
}
