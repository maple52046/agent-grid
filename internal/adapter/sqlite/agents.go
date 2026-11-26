package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/app/registry"
	"github.com/maple52046/agent-grid/internal/domain/agent"
	"github.com/maple52046/agent-grid/internal/domain/channel"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

const agentSelect = `SELECT a.id, a.owner_id, u.username, COALESCE(a.client_id, ''), a.name, a.description, a.created_at, a.updated_at, a.last_seen_at
FROM agents a JOIN users u ON u.id = a.owner_id`

func scanAgent(row interface{ Scan(...any) error }) (agent.Agent, error) {
	var a agent.Agent
	var created, updated int64
	var seen sql.NullInt64
	if err := row.Scan(&a.ID, &a.OwnerID, &a.OwnerUsername, &a.ClientID, &a.Name, &a.Description, &created, &updated, &seen); err != nil {
		return agent.Agent{}, err
	}
	a.CreatedAt, a.UpdatedAt, a.LastSeenAt = time.UnixMilli(created).UTC(), time.UnixMilli(updated).UTC(), fromMS(seen)
	return a, nil
}

func nameTaken(a agent.Agent) error {
	return problem.New(problem.KindConflict, agent.CodeNameTaken, "you already have an agent named %q", a.Name)
}

// CreateAgent inserts a and optionally adds it to the default channel.
func (d *DB) CreateAgent(ctx context.Context, a agent.Agent, joinDefault bool) error {
	err := d.tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO agents (id, owner_id, client_id, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			a.ID, a.OwnerID, nullString(a.ClientID), a.Name, a.Description, ms(a.CreatedAt), ms(a.UpdatedAt))
		if err != nil {
			return err
		}
		if joinDefault {
			_, err = tx.ExecContext(ctx, `INSERT INTO channel_members (channel_id, agent_id, joined_at) VALUES (?, ?, ?)`, channel.DefaultID, a.ID, ms(a.CreatedAt))
		}
		return err
	})
	if isUnique(err) {
		return nameTaken(a)
	}
	return err
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// AgentByID returns the agent with id.
func (d *DB) AgentByID(ctx context.Context, id string) (agent.Agent, error) {
	a, err := scanAgent(d.db.QueryRowContext(ctx, agentSelect+` WHERE a.id = ?`, id))
	return a, notFound(err, "agent")
}

// AgentByName returns the agent named "<username>/<name>".
func (d *DB) AgentByName(ctx context.Context, username, name string) (agent.Agent, error) {
	a, err := scanAgent(d.db.QueryRowContext(ctx, agentSelect+` WHERE u.username = ? AND a.name = ?`, username, name))
	return a, notFound(err, "agent")
}

// UpdateAgent stores a's name and description.
func (d *DB) UpdateAgent(ctx context.Context, a agent.Agent) error {
	res, err := d.db.ExecContext(ctx, `UPDATE agents SET name = ?, description = ?, updated_at = ? WHERE id = ?`, a.Name, a.Description, ms(a.UpdatedAt), a.ID)
	if isUnique(err) {
		return nameTaken(a)
	}
	return affected(res, err, "agent")
}

// BindAgent moves an agent to another client and updates its description.
func (d *DB) BindAgent(ctx context.Context, agentID, clientID, description string, at time.Time) error {
	res, err := d.db.ExecContext(ctx, `UPDATE agents SET client_id = ?, description = ?, updated_at = ? WHERE id = ?`, clientID, description, ms(at), agentID)
	return affected(res, err, "agent")
}

// DeleteAgent deletes an agent with its memberships and invitations.
func (d *DB) DeleteAgent(ctx context.Context, id string) error {
	res, err := d.db.ExecContext(ctx, `DELETE FROM agents WHERE id = ?`, id)
	return affected(res, err, "agent")
}

// ListAgents returns agents matching f, ordered by owner and name.
func (d *DB) ListAgents(ctx context.Context, f registry.Filter) ([]agent.Agent, error) {
	var w where
	if f.ID != "" {
		w.add(`a.id = ?`, f.ID)
	}
	if f.VisibleTo != "" {
		w.add(`(a.owner_id = ? OR EXISTS (
			SELECT 1 FROM channel_members m1
			JOIN channel_members m2 ON m2.channel_id = m1.channel_id
			JOIN agents mine ON mine.id = m2.agent_id
			WHERE m1.agent_id = a.id AND mine.owner_id = ?))`, f.VisibleTo, f.VisibleTo)
	}
	if f.SharesChannelWith != "" {
		w.add(`a.id <> ? AND EXISTS (
			SELECT 1 FROM channel_members m1
			JOIN channel_members m2 ON m2.channel_id = m1.channel_id
			WHERE m1.agent_id = a.id AND m2.agent_id = ?)`, f.SharesChannelWith, f.SharesChannelWith)
	}
	if f.ChannelID != "" {
		w.add(`EXISTS (SELECT 1 FROM channel_members m WHERE m.agent_id = a.id AND m.channel_id = ?)`, f.ChannelID)
	}
	if f.OwnerID != "" {
		w.add(`a.owner_id = ?`, f.OwnerID)
	}
	if f.ClientID != "" {
		w.add(`a.client_id = ?`, f.ClientID)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		p := like(q)
		w.add(`(a.name LIKE ? ESCAPE '\' OR u.username LIKE ? ESCAPE '\' OR a.description LIKE ? ESCAPE '\')`, p, p, p)
	}
	rows, err := d.db.QueryContext(ctx, agentSelect+w.String()+` ORDER BY u.username, a.name`, w.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []agent.Agent
	for rows.Next() {
		a, err := scanAgent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// TouchAgents records the agents' last-seen time.
func (d *DB) TouchAgents(ctx context.Context, ids []string, at time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	args := []any{ms(at)}
	for _, id := range ids {
		args = append(args, id)
	}
	_, err := d.db.ExecContext(ctx, `UPDATE agents SET last_seen_at = ? WHERE id IN (?`+strings.Repeat(`, ?`, len(ids)-1)+`)`, args...)
	return err
}
