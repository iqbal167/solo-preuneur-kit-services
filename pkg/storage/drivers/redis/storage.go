package redis

import (
	"context"
	"fmt"

	"github.com/iqbal167/solo-preuneur-kit-services/pkg/storage"
	redis "github.com/redis/go-redis/v9"
)

func init() {
	storage.RegisterStorage("redis", func() storage.Storage {
		return &Storage{}
	})
}

type Storage struct {
	client *redis.Client
}

func (s *Storage) Type() storage.StorageType { return storage.TypeCache }
func (s *Storage) Name() string              { return "redis" }

func (s *Storage) Connect(ctx context.Context, config *storage.Config) (interface{}, error) {
	opts := &redis.Options{
		Addr:         fmt.Sprintf("%s:%s", config.Host, config.Port),
		Username:     config.Username,
		Password:     config.Password,
		DB:           0,
		PoolSize:     config.MaxConns,
		MinIdleConns: config.MinConns,
	}

	if db, ok := config.Options["db"].(int); ok {
		opts.DB = db
	}

	client := redis.NewClient(opts)

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	s.client = client
	return client, nil
}

func (s *Storage) Close() error {
	if s.client != nil {
		return s.client.Close()
	}
	return nil
}

func (s *Storage) HealthCheck(ctx context.Context) error {
	if s.client != nil {
		return s.client.Ping(ctx).Err()
	}
	return fmt.Errorf("redis client not connected")
}
