package auth

import (
	"time"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/repository/postgres"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/service"
	authHttp "github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/transport/http"
)

type Factory struct{}

func (f *Factory) Name() string {
	return "auth"
}

func (f *Factory) Create(deps *modules.Dependencies) (modules.Module, error) {
	// Get database connection
	db, err := deps.Storage.Database("postgres")
	if err != nil {
		return nil, err
	}

	// Create repositories
	userRepo := postgres.NewUserRepository(db)
	refreshTokenRepo := postgres.NewRefreshTokenRepository(db)

	// Create JWT service
	jwtService := service.NewJWTService(
		deps.Config.JWT.Secret,
		15*time.Minute, // Access token TTL
		7*24*time.Hour, // Refresh token TTL (7 days)
		refreshTokenRepo,
	)

	// Create auth service
	authService := service.NewAuthService(userRepo, jwtService, deps.EventBus)

	// Create handlers
	authHandler := authHttp.NewAuthHandler(authService)
	authMiddleware := authHttp.NewAuthMiddleware(authService)

	return &Module{
		handler:    authHandler,
		middleware: authMiddleware,
	}, nil
}
