-- name: CreateMessage :one
WITH inserted AS (
    INSERT INTO messages (room_id, user_id, content)
    VALUES ($1, $2, $3)
    RETURNING id, room_id, user_id, content, created_at
)
SELECT i.id, i.room_id, i.user_id, i.content, i.created_at, u.username
FROM inserted i
JOIN users u ON u.id = i.user_id;

-- name: ListMessagesByRoom :many
SELECT m.id, m.room_id, m.user_id, m.content, m.created_at, u.username
FROM messages m
JOIN users u ON u.id = m.user_id
WHERE m.room_id = $1
ORDER BY m.created_at DESC, m.id DESC
LIMIT $2;

-- name: ListMessagesByRoomBefore :many
SELECT m.id, m.room_id, m.user_id, m.content, m.created_at, u.username
FROM messages m
JOIN users u ON u.id = m.user_id
WHERE m.room_id = $1 AND m.created_at < $2
ORDER BY m.created_at DESC, m.id DESC
LIMIT $3;
