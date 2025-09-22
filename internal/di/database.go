package di

import (
	"context"
	"github.com/redis/go-redis/v9"
	"log"
	"time"
)

// Database groups connections to external datastores.
const (
	initTimeout = 3 * time.Second
)

func (d *DI) GetRedis() redis.UniversalClient {
	if d.redis != nil {
		return d.redis
	}

	cfg := d.Config()

	rdb := redis.NewUniversalClient(&redis.UniversalOptions{ //nolint:exhaustruct
		Addrs:    []string{cfg.Redis.Address},
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), initTimeout)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal("can't ping redis:", err)
	}

	d.redis = rdb

	return d.redis
}
