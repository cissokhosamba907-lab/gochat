-- name: CreateUser :one
INSERT INTO users (username, email, password_hash)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUserByLogin :one
SELECT *
FROM users
WHERE username = $1 OR email = $1
LIMIT 1;

-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = $1;

-- name: SetUserAdminByLogin :one
WITH target AS (
    SELECT users.id
    FROM users
    WHERE users.username = sqlc.arg(login) OR users.email = sqlc.arg(login)
    LIMIT 1
)
UPDATE users AS updated_user
SET is_admin = sqlc.arg(is_admin)
FROM target
WHERE updated_user.id = target.id
RETURNING updated_user.username, updated_user.is_admin;
