-- name: CreatePermission :one
INSERT INTO permissions (code, description)
VALUES ($1, $2)
RETURNING *;

-- name: GetPermissionByID :one
SELECT * FROM permissions WHERE id = $1 LIMIT 1;

-- name: GetPermissionByCode :one
SELECT * FROM permissions WHERE code = $1 LIMIT 1;

-- name: ListPermissions :many
SELECT * FROM permissions
ORDER BY code ASC
LIMIT $1 OFFSET $2;

-- name: CountPermissions :one
SELECT COUNT(*) FROM permissions;

-- name: ListAllPermissions :many
-- Used when callers (e.g. token issuance) need the full catalog without paging.
SELECT * FROM permissions
ORDER BY code ASC;

-- name: UpdatePermission :one
UPDATE permissions
SET
    code        = COALESCE(sqlc.narg('code'), code),
    description = COALESCE(sqlc.narg('description'), description),
    updated_at  = NOW()
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeletePermission :exec
DELETE FROM permissions WHERE id = $1;
