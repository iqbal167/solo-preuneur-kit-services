package router

import (
	"fmt"
	"net/http"
)

// RouterType defines supported router types
type RouterType string

const (
	RouterTypeChi  RouterType = "chi"
	RouterTypeGin  RouterType = "gin"
	RouterTypeEcho RouterType = "echo"
)

// Config holds router configuration
type Config struct {
	Type RouterType
}

// Factory creates routers based on type
type Factory struct{}

// NewFactory creates a new router factory
func NewFactory() *Factory {
	return &Factory{}
}

// Create creates a router based on config
func (f *Factory) Create(config *Config) (Router, error) {
	switch config.Type {
	case RouterTypeChi:
		return NewChiRouter(), nil
	case RouterTypeGin:
		return NewGinRouter(), nil
	case RouterTypeEcho:
		return NewEchoRouter(), nil
	default:
		return nil, fmt.Errorf("unsupported router type: %s", config.Type)
	}
}

// CreateDefault creates default router (Chi)
func (f *Factory) CreateDefault() Router {
	router, _ := f.Create(&Config{Type: RouterTypeChi})
	return router
}

// Middleware defines common middleware interface
type Middleware func(http.Handler) http.Handler

// CommonMiddleware provides common middleware implementations
type CommonMiddleware struct{}

// Logger returns a logging middleware
func (m *CommonMiddleware) Logger() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Basic logging - can be enhanced
			next.ServeHTTP(w, r)
		})
	}
}

// Recoverer returns a panic recovery middleware
func (m *CommonMiddleware) Recoverer() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
