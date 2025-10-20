package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth/domain"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	tracer := otel.Tracer("auth-repository")
	ctx, span := tracer.Start(ctx, "auth.repository.create_user",
		trace.WithAttributes(
			attribute.String("repository", "user"),
			attribute.String("operation", "create"),
			attribute.String("user.id", user.ID),
			attribute.String("user.email", user.Email),
		),
	)
	defer span.End()

	query := `
		INSERT INTO users (id, email, password, name, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	span.AddEvent("executing insert query")
	_, err := r.db.ExecContext(ctx, query,
		user.ID, user.Email, user.Password, user.Name,
		user.IsActive, user.CreatedAt, user.UpdatedAt)

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to create user")
		return err
	}

	span.SetStatus(codes.Ok, "user created successfully")
	return nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	tracer := otel.Tracer("auth-repository")
	ctx, span := tracer.Start(ctx, "auth.repository.get_user_by_email",
		trace.WithAttributes(
			attribute.String("repository", "user"),
			attribute.String("operation", "get_by_email"),
			attribute.String("user.email", email),
		),
	)
	defer span.End()

	query := `
		SELECT id, email, password, name, is_active, created_at, updated_at
		FROM users WHERE email = $1`

	span.AddEvent("executing select query")
	user := &domain.User{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.Password, &user.Name,
		&user.IsActive, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		span.SetStatus(codes.Ok, "user not found")
		return nil, nil
	}

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to get user")
		return nil, err
	}

	span.SetAttributes(attribute.String("user.id", user.ID))
	span.SetStatus(codes.Ok, "user found")
	return user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	query := `
		SELECT id, email, password, name, is_active, created_at, updated_at
		FROM users WHERE id = $1`

	user := &domain.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Email, &user.Password, &user.Name,
		&user.IsActive, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return user, err
}

func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	query := `
		UPDATE users 
		SET email = $2, password = $3, name = $4, is_active = $5, updated_at = $6
		WHERE id = $1`

	user.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query,
		user.ID, user.Email, user.Password, user.Name,
		user.IsActive, user.UpdatedAt)

	return err
}
