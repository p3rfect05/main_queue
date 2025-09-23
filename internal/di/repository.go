package di

import (
	"priorityMQ/internal/repository/postgres"
	"priorityMQ/internal/repository/scylladb"
)

func (d *DI) GetMessageDataRepo() *scylladb.Storage {
	return scylladb.New(d.GetScyllaDB())
}

func (d *DI) GetMessagePriorityRepo() *postgres.Storage {
	return postgres.New(d.GetPgDatabase())
}
