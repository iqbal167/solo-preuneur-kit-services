package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/domain"
)

type JWTService struct {
	secretKey        []byte
	accessTokenTTL   time.Duration
	refreshTokenTTL  time.Duration
	refreshTokenRepo domain.RefreshTokenRepository
}

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	JTI    string `json:"jti"`
	jwt.RegisteredClaims
}

func NewJWTService(secretKey string, accessTTL, refreshTTL time.Duration, refreshTokenRepo domain.RefreshTokenRepository) *JWTService {
	return &JWTService{
		secretKey:        []byte(secretKey),
		accessTokenTTL:   accessTTL,
		refreshTokenTTL:  refreshTTL,
		refreshTokenRepo: refreshTokenRepo,
	}
}

func (j *JWTService) GenerateTokenPair(ctx context.Context, user *domain.User) (*domain.TokenPair, error) {
	accessJTI, err := j.generateJTI()
	if err != nil {
		return nil, err
	}

	refreshJTI, err := j.generateJTI()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	accessExp := now.Add(j.accessTokenTTL)
	refreshExp := now.Add(j.refreshTokenTTL)

	// Access token
	accessClaims := &Claims{
		UserID: user.ID,
		Email:  user.Email,
		Name:   user.Name,
		JTI:    accessJTI,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(accessExp),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   user.ID,
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString(j.secretKey)
	if err != nil {
		return nil, err
	}

	// Refresh token
	refreshClaims := &Claims{
		UserID: user.ID,
		Email:  user.Email,
		Name:   user.Name,
		JTI:    refreshJTI,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(refreshExp),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   user.ID,
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString(j.secretKey)
	if err != nil {
		return nil, err
	}

	// Store refresh token in database
	refreshTokenRecord := &domain.RefreshToken{
		UserID:    user.ID,
		TokenJTI:  refreshJTI,
		ExpiresAt: refreshExp,
	}

	if err := j.refreshTokenRepo.Create(ctx, refreshTokenRecord); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &domain.TokenPair{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresIn:    int64(j.accessTokenTTL.Seconds()),
	}, nil
}

func (j *JWTService) ValidateToken(ctx context.Context, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Check if refresh token is revoked (only for refresh tokens)
	if j.isRefreshToken(claims) {
		revoked, err := j.refreshTokenRepo.IsRevoked(ctx, claims.JTI)
		if err != nil {
			return nil, err
		}
		if revoked {
			return nil, fmt.Errorf("refresh token has been revoked")
		}
	}

	return claims, nil
}

func (j *JWTService) RevokeRefreshToken(ctx context.Context, tokenString string) error {
	claims, err := j.parseTokenClaims(tokenString)
	if err != nil {
		return err
	}

	return j.refreshTokenRepo.RevokeByJTI(ctx, claims.JTI)
}

func (j *JWTService) RevokeAllUserTokens(ctx context.Context, userID string) error {
	return j.refreshTokenRepo.RevokeAllByUserID(ctx, userID)
}

func (j *JWTService) parseTokenClaims(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return j.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

func (j *JWTService) isRefreshToken(claims *Claims) bool {
	// Refresh tokens have longer expiration
	return claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time) > j.accessTokenTTL
}

func (j *JWTService) generateJTI() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
