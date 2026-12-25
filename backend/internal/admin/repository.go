package admin

import (
	"context"
	"fmt"
	"time"

	"exemple.com/internal/db"
)

type Repository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) Stats(ctx context.Context) (Stats, error) {
	row, err := r.queries.GetAdminStats(ctx)
	if err != nil {
		return Stats{}, fmt.Errorf("select admin dashboard stats: %w", err)
	}
	return Stats{Users: row.Users, Rooms: row.Rooms, Messages: row.Messages}, nil
}

func (r *Repository) RecentUsers(ctx context.Context, limit int32) ([]User, error) {
	rows, err := r.queries.ListRecentAdminUsers(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("select recent admin dashboard users: %w", err)
	}
	users := make([]User, 0, len(rows))
	for _, row := range rows {
		users = append(users, User{
			ID: row.ID.String(), Username: row.Username, Email: row.Email,
			CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano), IsAdmin: row.IsAdmin,
		})
	}
	return users, nil
}

func (r *Repository) RecentRooms(ctx context.Context, limit int32) ([]Room, error) {
	rows, err := r.queries.ListRecentAdminRooms(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("select recent admin dashboard rooms: %w", err)
	}
	rooms := make([]Room, 0, len(rows))
	for _, row := range rows {
		rooms = append(rooms, Room{
			ID: row.ID.String(), Name: row.Name, CreatedBy: row.CreatedBy,
			CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano),
		})
	}
	return rooms, nil
}
