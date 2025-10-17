package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/domain"
)

type RefreshTokenRepository struct {
	db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, token *domain.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (user_id, token_jti, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	now := time.Now()
	token.CreatedAt = now
	token.UpdatedAt = now

	return r.db.QueryRowContext(ctx, query,
		token.UserID, token.TokenJTI, token.ExpiresAt,
		token.CreatedAt, token.UpdatedAt).Scan(&token.ID)
}

func (r *RefreshTokenRepository) GetByJTI(ctx context.Context, jti string) (*domain.RefreshToken, error) {
	query := `
		SELECT id, user_id, token_jti, is_revoked, expires_at, created_at, updated_at
		FROM refresh_tokens WHERE token_jti = $1`

	token := &domain.RefreshToken{}
	err := r.db.QueryRowContext(ctx, query, jti).Scan(
		&token.ID, &token.UserID, &token.TokenJTI, &token.IsRevoked,
		&token.ExpiresAt, &token.CreatedAt, &token.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return token, err
}

func (r *RefreshTokenRepository) RevokeByJTI(ctx context.Context, jti string) error {
	query := `
		UPDATE refresh_tokens 
		SET is_revoked = TRUE, updated_at = $1
		WHERE token_jti = $2`

	_, err := r.db.ExecContext(ctx, query, time.Now(), jti)
	return err
}

func (r *RefreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID string) error {
	query := `
		UPDATE refresh_tokens 
		SET is_revoked = TRUE, updated_at = $1
		WHERE user_id = $2 AND is_revoked = FALSE`

	_, err := r.db.ExecContext(ctx, query, time.Now(), userID)
	return err
}

func (r *RefreshTokenRepository) CleanupExpired(ctx context.Context) error {
	query := `DELETE FROM refresh_tokens WHERE expires_at < $1`
	_, err := r.db.ExecContext(ctx, query, time.Now())
	return err
}

func (r *RefreshTokenRepository) IsRevoked(ctx context.Context, jti string) (bool, error) {
	query := `
		SELECT is_revoked 
		FROM refresh_tokens 
		WHERE token_jti = $1 AND expires_at > $2`

	var isRevoked bool
	err := r.db.QueryRowContext(ctx, query, jti, time.Now()).Scan(&isRevoked)
	if err == sql.ErrNoRows {
		return true, nil // Token not found = considered revoked
	}
	return isRevoked, err
}
