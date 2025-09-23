package config

import (
	"fmt"
	"github.com/kelseyhightower/envconfig"
)

type RedisConfig struct {
	Address  string `envconfig:"REDIS_ADDRESS" default:"localhost:6379"`
	Password string `envconfig:"REDIS_PASSWORD" default:""`
	DB       int    `envconfig:"REDIS_DATABASE" default:"0"`
}

type Config struct {
	HTTPServerListenPort int `envconfig:"HTTP_SERVER_LISTEN_PORT" default:"8010"`
	Redis                RedisConfig
	ScyllaDBHosts        []string `envconfig:"SCYLLA_DB_HOSTS" default:"localhost"`
	PostgresURL          string   `envconfig:"POSTGRES_URL"`
}

func FromEnv() (*Config, error) {
	cfg := new(Config)

	if err := envconfig.Process("", cfg); err != nil {
		return nil, fmt.Errorf("error while parse env config | %w", err)
	}

	return cfg, nil
}
