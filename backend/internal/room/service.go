package room

import (
	"context"
	"strings"
	"unicode/utf8"

	"exemple.com/internal/domain"
)

type Store interface {
	Create(ctx context.Context, name, createdBy string) (domain.Room, error)
	List(ctx context.Context) ([]domain.Room, error)
	GetByID(ctx context.Context, id string) (domain.Room, error)
}

type Service struct {
	repo Store
}

func NewService(repo Store) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, userID, name string) (domain.Room, error) {
	name = strings.TrimSpace(name)
	length := utf8.RuneCountInString(name)
	if length < 3 || length > 64 {
		return domain.Room{}, domain.InvalidInput("room name must be between 3 and 64 characters")
	}
	return s.repo.Create(ctx, name, userID)
}

func (s *Service) List(ctx context.Context) ([]domain.Room, error) {
	return s.repo.List(ctx)
}

func (s *Service) GetByID(ctx context.Context, id string) (domain.Room, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Room{}, domain.InvalidInput("room id is required")
	}
	return s.repo.GetByID(ctx, id)
}
