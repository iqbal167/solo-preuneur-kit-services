package http

import (
	"context"
	"net/http"
	"strings"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/service"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/router"
)

type contextKey string

const UserContextKey contextKey = "user"

type AuthMiddleware struct {
	authService *service.AuthService
}

func NewAuthMiddleware(authService *service.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}

func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := m.extractTokenFromHeader(r)
		if token == "" {
			router.Response.JSONError(w, r, http.StatusUnauthorized, "Authorization token required")
			return
		}

		user, err := m.authService.GetUserFromToken(r.Context(), token)
		if err != nil {
			router.Response.JSONError(w, r, http.StatusUnauthorized, "Invalid or expired token")
			return
		}

		// Add user to context
		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := m.extractTokenFromHeader(r)
		if token != "" {
			user, err := m.authService.GetUserFromToken(r.Context(), token)
			if err == nil {
				ctx := context.WithValue(r.Context(), UserContextKey, user)
				r = r.WithContext(ctx)
			}
		}

		next.ServeHTTP(w, r)
	})
}

func (m *AuthMiddleware) extractTokenFromHeader(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}

	return parts[1]
}
