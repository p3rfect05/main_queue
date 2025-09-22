package scylladb

import (
	"context"
	"github.com/scylladb/gocqlx/v3/table"
	"priorityMQ/internal/dto"
)

func (s *Storage) PostEntries(ctx context.Context, msgs ...dto.Message) error {
	if len(msgs) == 0 {
		return nil
	}
}
