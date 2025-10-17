package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/domain"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/shared/errors"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/shared/events"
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
	// Check if user already exists
	existingUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, errors.NewValidationError("email already registered", nil)
	}

	// Create new user
	user := &domain.User{
		ID:        uuid.New().String(),
		Email:     req.Email,
		Name:      req.Name,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if hashErr := user.HashPassword(req.Password); hashErr != nil {
		return nil, errors.NewInternalError("failed to hash password")
	}

	if createErr := s.userRepo.Create(ctx, user); createErr != nil {
		return nil, errors.NewInternalError("failed to create user")
	}

	// Generate tokens
	tokens, tokenErr := s.jwtService.GenerateTokenPair(ctx, user)
	if tokenErr != nil {
		return nil, errors.NewInternalError("failed to generate tokens")
	}

	// Publish user created event
	event := events.NewEvent(events.UserCreated, map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
		"name":    user.Name,
	})
	s.eventBus.Publish(ctx, event)

	return tokens, nil
}

func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*domain.TokenPair, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.NewValidationError("invalid credentials", nil)
	}

	if !user.IsActive {
		return nil, errors.NewValidationError("account is inactive", nil)
	}

	if !user.CheckPassword(req.Password) {
		return nil, errors.NewValidationError("invalid credentials", nil)
	}

	tokens, tokenErr := s.jwtService.GenerateTokenPair(ctx, user)
	if tokenErr != nil {
		return nil, errors.NewInternalError("failed to generate tokens")
	}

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
