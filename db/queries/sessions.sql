-- name: CreateSession :one
INSERT INTO sessions (user_id, device_name, region_name, ip_address, user_agent)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, user_id, device_name, region_name, ip_address, user_agent, created_at, updated_at;

-- name: GetSessionById :one
SELECT id, user_id, device_name, region_name, ip_address, user_agent
FROM sessions
WHERE id = $1
LIMIT 1;

-- name: ListActiveUserSessions :many
SELECT id, user_id, device_name, region_name, ip_address, user_agent
FROM sessions
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: TouchSession :exec
UPDATE sessions
SET updated_at = NOW(), ip_address = COALESCE($2, ip_address)
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeSession :exec
UPDATE sessions
SET updated_at = NOW(), revoked_at = NOW()
WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL;

-- name: RevokeAllUserSessions :exec
UPDATE sessions
SET revoked_at = NOW(), updated_at = NOW()
WHERE user_id = $1 AND revoked_at IS NULL;

