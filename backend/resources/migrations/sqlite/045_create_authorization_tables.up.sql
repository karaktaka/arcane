CREATE TABLE authorization_roles (
    id TEXT PRIMARY KEY,
    role_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT,
    permissions TEXT NOT NULL DEFAULT '[]',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME
);

CREATE TABLE authorization_role_groups (
    id TEXT PRIMARY KEY,
    group_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT,
    roles TEXT NOT NULL DEFAULT '[]',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_authorization_roles_role_id ON authorization_roles(role_id);
CREATE INDEX IF NOT EXISTS idx_authorization_role_groups_group_id ON authorization_role_groups(group_id);
