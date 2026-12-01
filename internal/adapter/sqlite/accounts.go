package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

const userColumns = `id, username, display_name, password_hash, role, disabled_at, password_change_suggested, created_at, updated_at`

func scanUser(row interface{ Scan(...any) error }) (account.User, error) {
	var u account.User
	var disabled sql.NullInt64
	var created, updated int64
	if err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &u.Role, &disabled, &u.PasswordChangeSuggested, &created, &updated); err != nil {
		return account.User{}, err
	}
	u.DisabledAt = fromMS(disabled)
	u.CreatedAt = time.UnixMilli(created).UTC()
	u.UpdatedAt = time.UnixMilli(updated).UTC()
	return u, nil
}

// CreateUser inserts u and claims its username in the namespace registry.
func (d *DB) CreateUser(ctx context.Context, u account.User) error {
	err := d.tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO namespaces (name, kind, ref_id, created_at) VALUES (?, 'user', ?, ?)`, u.Username, u.ID, ms(u.CreatedAt)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO users (`+userColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.ID, u.Username, u.DisplayName, u.PasswordHash, u.Role, ms(u.DisabledAt), u.PasswordChangeSuggested, ms(u.CreatedAt), ms(u.UpdatedAt))
		return err
	})
	if isUnique(err) {
		return problem.New(problem.KindConflict, account.CodeUsernameTaken, "username %q is taken", u.Username)
	}
	return err
}

// UserByID returns the user with id.
func (d *DB) UserByID(ctx context.Context, id string) (account.User, error) {
	u, err := scanUser(d.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE id = ?`, id))
	return u, notFound(err, "user")
}

// UserByUsername returns the user with username.
func (d *DB) UserByUsername(ctx context.Context, username string) (account.User, error) {
	u, err := scanUser(d.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE username = ?`, username))
	return u, notFound(err, "user")
}

// ListUsers returns every user ordered by username.
func (d *DB) ListUsers(ctx context.Context) ([]account.User, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT `+userColumns+` FROM users ORDER BY username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []account.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// CountUsers returns the number of users.
func (d *DB) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

// UpdateUser stores u's mutable fields.
func (d *DB) UpdateUser(ctx context.Context, u account.User) error {
	res, err := d.db.ExecContext(ctx, `UPDATE users SET display_name = ?, password_hash = ?, role = ?, disabled_at = ?, password_change_suggested = ?, updated_at = ? WHERE id = ?`,
		u.DisplayName, u.PasswordHash, u.Role, ms(u.DisabledAt), u.PasswordChangeSuggested, ms(u.UpdatedAt), u.ID)
	return affected(res, err, "user")
}

// Setting returns the setting stored under key.
func (d *DB) Setting(ctx context.Context, key string) (account.Setting, bool, error) {
	s := account.Setting{Key: key}
	var by sql.NullString
	var at int64
	err := d.db.QueryRowContext(ctx, `SELECT s.value, s.updated_by, COALESCE(u.username, ''), s.updated_at
		FROM settings s LEFT JOIN users u ON u.id = s.updated_by WHERE s.key = ?`, key).Scan(&s.Value, &by, &s.UpdatedByUsername, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return account.Setting{}, false, nil
	}
	if err != nil {
		return account.Setting{}, false, err
	}
	s.UpdatedBy = by.String
	s.UpdatedAt = time.UnixMilli(at).UTC()
	return s, true, nil
}

// PutSetting inserts or replaces s.
func (d *DB) PutSetting(ctx context.Context, s account.Setting) error {
	_, err := d.db.ExecContext(ctx, `INSERT INTO settings (key, value, updated_by, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_by = excluded.updated_by, updated_at = excluded.updated_at`,
		s.Key, s.Value, s.UpdatedBy, ms(s.UpdatedAt))
	return err
}

// DeleteSetting removes the setting stored under key, if any.
func (d *DB) DeleteSetting(ctx context.Context, key string) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, key)
	return err
}

func affected(res sql.Result, err error, what string) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return problem.NotFound(what)
	}
	return nil
}

// CreateSession inserts s.
func (d *DB) CreateSession(ctx context.Context, s account.Session) error {
	_, err := d.db.ExecContext(ctx, `INSERT INTO sessions (id_hash, user_id, created_at, expires_at, last_seen_at) VALUES (?, ?, ?, ?, ?)`,
		s.IDHash, s.UserID, ms(s.CreatedAt), ms(s.ExpiresAt), ms(s.LastSeenAt))
	return err
}

// SessionByHash returns the session whose ID hashes to hash.
func (d *DB) SessionByHash(ctx context.Context, hash string) (account.Session, error) {
	var s account.Session
	var created, expires, seen int64
	err := d.db.QueryRowContext(ctx, `SELECT id_hash, user_id, created_at, expires_at, last_seen_at FROM sessions WHERE id_hash = ?`, hash).
		Scan(&s.IDHash, &s.UserID, &created, &expires, &seen)
	if err != nil {
		return account.Session{}, notFound(err, "session")
	}
	s.CreatedAt, s.ExpiresAt, s.LastSeenAt = time.UnixMilli(created).UTC(), time.UnixMilli(expires).UTC(), time.UnixMilli(seen).UTC()
	return s, nil
}

// TouchSession records activity on a session.
func (d *DB) TouchSession(ctx context.Context, hash string, at time.Time) error {
	_, err := d.db.ExecContext(ctx, `UPDATE sessions SET last_seen_at = ? WHERE id_hash = ?`, ms(at), hash)
	return err
}

// DeleteSession deletes a session; a missing session is not an error.
func (d *DB) DeleteSession(ctx context.Context, hash string) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM sessions WHERE id_hash = ?`, hash)
	return err
}

// DeleteUserSessions deletes every session of a user.
func (d *DB) DeleteUserSessions(ctx context.Context, userID string) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

// DeleteExpiredSessions deletes sessions that expired before before.
func (d *DB) DeleteExpiredSessions(ctx context.Context, before time.Time) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < ?`, ms(before))
	return err
}

const clientColumns = `id, user_id, name, os, arch, version, secret_hash, created_at, last_seen_at, revoked_at`

func scanClient(row interface{ Scan(...any) error }) (account.Client, error) {
	var c account.Client
	var created int64
	var seen, revoked sql.NullInt64
	if err := row.Scan(&c.ID, &c.UserID, &c.Name, &c.OS, &c.Arch, &c.Version, &c.SecretHash, &created, &seen, &revoked); err != nil {
		return account.Client{}, err
	}
	c.CreatedAt = time.UnixMilli(created).UTC()
	c.LastSeenAt, c.RevokedAt = fromMS(seen), fromMS(revoked)
	return c, nil
}

// CreateClient inserts c.
func (d *DB) CreateClient(ctx context.Context, c account.Client) error {
	_, err := d.db.ExecContext(ctx, `INSERT INTO clients (`+clientColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.UserID, c.Name, c.OS, c.Arch, c.Version, c.SecretHash, ms(c.CreatedAt), ms(c.LastSeenAt), ms(c.RevokedAt))
	return err
}

// ClientBySecretHash returns the client whose credential hashes to hash.
func (d *DB) ClientBySecretHash(ctx context.Context, hash string) (account.Client, error) {
	c, err := scanClient(d.db.QueryRowContext(ctx, `SELECT `+clientColumns+` FROM clients WHERE secret_hash = ?`, hash))
	return c, notFound(err, "client")
}

// ClientByID returns the client with id.
func (d *DB) ClientByID(ctx context.Context, id string) (account.Client, error) {
	c, err := scanClient(d.db.QueryRowContext(ctx, `SELECT `+clientColumns+` FROM clients WHERE id = ?`, id))
	return c, notFound(err, "client")
}

// ListClients returns a user's clients, newest first.
func (d *DB) ListClients(ctx context.Context, userID string) ([]account.Client, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT `+clientColumns+` FROM clients WHERE user_id = ? ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []account.Client
	for rows.Next() {
		c, err := scanClient(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// RevokeClient revokes a client's credential.
func (d *DB) RevokeClient(ctx context.Context, id string, at time.Time) error {
	res, err := d.db.ExecContext(ctx, `UPDATE clients SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL`, ms(at), id)
	return affected(res, err, "client")
}

// UpdateClientInfo records a client's machine details and last contact.
func (d *DB) UpdateClientInfo(ctx context.Context, clientID string, info account.ClientInfo, seen time.Time) error {
	_, err := d.db.ExecContext(ctx, `UPDATE clients SET os = ?, arch = ?, version = ?, last_seen_at = ? WHERE id = ?`,
		info.OS, info.Arch, info.Version, ms(seen), clientID)
	return err
}

// TouchClient records a client's last contact.
func (d *DB) TouchClient(ctx context.Context, clientID string, seen time.Time) error {
	_, err := d.db.ExecContext(ctx, `UPDATE clients SET last_seen_at = ? WHERE id = ?`, ms(seen), clientID)
	return err
}

// CreatePairingToken inserts t.
func (d *DB) CreatePairingToken(ctx context.Context, t account.PairingToken) error {
	_, err := d.db.ExecContext(ctx, `INSERT INTO pairing_tokens (id, user_id, token_hash, created_at, expires_at) VALUES (?, ?, ?, ?, ?)`,
		t.ID, t.UserID, t.TokenHash, ms(t.CreatedAt), ms(t.ExpiresAt))
	return err
}

// ConsumePairingToken marks an unused, unexpired token as used.
func (d *DB) ConsumePairingToken(ctx context.Context, hash string, at time.Time) (account.PairingToken, error) {
	var t account.PairingToken
	var created, expires int64
	err := d.db.QueryRowContext(ctx, `UPDATE pairing_tokens SET used_at = ? WHERE token_hash = ? AND used_at IS NULL AND expires_at > ?
		RETURNING id, user_id, token_hash, created_at, expires_at`, ms(at), hash, ms(at)).
		Scan(&t.ID, &t.UserID, &t.TokenHash, &created, &expires)
	if err != nil {
		return account.PairingToken{}, notFound(err, "pairing token")
	}
	t.CreatedAt, t.ExpiresAt, t.UsedAt = time.UnixMilli(created).UTC(), time.UnixMilli(expires).UTC(), at
	return t, nil
}
