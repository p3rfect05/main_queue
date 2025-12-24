package di

import (
	"main_queue/internal/repository/postgres"
	"main_queue/internal/repository/priority_client"
)

func (d *DI) GetPostgresStorage() *postgres.Storage {
	return postgres.NewStorage(d.GetPgDatabase())
}

func (d *DI) GetPriorityStorage() *priority_client.Client {
	return priority_client.New(d.GetHTTPPriorityClient())
}
