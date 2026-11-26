package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/app/channels"
	"github.com/maple52046/agent-grid/internal/domain/channel"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

const channelSelect = `SELECT c.id, c.namespace, c.slug, c.description, COALESCE(c.owner_id, ''), COALESCE(u.username, ''), c.is_default, c.created_at
FROM channels c LEFT JOIN users u ON u.id = c.owner_id`

func scanChannel(row interface{ Scan(...any) error }) (channel.Channel, error) {
	var c channel.Channel
	var created int64
	if err := row.Scan(&c.ID, &c.Namespace, &c.Slug, &c.Description, &c.OwnerID, &c.OwnerUsername, &c.IsDefault, &created); err != nil {
		return channel.Channel{}, err
	}
	c.CreatedAt = time.UnixMilli(created).UTC()
	return c, nil
}

// CreateChannel inserts c.
func (d *DB) CreateChannel(ctx context.Context, c channel.Channel) error {
	_, err := d.db.ExecContext(ctx, `INSERT INTO channels (id, namespace, slug, description, owner_id, is_default, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.Namespace, c.Slug, c.Description, nullString(c.OwnerID), c.IsDefault, ms(c.CreatedAt))
	if isUnique(err) {
		return problem.New(problem.KindConflict, channel.CodeNameTaken, "channel %q already exists", c.Name())
	}
	return err
}

// ChannelByID returns the channel with id.
func (d *DB) ChannelByID(ctx context.Context, id string) (channel.Channel, error) {
	c, err := scanChannel(d.db.QueryRowContext(ctx, channelSelect+` WHERE c.id = ?`, id))
	return c, notFound(err, "channel")
}

// ChannelByName returns the channel with namespace and slug.
func (d *DB) ChannelByName(ctx context.Context, namespace, slug string) (channel.Channel, error) {
	c, err := scanChannel(d.db.QueryRowContext(ctx, channelSelect+` WHERE c.namespace = ? AND c.slug = ?`, namespace, slug))
	return c, notFound(err, "channel")
}

// ListChannels returns channels matching f with their members, the default
// channel first and the rest by name.
func (d *DB) ListChannels(ctx context.Context, f channels.Filter) ([]channels.Summary, error) {
	var w where
	if f.RelatedTo != "" {
		w.add(`(c.owner_id = ? OR EXISTS (SELECT 1 FROM channel_members m JOIN agents a ON a.id = m.agent_id WHERE m.channel_id = c.id AND a.owner_id = ?))`, f.RelatedTo, f.RelatedTo)
	}
	if f.AgentID != "" {
		w.add(`EXISTS (SELECT 1 FROM channel_members m WHERE m.channel_id = c.id AND m.agent_id = ?)`, f.AgentID)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		p := like(q)
		w.add(`(c.namespace || '/' || c.slug LIKE ? ESCAPE '\' OR c.description LIKE ? ESCAPE '\')`, p, p)
	}
	rows, err := d.db.QueryContext(ctx, channelSelect+w.String()+` ORDER BY c.is_default DESC, c.namespace, c.slug`, w.args...)
	if err != nil {
		return nil, err
	}
	var out []channels.Summary
	index := make(map[string]int)
	for rows.Next() {
		c, err := scanChannel(rows)
		if err != nil {
			_ = rows.Close() // the scan error is the one worth reporting
			return nil, err
		}
		index[c.ID] = len(out)
		out = append(out, channels.Summary{Channel: c})
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}
	mrows, err := d.db.QueryContext(ctx, `SELECT m.channel_id, m.agent_id, a.owner_id FROM channel_members m JOIN agents a ON a.id = m.agent_id`)
	if err != nil {
		return nil, err
	}
	defer mrows.Close()
	for mrows.Next() {
		var chID string
		var ref channels.MemberRef
		if err := mrows.Scan(&chID, &ref.AgentID, &ref.OwnerID); err != nil {
			return nil, err
		}
		if i, ok := index[chID]; ok {
			out[i].Members = append(out[i].Members, ref)
		}
	}
	return out, mrows.Err()
}

// UpdateChannel stores c's description.
func (d *DB) UpdateChannel(ctx context.Context, c channel.Channel) error {
	res, err := d.db.ExecContext(ctx, `UPDATE channels SET description = ? WHERE id = ?`, c.Description, c.ID)
	return affected(res, err, "channel")
}

// DeleteChannel deletes a channel with its memberships and invitations.
func (d *DB) DeleteChannel(ctx context.Context, id string) error {
	res, err := d.db.ExecContext(ctx, `DELETE FROM channels WHERE id = ? AND is_default = 0`, id)
	return affected(res, err, "channel")
}

// AddMember adds an agent to a channel; existing members are left as they are.
func (d *DB) AddMember(ctx context.Context, channelID, agentID string, at time.Time) error {
	_, err := d.db.ExecContext(ctx, `INSERT OR IGNORE INTO channel_members (channel_id, agent_id, joined_at) VALUES (?, ?, ?)`, channelID, agentID, ms(at))
	return err
}

// RemoveMember removes an agent from a channel.
func (d *DB) RemoveMember(ctx context.Context, channelID, agentID string) error {
	res, err := d.db.ExecContext(ctx, `DELETE FROM channel_members WHERE channel_id = ? AND agent_id = ?`, channelID, agentID)
	return affected(res, err, "membership")
}

// IsMember reports whether the agent belongs to the channel.
func (d *DB) IsMember(ctx context.Context, channelID, agentID string) (bool, error) {
	var n int
	err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_members WHERE channel_id = ? AND agent_id = ?`, channelID, agentID).Scan(&n)
	return n > 0, err
}

// ListMembers returns a channel's member agents ordered by reference.
func (d *DB) ListMembers(ctx context.Context, channelID string) ([]channels.Member, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT a.id, a.owner_id, u.username, COALESCE(a.client_id, ''), a.name, a.description, a.created_at, a.updated_at, a.last_seen_at, m.joined_at
		FROM channel_members m JOIN agents a ON a.id = m.agent_id JOIN users u ON u.id = a.owner_id
		WHERE m.channel_id = ? ORDER BY u.username, a.name`, channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []channels.Member
	for rows.Next() {
		var m channels.Member
		var created, updated, joined int64
		var seen sql.NullInt64
		if err := rows.Scan(&m.ID, &m.OwnerID, &m.OwnerUsername, &m.ClientID, &m.Name, &m.Description, &created, &updated, &seen, &joined); err != nil {
			return nil, err
		}
		m.CreatedAt, m.UpdatedAt, m.LastSeenAt = time.UnixMilli(created).UTC(), time.UnixMilli(updated).UTC(), fromMS(seen)
		m.JoinedAt = time.UnixMilli(joined).UTC()
		out = append(out, m)
	}
	return out, rows.Err()
}

// HasMemberOwnedBy reports whether any member agent belongs to userID.
func (d *DB) HasMemberOwnedBy(ctx context.Context, channelID, userID string) (bool, error) {
	var n int
	err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_members m JOIN agents a ON a.id = m.agent_id WHERE m.channel_id = ? AND a.owner_id = ?`, channelID, userID).Scan(&n)
	return n > 0, err
}

// CreateInvitation inserts inv.
func (d *DB) CreateInvitation(ctx context.Context, inv channel.Invitation) error {
	_, err := d.db.ExecContext(ctx, `INSERT INTO channel_invitations (id, channel_id, agent_id, invited_by, status, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		inv.ID, inv.ChannelID, inv.AgentID, inv.InvitedBy, inv.Status, ms(inv.CreatedAt))
	if isUnique(err) {
		return problem.New(problem.KindConflict, "invitation_pending", "the agent already has a pending invitation to this channel")
	}
	return err
}

// InvitationByID returns the invitation with id.
func (d *DB) InvitationByID(ctx context.Context, id string) (channel.Invitation, error) {
	var inv channel.Invitation
	var created int64
	var decided sql.NullInt64
	err := d.db.QueryRowContext(ctx, `SELECT id, channel_id, agent_id, invited_by, status, created_at, decided_at FROM channel_invitations WHERE id = ?`, id).
		Scan(&inv.ID, &inv.ChannelID, &inv.AgentID, &inv.InvitedBy, &inv.Status, &created, &decided)
	if err != nil {
		return channel.Invitation{}, notFound(err, "invitation")
	}
	inv.CreatedAt, inv.DecidedAt = time.UnixMilli(created).UTC(), fromMS(decided)
	return inv, nil
}

// DecideInvitation settles a pending invitation and, when accepted, adds the
// member in the same transaction.
func (d *DB) DecideInvitation(ctx context.Context, id string, status channel.InvitationStatus, at time.Time) error {
	return d.tx(ctx, func(tx *sql.Tx) error {
		var chID, agentID string
		err := tx.QueryRowContext(ctx, `UPDATE channel_invitations SET status = ?, decided_at = ? WHERE id = ? AND status = 'pending' RETURNING channel_id, agent_id`,
			status, ms(at), id).Scan(&chID, &agentID)
		if errors.Is(err, sql.ErrNoRows) {
			return problem.New(problem.KindConflict, "invitation_decided", "the invitation is no longer pending")
		}
		if err != nil || status != channel.InvitationAccepted {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO channel_members (channel_id, agent_id, joined_at) VALUES (?, ?, ?)`, chID, agentID, ms(at))
		return err
	})
}

// ListInvitations returns invitations matching f, newest first.
func (d *DB) ListInvitations(ctx context.Context, f channels.InvitationFilter) ([]channels.InvitationView, error) {
	var w where
	if f.Status != "" {
		w.add(`i.status = ?`, f.Status)
	}
	if f.UserID != "" {
		w.add(`(a.owner_id = ? OR c.owner_id = ? OR i.invited_by = ?)`, f.UserID, f.UserID, f.UserID)
	}
	rows, err := d.db.QueryContext(ctx, `SELECT i.id, i.channel_id, i.agent_id, i.invited_by, i.status, i.created_at, i.decided_at,
		c.namespace, c.slug, COALESCE(c.owner_id, ''), au.username || '/' || a.name, a.owner_id, iu.username
		FROM channel_invitations i
		JOIN channels c ON c.id = i.channel_id
		JOIN agents a ON a.id = i.agent_id
		JOIN users au ON au.id = a.owner_id
		JOIN users iu ON iu.id = i.invited_by`+w.String()+` ORDER BY i.created_at DESC`, w.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []channels.InvitationView
	for rows.Next() {
		var v channels.InvitationView
		var created int64
		var decided sql.NullInt64
		var ns, slug string
		if err := rows.Scan(&v.ID, &v.ChannelID, &v.AgentID, &v.InvitedBy, &v.Status, &created, &decided,
			&ns, &slug, &v.ChannelOwnerID, &v.AgentRef, &v.AgentOwnerID, &v.InvitedByUsername); err != nil {
			return nil, err
		}
		v.CreatedAt, v.DecidedAt = time.UnixMilli(created).UTC(), fromMS(decided)
		v.ChannelName = channel.Channel{Namespace: ns, Slug: slug}.Name()
		out = append(out, v)
	}
	return out, rows.Err()
}
