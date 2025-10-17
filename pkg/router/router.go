package router

import (
	"net/http"
)

// Router defines the main router interface
type Router interface {
	RouteGroup
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

// RouteGroup abstracts router functionality needed by modules
type RouteGroup interface {
	GET(pattern string, handler http.HandlerFunc)
	POST(pattern string, handler http.HandlerFunc)
	PUT(pattern string, handler http.HandlerFunc)
	DELETE(pattern string, handler http.HandlerFunc)
	PATCH(pattern string, handler http.HandlerFunc)
	OPTIONS(pattern string, handler http.HandlerFunc)
	HEAD(pattern string, handler http.HandlerFunc)

	Group(pattern string, fn func(RouteGroup))
	Use(middleware func(http.Handler) http.Handler)
	URLParam(r *http.Request, key string) string
}

// RouteRegistrar defines interface for registering module routes
type RouteRegistrar interface {
	RegisterRoutes(router RouteGroup)
}
