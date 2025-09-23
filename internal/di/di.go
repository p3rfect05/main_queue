package di

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/scylladb/gocqlx/v3"
	"go.uber.org/zap"
	"priorityMQ/internal/config"
)

// Container bundles application dependencies.
type DI struct {
	pgConn *pgxpool.Pool

	config *config.Config
	logger *zap.SugaredLogger

	scyllaDBSession *gocqlx.Session

	redis redis.UniversalClient

	// infra
	metricsShutdown func(context.Context) error
	tracerShutdown  func(context.Context) error
}

func New(ctx context.Context) *DI {
	container := &DI{} //nolint:exhaustruct

	return container
}

func (d *DI) Config() *config.Config {
	if d.config != nil {
		return d.config
	}

	cfg, err := config.FromEnv()
	if err != nil {
		panic(fmt.Errorf("get config from env: %w", err))
	}

	d.config = cfg

	return d.config
}

func (d *DI) Logger() *zap.SugaredLogger {
	if d.logger != nil {
		return d.logger
	}

	logger, err := zap.NewProduction()
	if err != nil {
		panic(fmt.Errorf("failed to create logger: %w", err))
	}
	d.logger = logger.Sugar()

	return d.logger
}
