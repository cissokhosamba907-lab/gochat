-- name: CreateRoom :one
INSERT INTO rooms (name, created_by)
VALUES ($1, $2)
RETURNING *;

-- name: ListRooms :many
SELECT *
FROM rooms
ORDER BY created_at DESC, id DESC;

-- name: GetRoomByID :one
SELECT *
FROM rooms
WHERE id = $1;
