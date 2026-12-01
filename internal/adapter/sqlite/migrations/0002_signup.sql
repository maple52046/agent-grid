-- Self sign-up and suggested password changes.

-- Set while the user's password is one an admin chose.
ALTER TABLE users ADD COLUMN password_change_suggested INTEGER NOT NULL DEFAULT 0;

-- Server-wide options set by admins in the dashboard. A missing row means
-- the deployment's default applies.
CREATE TABLE settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    updated_at INTEGER NOT NULL
);
