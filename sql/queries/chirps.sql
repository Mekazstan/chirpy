-- name: CreateChirp :one
INSERT INTO chirps (id, created_at, updated_at, body, user_id)
VALUES (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
)
RETURNING *;

-- name: GetChirpByID :one
SELECT * FROM chirps 
WHERE id = $1 
LIMIT 1;

-- name: GetChirps :many
SELECT * FROM chirps;

-- name: GetChirpsByUser :many
SELECT * FROM chirps 
WHERE user_id = $1;

-- name: GetChirpsWithUser :many
SELECT 
    c.*,
    u.email as user_email
FROM chirps c
JOIN users u ON c.user_id = u.id
ORDER BY c.created_at DESC;

-- name: UpdateChirp :one
UPDATE chirps 
SET 
    body = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteChirp :exec
DELETE FROM chirps 
WHERE id = $1;

-- name: DeleteChirpsByUser :exec
DELETE FROM chirps 
WHERE user_id = $1;

-- name: CountChirps :one
SELECT COUNT(*) FROM chirps;

-- name: CountChirpsByUser :one
SELECT COUNT(*) FROM chirps 
WHERE user_id = $1;