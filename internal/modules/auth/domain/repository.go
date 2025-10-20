package domain

import (
	"context"
	"time"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Basic CRUD operations (can use GORM)
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	Update(ctx context.Context, user *User) error

	// Complex operations (may need raw queries)
	GetByEmail(ctx context.Context, email string) (*User, error)

	// Advanced operations (raw queries recommended)
	GetActiveUsersWithStats(ctx context.Context, limit int) ([]User, error)
	BulkUpdateLastLogin(ctx context.Context, userIDs []string, loginTime time.Time) error
	GetUserWithComplexFilter(ctx context.Context, filters map[string]interface{}) ([]User, error)
	GetUserCountByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error)
}

// RefreshTokenRepository defines the interface for refresh token operations
type RefreshTokenRepository interface {
	Create(ctx context.Context, token *RefreshToken) error
	GetByToken(ctx context.Context, token string) (*RefreshToken, error)
	Delete(ctx context.Context, token string) error
	DeleteByUserID(ctx context.Context, userID string) error
	IsRevoked(ctx context.Context, jti string) (bool, error)
	RevokeByJTI(ctx context.Context, jti string) error
	RevokeAllByUserID(ctx context.Context, userID string) error
}
