package message

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"exemple.com/internal/domain"
)

const (
	DefaultLimit     = 50
	MaxLimit         = 100
	MaxContentLength = 2000
)

type Store interface {
	Create(ctx context.Context, roomID, userID, content string) (domain.Message, error)
	ListByRoom(ctx context.Context, roomID string, limit int32) ([]domain.Message, error)
	ListByRoomBefore(ctx context.Context, roomID string, before time.Time, limit int32) ([]domain.Message, error)
}

type RoomGetter interface {
	GetByID(ctx context.Context, id string) (domain.Room, error)
}

type Service struct {
	repo  Store
	rooms RoomGetter
}

func NewService(repo Store, rooms RoomGetter) *Service {
	return &Service{repo: repo, rooms: rooms}
}

func (s *Service) Create(ctx context.Context, roomID, userID, content string) (domain.Message, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return domain.Message{}, domain.InvalidInput("message content must not be empty")
	}
	if utf8.RuneCountInString(content) > MaxContentLength {
		return domain.Message{}, domain.InvalidInput("message content must be at most 2000 characters")
	}
	return s.repo.Create(ctx, roomID, userID, content)
}

func (s *Service) List(ctx context.Context, roomID string, before *time.Time, limit int) ([]domain.Message, error) {
	if limit < 1 || limit > MaxLimit {
		return nil, domain.InvalidInput("limit must be between 1 and 100")
	}
	if _, err := s.rooms.GetByID(ctx, roomID); err != nil {
		return nil, err
	}
	if before != nil {
		return s.repo.ListByRoomBefore(ctx, roomID, *before, int32(limit))
	}
	return s.repo.ListByRoom(ctx, roomID, int32(limit))
}
