package database

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	_ "github.com/iqbal167/solo-preuneur-kit-services/pkg/storage/drivers/postgres"

	"github.com/iqbal167/solo-preuneur-kit-services/pkg/storage"
	"gorm.io/gorm"
)

// Manager manages database connections with storage integration
type Manager struct {
	storage   *storage.Manager
	databases map[string]*sql.DB
	gormDBs   map[string]*gorm.DB
	mu        sync.RWMutex
}

// NewManager creates a new database manager
func NewManager() *Manager {
	return &Manager{
		storage:   storage.NewManager(),
		databases: make(map[string]*sql.DB),
		gormDBs:   make(map[string]*gorm.DB),
	}
}

// Setup configures and connects to a database
func (m *Manager) Setup(ctx context.Context, name string, config *storage.Config) error {
	// Add storage configuration
	if err := m.storage.AddStorage(name, "postgres", config); err != nil {
		return fmt.Errorf("failed to add storage %s: %w", name, err)
	}

	// Connect to storage
	if err := m.storage.Connect(ctx, name); err != nil {
		return fmt.Errorf("failed to connect to storage %s: %w", name, err)
	}

	// Get SQL database connection
	sqlDB, err := m.storage.Database(name)
	if err != nil {
		return fmt.Errorf("failed to get database connection %s: %w", name, err)
	}

	m.mu.Lock()
	m.databases[name] = sqlDB
	m.mu.Unlock()

	return nil
}

// DB returns SQL database connection
func (m *Manager) DB(name string) (*sql.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	db, exists := m.databases[name]
	if !exists {
		return nil, fmt.Errorf("database %s not found", name)
	}
	return db, nil
}

// Gorm returns GORM database instance
func (m *Manager) Gorm(name string) (*gorm.DB, error) {
	m.mu.RLock()
	gormDB, exists := m.gormDBs[name]
	m.mu.RUnlock()

	if exists {
		return gormDB, nil
	}

	// Create GORM instance if not exists
	sqlDB, err := m.DB(name)
	if err != nil {
		return nil, err
	}

	gormDB, err = NewGorm(sqlDB)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	m.gormDBs[name] = gormDB
	m.mu.Unlock()

	return gormDB, nil
}

// HealthCheck checks health of specific database
func (m *Manager) HealthCheck(ctx context.Context, name string) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	db, exists := m.databases[name]
	if !exists {
		return fmt.Errorf("database %s not found", name)
	}
	return db.PingContext(ctx)
}

// HealthCheckAll checks health of all databases
func (m *Manager) HealthCheckAll(ctx context.Context) map[string]error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	results := make(map[string]error)
	for name, db := range m.databases {
		results[name] = db.PingContext(ctx)
	}
	return results
}

// Close closes all database connections
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Close individual database connections
	for name, db := range m.databases {
		if err := db.Close(); err != nil {
			return fmt.Errorf("failed to close database %s: %w", name, err)
		}
	}

	// Close storage manager
	return m.storage.Close()
}

// Storage returns the underlying storage manager
func (m *Manager) Storage() *storage.Manager {
	return m.storage
}
