CREATE TABLE permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(100) NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_permissions_code ON permissions(code);

-- Default permission catalog. Adjust as new resources are added.
INSERT INTO permissions (code, description) VALUES
    ('user.read',         'List and view users'),
    ('user.write',        'Create and update users'),
    ('user.delete',       'Delete users'),
    ('employee.read',     'List and view employees'),
    ('employee.write',    'Create and update employees'),
    ('employee.delete',   'Delete employees'),
    ('attendance.read',   'List and view attendances'),
    ('attendance.write',  'Create and update attendances'),
    ('attendance.delete', 'Delete attendances'),
    ('permission.read',   'List and view permissions'),
    ('permission.write',  'Create and update permissions'),
    ('permission.delete', 'Delete permissions'),
    ('permission.assign', 'Grant or revoke permissions to/from users');
