-- name: GetAdminStats :one
SELECT
    (SELECT count(*) FROM users)::bigint AS users,
    (SELECT count(*) FROM rooms)::bigint AS rooms,
    (SELECT count(*) FROM messages)::bigint AS messages;

-- name: ListRecentAdminUsers :many
SELECT id, username, email, created_at, is_admin
FROM users
ORDER BY created_at DESC, id DESC
LIMIT $1;

-- name: ListRecentAdminRooms :many
SELECT rooms.id, rooms.name, rooms.created_at, users.username AS created_by
FROM rooms
JOIN users ON users.id = rooms.created_by
ORDER BY rooms.created_at DESC, rooms.id DESC
LIMIT $1;
