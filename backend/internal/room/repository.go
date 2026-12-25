package room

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

func (r *Repository) Create(ctx context.Context, name, createdBy string) (domain.Room, error) {
	userID, err := uuid.Parse(createdBy)
	if err != nil {
		return domain.Room{}, domain.InvalidInput("invalid user id")
	}
	row, err := r.queries.CreateRoom(ctx, db.CreateRoomParams{
		Name:      name,
		CreatedBy: userID,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return domain.Room{}, domain.Conflict("room name already exists")
		}
		if db.IsForeignKeyViolation(err) {
			return domain.Room{}, domain.Unauthorized("creating user does not exist")
		}
		return domain.Room{}, fmt.Errorf("insert room: %w", err)
	}
	return toDomainRoom(row), nil
}

func (r *Repository) List(ctx context.Context) ([]domain.Room, error) {
	rows, err := r.queries.ListRooms(ctx)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	rooms := make([]domain.Room, 0, len(rows))
	for _, row := range rows {
		rooms = append(rooms, toDomainRoom(row))
	}
	return rooms, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (domain.Room, error) {
	roomID, err := uuid.Parse(id)
	if err != nil {
		return domain.Room{}, domain.InvalidInput("invalid room id")
	}
	row, err := r.queries.GetRoomByID(ctx, roomID)
	if err != nil {
		if db.IsNotFound(err) {
			return domain.Room{}, domain.NotFound("room not found")
		}
		return domain.Room{}, fmt.Errorf("select room by id: %w", err)
	}
	return toDomainRoom(row), nil
}

func toDomainRoom(row db.Room) domain.Room {
	return domain.Room{
		ID:        row.ID.String(),
		Name:      row.Name,
		CreatedBy: row.CreatedBy.String(),
		CreatedAt: row.CreatedAt,
	}
}
