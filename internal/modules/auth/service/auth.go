package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/domain"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/shared/errors"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/shared/events"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type AuthService struct {
	userRepo   domain.UserRepository
	jwtService *JWTService
	eventBus   events.EventBus
}

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name" validate:"required,min=2"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func NewAuthService(userRepo domain.UserRepository, jwtService *JWTService, eventBus events.EventBus) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		jwtService: jwtService,
		eventBus:   eventBus,
	}
}

func (s *AuthService) Register(ctx context.Context, req *RegisterRequest) (*domain.TokenPair, error) {
	tracer := otel.Tracer("auth-service")
	ctx, span := tracer.Start(ctx, "auth.service.register",
		trace.WithAttributes(
			attribute.String("service", "auth"),
			attribute.String("operation", "register"),
			attribute.String("user.email", req.Email),
		),
	)
	defer span.End()

	// Check if user already exists
	span.AddEvent("checking existing user")
	existingUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		span.SetStatus(codes.Error, "email already registered")
		return nil, errors.NewValidationError("email already registered", nil)
	}

	// Create new user
	span.AddEvent("creating new user")
	user := &domain.User{
		ID:        uuid.New().String(),
		Email:     req.Email,
		Name:      req.Name,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	span.SetAttributes(attribute.String("user.id", user.ID))

	if hashErr := user.HashPassword(req.Password); hashErr != nil {
		span.RecordError(hashErr)
		span.SetStatus(codes.Error, "failed to hash password")
		return nil, errors.NewInternalError("failed to hash password")
	}

	span.AddEvent("saving user to database")
	if createErr := s.userRepo.Create(ctx, user); createErr != nil {
		span.RecordError(createErr)
		span.SetStatus(codes.Error, "failed to create user")
		return nil, errors.NewInternalError("failed to create user")
	}

	// Generate tokens
	span.AddEvent("generating tokens")
	tokens, tokenErr := s.jwtService.GenerateTokenPair(ctx, user)
	if tokenErr != nil {
		span.RecordError(tokenErr)
		span.SetStatus(codes.Error, "failed to generate tokens")
		return nil, errors.NewInternalError("failed to generate tokens")
	}

	// Publish user created event
	span.AddEvent("publishing user created event")
	event := events.NewEvent(events.UserCreated, map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
		"name":    user.Name,
	})
	s.eventBus.Publish(ctx, event)

	span.SetStatus(codes.Ok, "registration successful")
	return tokens, nil
}

func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*domain.TokenPair, error) {
	tracer := otel.Tracer("auth-service")
	ctx, span := tracer.Start(ctx, "auth.service.login",
		trace.WithAttributes(
			attribute.String("service", "auth"),
			attribute.String("operation", "login"),
			attribute.String("user.email", req.Email),
		),
	)
	defer span.End()

	span.AddEvent("fetching user by email")
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		span.SetStatus(codes.Error, "invalid credentials")
		return nil, errors.NewValidationError("invalid credentials", nil)
	}

	span.SetAttributes(attribute.String("user.id", user.ID))

	if !user.IsActive {
		span.SetStatus(codes.Error, "account inactive")
		return nil, errors.NewValidationError("account is inactive", nil)
	}

	span.AddEvent("validating password")
	if !user.CheckPassword(req.Password) {
		span.SetStatus(codes.Error, "invalid password")
		return nil, errors.NewValidationError("invalid credentials", nil)
	}

	span.AddEvent("generating tokens")
	tokens, tokenErr := s.jwtService.GenerateTokenPair(ctx, user)
	if tokenErr != nil {
		span.RecordError(tokenErr)
		span.SetStatus(codes.Error, "failed to generate tokens")
		return nil, errors.NewInternalError("failed to generate tokens")
	}

	span.SetStatus(codes.Ok, "login successful")
	return tokens, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, req *RefreshRequest) (*domain.TokenPair, error) {
	claims, err := s.jwtService.ValidateToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, errors.NewValidationError("invalid refresh token", nil)
	}

	user, userErr := s.userRepo.GetByID(ctx, claims.UserID)
	if userErr != nil {
		return nil, errors.NewValidationError("user not found", nil)
	}

	if !user.IsActive {
		return nil, errors.NewValidationError("account is inactive", nil)
	}

	// Revoke old refresh token
	if revokeErr := s.jwtService.RevokeRefreshToken(ctx, req.RefreshToken); revokeErr != nil {
		return nil, errors.NewInternalError("failed to revoke old token")
	}

	// Generate new token pair
	tokens, tokenErr := s.jwtService.GenerateTokenPair(ctx, user)
	if tokenErr != nil {
		return nil, errors.NewInternalError("failed to generate tokens")
	}

	return tokens, nil
}

func (s *AuthService) Logout(ctx context.Context, accessToken, refreshToken, userID string) error {
	// Revoke refresh token if provided
	if refreshToken != "" {
		if err := s.jwtService.RevokeRefreshToken(ctx, refreshToken); err != nil {
			return fmt.Errorf("failed to revoke refresh token: %w", err)
		}
	}

	return nil
}

func (s *AuthService) GetUserFromToken(ctx context.Context, tokenString string) (*domain.User, error) {
	claims, err := s.jwtService.ValidateToken(ctx, tokenString)
	if err != nil {
		return nil, errors.NewValidationError("invalid token", nil)
	}

	user, userErr := s.userRepo.GetByID(ctx, claims.UserID)
	if userErr != nil {
		return nil, errors.NewValidationError("user not found", nil)
	}

	return user, nil
}
