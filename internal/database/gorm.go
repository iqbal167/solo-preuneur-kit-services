package database

import (
	"database/sql"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// GormConfig holds GORM configuration
type GormConfig struct {
	LogLevel logger.LogLevel
}

// DefaultGormConfig returns default GORM configuration
func DefaultGormConfig() *GormConfig {
	return &GormConfig{
		LogLevel: logger.Info,
	}
}

// NewGorm creates a GORM instance with default config
func NewGorm(db *sql.DB) (*gorm.DB, error) {
	return NewGormWithConfig(db, DefaultGormConfig())
}

// NewGormWithConfig creates GORM with custom config
func NewGormWithConfig(db *sql.DB, config *GormConfig) (*gorm.DB, error) {
	if config == nil {
		config = DefaultGormConfig()
	}

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(config.LogLevel),
	})

	if err != nil {
		return nil, fmt.Errorf("failed to initialize GORM: %w", err)
	}

	return gormDB, nil
}
