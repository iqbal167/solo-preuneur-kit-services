package auth

import (
	"net/http"

	authHttp "github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/transport/http"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/router"
)

type Module struct {
	handler    *authHttp.AuthHandler
	middleware *authHttp.AuthMiddleware
}

func (m *Module) Name() string {
	return "auth"
}

func (m *Module) RegisterRoutes(r router.RouteGroup) {
	// Public routes
	r.POST("/auth/register", m.handler.Register)
	r.POST("/auth/login", m.handler.Login)
	r.POST("/auth/refresh", m.handler.RefreshToken)

	// Protected routes - convert middleware to http.HandlerFunc
	r.POST("/auth/logout", func(w http.ResponseWriter, req *http.Request) {
		m.middleware.RequireAuth(http.HandlerFunc(m.handler.Logout)).ServeHTTP(w, req)
	})
	r.GET("/auth/me", func(w http.ResponseWriter, req *http.Request) {
		m.middleware.RequireAuth(http.HandlerFunc(m.handler.Me)).ServeHTTP(w, req)
	})
}

func (m *Module) GetMiddleware() *authHttp.AuthMiddleware {
	return m.middleware
}
