package di

import (
	"priorityMQ/internal/repository/redis"
	"priorityMQ/internal/repository/scylladb"
)

func (d *DI) GetMessageDataRepo() *scylladb.Storage {
	return scylladb.New(d.GetScyllaDB())
}

func (d *DI) GetMessagePriorityRepo() *redis.Storage {
	return redis.New(d.GetRedis())
}
