package storage

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	redis "github.com/redis/go-redis/v9"
)

type Manager struct {
	storages map[string]interface{}
	configs  map[string]*Config
	mu       sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		storages: make(map[string]interface{}),
		configs:  make(map[string]*Config),
	}
}

// AddStorage registers a storage configuration
func (m *Manager) AddStorage(name, driver string, config *Config) error {
	_, err := GetStorage(driver)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	config.Options["driver"] = driver
	m.configs[name] = config
	return nil
}

// Connect connects to a specific storage
func (m *Manager) Connect(ctx context.Context, name string) error {
	m.mu.RLock()
	config, exists := m.configs[name]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("storage %s not configured", name)
	}

	// Get storage driver
	driver, ok := config.Options["driver"].(string)
	if !ok {
		return fmt.Errorf("invalid driver type for storage %s", name)
	}

	storage, err := GetStorage(driver)
	if err != nil {
		return err
	}

	// Connect
	conn, err := storage.Connect(ctx, config)
	if err != nil {
		return err
	}

	m.mu.Lock()
	m.storages[name] = conn
	m.mu.Unlock()

	return nil
}

// Get returns storage connection
func (m *Manager) Get(name string) (interface{}, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, exists := m.storages[name]
	if !exists {
		return nil, fmt.Errorf("storage %s not connected", name)
	}

	return conn, nil
}

// Database returns database connection
func (m *Manager) Database(name string) (*sql.DB, error) {
	conn, err := m.Get(name)
	if err != nil {
		return nil, err
	}

	db, ok := conn.(*sql.DB)
	if !ok {
		return nil, fmt.Errorf("%s is not a database connection", name)
	}

	return db, nil
}

// Redis returns redis connection
func (m *Manager) Redis(name string) (*redis.Client, error) {
	conn, err := m.Get(name)
	if err != nil {
		return nil, err
	}

	client, ok := conn.(*redis.Client)
	if !ok {
		return nil, fmt.Errorf("%s is not a redis connection", name)
	}

	return client, nil
}

// Close closes all connections
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, conn := range m.storages {
		if closer, ok := conn.(interface{ Close() error }); ok {
			if err := closer.Close(); err != nil {
				return fmt.Errorf("failed to close %s: %w", name, err)
			}
		}
	}

	return nil
}
