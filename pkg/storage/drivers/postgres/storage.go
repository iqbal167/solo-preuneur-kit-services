package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/iqbal167/solo-preuneur-kit-services/pkg/storage"
	_ "github.com/lib/pq"
)

func init() {
	storage.RegisterStorage("postgres", func() storage.Storage {
		return &Storage{}
	})
}

type Storage struct {
	db *sql.DB
}

func (s *Storage) Type() storage.StorageType { return storage.TypeDatabase }
func (s *Storage) Name() string              { return "postgres" }

func (s *Storage) Connect(ctx context.Context, config *storage.Config) (interface{}, error) {
	sslmode := "disable"
	if ssl, ok := config.Options["sslmode"].(string); ok {
		sslmode = ssl
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.Username, config.Password, config.Database, sslmode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(config.MaxConns)
	db.SetMaxIdleConns(config.MinConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	s.db = db
	return db, nil
}

func (s *Storage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *Storage) HealthCheck(ctx context.Context) error {
	if s.db == nil {
		return fmt.Errorf("database connection not established")
	}
	return s.db.PingContext(ctx)
}
