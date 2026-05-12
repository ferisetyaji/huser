CREATE TABLE user_permissions (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    granted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, permission_id)
);

CREATE INDEX idx_user_permissions_permission_id ON user_permissions(permission_id);

-- Auto-grant every seeded permission to any existing user whose legacy role is 'admin'.
-- Newly created admins are not auto-granted here — that's the application's job
-- (e.g. via POST /api/v1/users/:id/permissions) once this migration has run.
INSERT INTO user_permissions (user_id, permission_id)
SELECT u.id, p.id
FROM users u
CROSS JOIN permissions p
WHERE u.role = 'admin'
ON CONFLICT DO NOTHING;
