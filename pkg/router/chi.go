package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// ChiRouter implements Router interface using Chi
type ChiRouter struct {
	router chi.Router
}

// NewChiRouter creates a new Chi router
func NewChiRouter() *ChiRouter {
	return &ChiRouter{
		router: chi.NewRouter(),
	}
}

// ServeHTTP implements http.Handler
func (r *ChiRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.router.ServeHTTP(w, req)
}

// GET registers a GET route
func (r *ChiRouter) GET(pattern string, handler http.HandlerFunc) {
	r.router.Get(pattern, handler)
}

// POST registers a POST route
func (r *ChiRouter) POST(pattern string, handler http.HandlerFunc) {
	r.router.Post(pattern, handler)
}

// PUT registers a PUT route
func (r *ChiRouter) PUT(pattern string, handler http.HandlerFunc) {
	r.router.Put(pattern, handler)
}

// DELETE registers a DELETE route
func (r *ChiRouter) DELETE(pattern string, handler http.HandlerFunc) {
	r.router.Delete(pattern, handler)
}

// PATCH registers a PATCH route
func (r *ChiRouter) PATCH(pattern string, handler http.HandlerFunc) {
	r.router.Patch(pattern, handler)
}

// OPTIONS registers an OPTIONS route
func (r *ChiRouter) OPTIONS(pattern string, handler http.HandlerFunc) {
	r.router.Options(pattern, handler)
}

// HEAD registers a HEAD route
func (r *ChiRouter) HEAD(pattern string, handler http.HandlerFunc) {
	r.router.Head(pattern, handler)
}

// Use adds middleware
func (r *ChiRouter) Use(middleware func(http.Handler) http.Handler) {
	r.router.Use(middleware)
}

// URLParam extracts URL parameter
func (r *ChiRouter) URLParam(req *http.Request, key string) string {
	return chi.URLParam(req, key)
}

// Group creates a route group
func (r *ChiRouter) Group(pattern string, fn func(RouteGroup)) {
	r.router.Route(pattern, func(subRouter chi.Router) {
		adapter := &ChiRouter{router: subRouter}
		fn(adapter)
	})
}
