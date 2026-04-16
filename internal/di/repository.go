package di

import (
	"main_queue/internal/repository/postgres"
)

func (d *DI) GetPostgresStorage() *postgres.Storage {
	return postgres.NewStorage(d.GetPgDatabase())
}
