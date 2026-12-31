-- name: CreateUser :one
INSERT INTO users (email, hashed_password, role)
VALUES (lower($1), $2, $3)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = lower($1);

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;

-- name: MarkUserEmailVerified :exec
UPDATE users
SET email_verified = true
WHERE id = $1;

-- name: CreateVerifyEmail :one
INSERT INTO verify_emails (user_id, secret_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetVerifyEmail :one
SELECT * FROM verify_emails
WHERE id = $1;

-- name: ConsumeVerifyEmail :exec
UPDATE verify_emails
SET used = true
WHERE id = $1 AND used = false;