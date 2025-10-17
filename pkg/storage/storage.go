package storage

import "context"

// Storage defines generic storage interface
type Storage interface {
	Type() StorageType
	Name() string
	Connect(ctx context.Context, config *Config) (interface{}, error)
	Close() error
	HealthCheck(ctx context.Context) error
}

type StorageType string

const (
	TypeDatabase StorageType = "database"
	TypeCache    StorageType = "cache"
	TypeQueue    StorageType = "queue"
	TypeSearch   StorageType = "search"
)

// StorageFunc allows function-based storage registration
type StorageFunc func() Storage
