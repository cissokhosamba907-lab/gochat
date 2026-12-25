package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"

	"exemple.com/internal/auth"
	"exemple.com/internal/domain"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

type Store interface {
	Create(ctx context.Context, username, email, passwordHash string) (domain.User, error)
	GetByLogin(ctx context.Context, login string) (domain.User, error)
	GetByID(ctx context.Context, id string) (domain.User, error)
}

type Service struct {
	repo   Store
	tokens *auth.TokenManager
}

func NewService(repo Store, tokens *auth.TokenManager) *Service {
	return &Service{repo: repo, tokens: tokens}
}

type RegisterInput struct {
	Username string
	Email    string
	Password string
}

type LoginInput struct {
	Username   string
	Email      string
	Identifier string
	Password   string
}

type AuthResult struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (domain.User, error) {
	username := strings.TrimSpace(input.Username)
	email := strings.ToLower(strings.TrimSpace(input.Email))

	if !usernamePattern.MatchString(username) {
		return domain.User{}, domain.InvalidInput("username must be 3-32 characters using letters, digits or underscore")
	}
	if err := validateEmail(email); err != nil {
		return domain.User{}, err
	}
	if len(input.Password) < 8 {
		return domain.User{}, domain.InvalidInput("password must be at least 8 characters")
	}
	if len(input.Password) > auth.MaxPasswordLength {
		return domain.User{}, domain.InvalidInput("password must be at most 72 bytes")
	}

	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}
	created, err := s.repo.Create(ctx, username, email, hash)
	if err != nil {
		return domain.User{}, err
	}
	return created, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (AuthResult, error) {
	login := strings.TrimSpace(input.Email)
	if login == "" {
		login = strings.TrimSpace(input.Username)
	}
	if login == "" {
		login = strings.TrimSpace(input.Identifier)
	}
	if login == "" || input.Password == "" {
		return AuthResult{}, domain.InvalidInput("identifier and password are required")
	}
	if strings.Contains(login, "@") {
		login = strings.ToLower(login)
	}

	found, err := s.repo.GetByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return AuthResult{}, domain.Unauthorized("invalid credentials")
		}
		return AuthResult{}, err
	}
	if err := auth.ComparePassword(found.PasswordHash, input.Password); err != nil {
		return AuthResult{}, domain.Unauthorized("invalid credentials")
	}

	token, err := s.tokens.Generate(found.ID, found.Username)
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate token: %w", err)
	}
	return AuthResult{Token: token, User: found}, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (domain.User, error) {
	if strings.TrimSpace(id) == "" {
		return domain.User{}, domain.InvalidInput("user id is required")
	}
	return s.repo.GetByID(ctx, strings.TrimSpace(id))
}

func validateEmail(email string) error {
	if len(email) > 254 {
		return domain.InvalidInput("email is too long")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, "@") {
		return domain.InvalidInput("invalid email address")
	}
	return nil
}
