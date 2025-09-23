package redis

import "github.com/redis/go-redis/v9"

type Storage struct {
	redisClient redis.UniversalClient
}

func New(redisClient redis.UniversalClient) *Storage {
	return &Storage{redisClient: redisClient}
	
}
