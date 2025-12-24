package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type PriorityHTTPClient struct {
	ServerURL string `envconfig:"PRIORITY_SERVER_URL" required:"true"`
}

type Config struct {
	HTTPServerListenPort  int           `envconfig:"HTTP_SERVER_LISTEN_PORT" default:"8010"`
	PostgresURL           string        `envconfig:"POSTGRES_URL"`
	RequeueTimeoutSeconds time.Duration `envconfig:"REQUEUE_TIMEOUT" required:"true" default:"1s"`
	RequeueBatch          int           `envconfig:"REQUEUE_BATCH" required:"true" default:"100"`
	MessageSizeBytes      int           `envconfig:"MESSAGE_SIZE_BYTES" required:"true" default:"4096"`
	PriorityHTTPClient    PriorityHTTPClient
}

func FromEnv() (*Config, error) {
	cfg := new(Config)

	if err := envconfig.Process("", cfg); err != nil {
		return nil, fmt.Errorf("error while parse env config | %w", err)
	}

	return cfg, nil
}
