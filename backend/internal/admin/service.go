package admin

import (
	"context"
	"fmt"
)

const dashboardListLimit = 10

type Store interface {
	Stats(ctx context.Context) (Stats, error)
	RecentUsers(ctx context.Context, limit int32) ([]User, error)
	RecentRooms(ctx context.Context, limit int32) ([]Room, error)
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

type Dashboard struct {
	Stats       Stats  `json:"stats"`
	RecentUsers []User `json:"recent_users"`
	RecentRooms []Room `json:"recent_rooms"`
}

type Stats struct {
	Users    int64 `json:"users"`
	Rooms    int64 `json:"rooms"`
	Messages int64 `json:"messages"`
}

type User struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
	IsAdmin   bool   `json:"is_admin"`
}

type Room struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedBy string `json:"created_by"`
	CreatedAt string `json:"created_at"`
}

func (s *Service) Dashboard(ctx context.Context) (Dashboard, error) {
	stats, err := s.store.Stats(ctx)
	if err != nil {
		return Dashboard{}, fmt.Errorf("get admin dashboard stats: %w", err)
	}
	users, err := s.store.RecentUsers(ctx, dashboardListLimit)
	if err != nil {
		return Dashboard{}, fmt.Errorf("list recent admin dashboard users: %w", err)
	}
	rooms, err := s.store.RecentRooms(ctx, dashboardListLimit)
	if err != nil {
		return Dashboard{}, fmt.Errorf("list recent admin dashboard rooms: %w", err)
	}

	return Dashboard{Stats: stats, RecentUsers: users, RecentRooms: rooms}, nil
}
