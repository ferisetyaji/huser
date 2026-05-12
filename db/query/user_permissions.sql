-- name: GrantPermissionToUser :exec
INSERT INTO user_permissions (user_id, permission_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RevokePermissionFromUser :exec
DELETE FROM user_permissions
WHERE user_id = $1 AND permission_id = $2;

-- name: RevokeAllPermissionsFromUser :exec
DELETE FROM user_permissions WHERE user_id = $1;

-- name: ListUserPermissions :many
-- Returns the permission rows directly (handy for token issuance + UI).
SELECT p.*
FROM user_permissions up
JOIN permissions p ON p.id = up.permission_id
WHERE up.user_id = $1
ORDER BY p.code ASC;

-- name: ListUserPermissionCodes :many
-- Lightweight variant for embedding in JWT claims.
SELECT p.code
FROM user_permissions up
JOIN permissions p ON p.id = up.permission_id
WHERE up.user_id = $1
ORDER BY p.code ASC;

-- name: UserHasPermission :one
SELECT EXISTS (
    SELECT 1 FROM user_permissions up
    JOIN permissions p ON p.id = up.permission_id
    WHERE up.user_id = $1 AND p.code = $2
) AS has_permission;
