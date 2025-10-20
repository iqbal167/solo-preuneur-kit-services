package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/domain"
	"gorm.io/gorm"
)

// UserRepository implements domain.UserRepository with both GORM and raw SQL
type UserRepository struct {
	db   *sql.DB
	gorm *gorm.DB
}

// NewUserRepository creates a new user repository with both raw DB and GORM
func NewUserRepository(db *sql.DB, gormDB *gorm.DB) *UserRepository {
	return &UserRepository{
		db:   db,
		gorm: gormDB,
	}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	return r.gorm.WithContext(ctx).Create(user).Error
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.gorm.WithContext(ctx).Where("email = ?", email).First(&user).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &user, err
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	err := r.gorm.WithContext(ctx).Where("id = ?", id).First(&user).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &user, err
}

func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	user.UpdatedAt = time.Now()
	return r.gorm.WithContext(ctx).Save(user).Error
}

func (r *UserRepository) GetActiveUsersWithStats(ctx context.Context, limit int) ([]domain.User, error) {
	query := `SELECT id, email, password, name, is_active, created_at, updated_at
			  FROM users WHERE is_active = true AND created_at > NOW() - INTERVAL '30 days'
			  ORDER BY created_at DESC LIMIT $1`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		err := rows.Scan(&user.ID, &user.Email, &user.Password, &user.Name,
			&user.IsActive, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *UserRepository) BulkUpdateLastLogin(ctx context.Context, userIDs []string, loginTime time.Time) error {
	if len(userIDs) == 0 {
		return nil
	}

	query := `UPDATE users SET updated_at = $1 WHERE id = ANY($2)`
	_, err := r.db.ExecContext(ctx, query, loginTime, userIDs)
	return err
}

func (r *UserRepository) GetUserWithComplexFilter(ctx context.Context, filters map[string]interface{}) ([]domain.User, error) {
	query := `SELECT id, email, password, name, is_active, created_at, updated_at FROM users WHERE 1=1`
	args := []interface{}{}
	argIndex := 1

	if email, ok := filters["email"]; ok {
		query += fmt.Sprintf(" AND email ILIKE $%d", argIndex)
		args = append(args, "%"+email.(string)+"%")
		argIndex++
	}

	if isActive, ok := filters["is_active"]; ok {
		query += fmt.Sprintf(" AND is_active = $%d", argIndex)
		args = append(args, isActive)
		argIndex++
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		err := rows.Scan(&user.ID, &user.Email, &user.Password, &user.Name,
			&user.IsActive, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *UserRepository) GetUserCountByDateRange(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	query := `SELECT COUNT(*) FROM users WHERE created_at >= $1 AND created_at <= $2 AND is_active = true`

	var count int64
	err := r.db.QueryRowContext(ctx, query, startDate, endDate).Scan(&count)
	return count, err
}

// RefreshTokenRepository implements domain.RefreshTokenRepository
type RefreshTokenRepository struct {
	db   *sql.DB
	gorm *gorm.DB
}

// NewRefreshTokenRepository creates a new refresh token repository
func NewRefreshTokenRepository(db *sql.DB, gormDB *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{
		db:   db,
		gorm: gormDB,
	}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, token *domain.RefreshToken) error {
	return r.gorm.WithContext(ctx).Create(token).Error
}

func (r *RefreshTokenRepository) GetByToken(ctx context.Context, token string) (*domain.RefreshToken, error) {
	var refreshToken domain.RefreshToken
	err := r.gorm.WithContext(ctx).Where("token_jti = ?", token).First(&refreshToken).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &refreshToken, err
}

func (r *RefreshTokenRepository) Delete(ctx context.Context, token string) error {
	return r.gorm.WithContext(ctx).Where("token_jti = ?", token).Delete(&domain.RefreshToken{}).Error
}

func (r *RefreshTokenRepository) DeleteByUserID(ctx context.Context, userID string) error {
	return r.gorm.WithContext(ctx).Where("user_id = ?", userID).Delete(&domain.RefreshToken{}).Error
}

func (r *RefreshTokenRepository) IsRevoked(ctx context.Context, jti string) (bool, error) {
	query := `SELECT is_revoked FROM refresh_tokens WHERE token_jti = $1 AND expires_at > $2`

	var isRevoked bool
	err := r.db.QueryRowContext(ctx, query, jti, time.Now()).Scan(&isRevoked)
	if err == sql.ErrNoRows {
		return true, nil // Token not found = considered revoked
	}
	return isRevoked, err
}

func (r *RefreshTokenRepository) RevokeByJTI(ctx context.Context, jti string) error {
	return r.gorm.WithContext(ctx).Model(&domain.RefreshToken{}).
		Where("token_jti = ?", jti).
		Updates(map[string]interface{}{
			"is_revoked": true,
			"updated_at": time.Now(),
		}).Error
}

func (r *RefreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID string) error {
	return r.gorm.WithContext(ctx).Model(&domain.RefreshToken{}).
		Where("user_id = ? AND is_revoked = ?", userID, false).
		Updates(map[string]interface{}{
			"is_revoked": true,
			"updated_at": time.Now(),
		}).Error
}
