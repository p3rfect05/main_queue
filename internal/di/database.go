package di

import (
	"context"
	"fmt"
	"github.com/gocql/gocql"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/scylladb/gocqlx/v3"
	"log"
	"time"
)

// Database groups connections to external datastores.
const (
	initTimeout = 3 * time.Second
)

func (d *DI) GetPgDatabase() *pgxpool.Pool {
	if d.pgConn != nil {
		return d.pgConn
	}

	ctx, cancel := context.WithTimeout(context.Background(), initTimeout)
	defer cancel()

	cfg, err := pgxpool.ParseConfig(d.Config().PostgresURL)
	if err != nil {
		panic(fmt.Errorf("parse main database url: %w", err))
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		panic(fmt.Errorf("create main pgx pool: %w", err))
	}

	if err = pool.Ping(ctx); err != nil {
		panic(fmt.Errorf("ping main database: %w", err))
	}

	d.pgConn = pool

	return d.pgConn
}

func (d *DI) GetScyllaDB() *gocqlx.Session {
	if d.scyllaDBSession != nil {
		return d.scyllaDBSession
	}
	cluster := gocql.NewCluster(d.Config().ScyllaDBHosts...)
	// Wrap session on creation, gocqlx session embeds gocql.Session pointer.
	session, err := gocqlx.WrapSession(cluster.CreateSession())

	if err != nil {
		log.Fatal(fmt.Errorf("create scylla session: %w", err))
	}

	d.scyllaDBSession = &session

	return d.scyllaDBSession
}
