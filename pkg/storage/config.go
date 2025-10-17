package storage

import "time"

type Config struct {
	// Connection
	Host     string `json:"host"`
	Port     string `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Database string `json:"database"`

	// Connection Pool
	MaxConns        int           `json:"max_conns"`
	MinConns        int           `json:"min_conns"`
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime"`
	ConnTimeout     time.Duration `json:"conn_timeout"`

	// Storage-specific options
	Options map[string]interface{} `json:"options"`
}

func DefaultConfig() *Config {
	return &Config{
		MaxConns:        25,
		MinConns:        5,
		ConnMaxLifetime: 5 * time.Minute,
		ConnTimeout:     30 * time.Second,
		Options:         make(map[string]interface{}),
	}
}
