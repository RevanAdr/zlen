-- name: InsertUser :one
INSERT INTO users (name, phone_number, password_hash)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetByPhone :one
SELECT * FROM users
WHERE phone_number = $1;
