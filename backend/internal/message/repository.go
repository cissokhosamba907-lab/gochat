package message

import (
	"context"
	"fmt"
	"time"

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

func (r *Repository) Create(ctx context.Context, roomID, userID, content string) (domain.Message, error) {
	rid, err := uuid.Parse(roomID)
	if err != nil {
		return domain.Message{}, domain.InvalidInput("invalid room id")
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return domain.Message{}, domain.InvalidInput("invalid user id")
	}
	row, err := r.queries.CreateMessage(ctx, db.CreateMessageParams{
		RoomID:  rid,
		UserID:  uid,
		Content: content,
	})
	if err != nil {
		if db.IsForeignKeyViolation(err) {
			return domain.Message{}, domain.NotFound("room or user not found")
		}
		return domain.Message{}, fmt.Errorf("insert message: %w", err)
	}
	return domain.Message{
		ID:        row.ID.String(),
		RoomID:    row.RoomID.String(),
		UserID:    row.UserID.String(),
		Username:  row.Username,
		Content:   row.Content,
		CreatedAt: row.CreatedAt,
	}, nil
}

func (r *Repository) ListByRoom(ctx context.Context, roomID string, limit int32) ([]domain.Message, error) {
	rid, err := uuid.Parse(roomID)
	if err != nil {
		return nil, domain.InvalidInput("invalid room id")
	}
	rows, err := r.queries.ListMessagesByRoom(ctx, db.ListMessagesByRoomParams{
		RoomID: rid,
		Limit:  limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	messages := make([]domain.Message, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, toDomainMessage(row.ID, row.RoomID, row.UserID, row.Username, row.Content, row.CreatedAt))
	}
	return messages, nil
}

func (r *Repository) ListByRoomBefore(ctx context.Context, roomID string, before time.Time, limit int32) ([]domain.Message, error) {
	rid, err := uuid.Parse(roomID)
	if err != nil {
		return nil, domain.InvalidInput("invalid room id")
	}
	rows, err := r.queries.ListMessagesByRoomBefore(ctx, db.ListMessagesByRoomBeforeParams{
		RoomID:    rid,
		CreatedAt: before,
		Limit:     limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list messages before cursor: %w", err)
	}
	messages := make([]domain.Message, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, toDomainMessage(row.ID, row.RoomID, row.UserID, row.Username, row.Content, row.CreatedAt))
	}
	return messages, nil
}

func toDomainMessage(id, roomID, userID uuid.UUID, username, content string, createdAt time.Time) domain.Message {
	return domain.Message{
		ID:        id.String(),
		RoomID:    roomID.String(),
		UserID:    userID.String(),
		Username:  username,
		Content:   content,
		CreatedAt: createdAt,
	}
}
