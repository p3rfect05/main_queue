package redis

import (
	"github.com/redis/go-redis/v9"
)

type Storage struct {
	redis redis.UniversalClient
}

func New(redis redis.UniversalClient) *Storage {
	return &Storage{
		redis: redis,
	}
}
