package user

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"exemple.com/internal/db"
	"exemple.com/internal/domain"
)

type Repository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) Create(ctx context.Context, username, email, passwordHash string) (domain.User, error) {
	row, err := r.queries.CreateUser(ctx, db.CreateUserParams{
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return domain.User{}, domain.Conflict("username or email already exists")
		}
		return domain.User{}, fmt.Errorf("insert user: %w", err)
	}
	return toDomainUser(row), nil
}

func (r *Repository) GetByLogin(ctx context.Context, login string) (domain.User, error) {
	row, err := r.queries.GetUserByLogin(ctx, login)
	if err != nil {
		if db.IsNotFound(err) {
			return domain.User{}, domain.NotFound("user not found")
		}
		return domain.User{}, fmt.Errorf("select user by login: %w", err)
	}
	return toDomainUser(row), nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (domain.User, error) {
	userID, err := uuid.Parse(id)
	if err != nil {
		return domain.User{}, domain.InvalidInput("invalid user id")
	}
	row, err := r.queries.GetUserByID(ctx, userID)
	if err != nil {
		if db.IsNotFound(err) {
			return domain.User{}, domain.NotFound("user not found")
		}
		return domain.User{}, fmt.Errorf("select user by id: %w", err)
	}
	return toDomainUser(row), nil
}

func (r *Repository) SetAdminByLogin(ctx context.Context, login string, isAdmin bool) (string, error) {
	row, err := r.queries.SetUserAdminByLogin(ctx, db.SetUserAdminByLoginParams{
		Login:   login,
		IsAdmin: isAdmin,
	})
	if err != nil {
		if db.IsNotFound(err) {
			return "", domain.NotFound("user not found")
		}
		return "", fmt.Errorf("update user admin status: %w", err)
	}
	return row.Username, nil
}

func toDomainUser(row db.User) domain.User {
	return domain.User{
		ID:           row.ID.String(),
		Username:     row.Username,
		Email:        row.Email,
		PasswordHash: row.PasswordHash,
		IsAdmin:      row.IsAdmin,
		CreatedAt:    row.CreatedAt,
	}
}
