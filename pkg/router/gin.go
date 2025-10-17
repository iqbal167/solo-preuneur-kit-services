package router

import (
	"net/http"
)

// GinRouter implements Router interface using Gin (placeholder)
type GinRouter struct {
	// gin.Engine would go here when implemented
}

// NewGinRouter creates a new Gin router
func NewGinRouter() *GinRouter {
	// TODO: Implement when Gin is needed
	panic("Gin router not implemented yet")
}

// ServeHTTP implements http.Handler
func (r *GinRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// TODO: Implement
}

// GET registers a GET route
func (r *GinRouter) GET(pattern string, handler http.HandlerFunc) {
	// TODO: Implement
}

// POST registers a POST route
func (r *GinRouter) POST(pattern string, handler http.HandlerFunc) {
	// TODO: Implement
}

// PUT registers a PUT route
func (r *GinRouter) PUT(pattern string, handler http.HandlerFunc) {
	// TODO: Implement
}

// DELETE registers a DELETE route
func (r *GinRouter) DELETE(pattern string, handler http.HandlerFunc) {
	// TODO: Implement
}

// PATCH registers a PATCH route
func (r *GinRouter) PATCH(pattern string, handler http.HandlerFunc) {
	// TODO: Implement
}

// OPTIONS registers an OPTIONS route
func (r *GinRouter) OPTIONS(pattern string, handler http.HandlerFunc) {
	// TODO: Implement
}

// HEAD registers a HEAD route
func (r *GinRouter) HEAD(pattern string, handler http.HandlerFunc) {
	// TODO: Implement
}

// Use adds middleware
func (r *GinRouter) Use(middleware func(http.Handler) http.Handler) {
	// TODO: Implement
}

// URLParam extracts URL parameter
func (r *GinRouter) URLParam(req *http.Request, key string) string {
	// TODO: Implement
	return ""
}

// Group creates a route group
func (r *GinRouter) Group(pattern string, fn func(RouteGroup)) {
	// TODO: Implement
}
