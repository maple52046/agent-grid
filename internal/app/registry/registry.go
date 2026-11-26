// Package registry implements agent registration and discovery, and tracks
// which agents are online through their clients' heartbeats.
package registry

import (
	"context"
	"sync"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/agent"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// Store persists agents and client metadata.
type Store interface {
	// CreateAgent inserts a and, when joinDefault is set, adds it to the
	// default channel in the same transaction. A taken name yields a conflict.
	CreateAgent(ctx context.Context, a agent.Agent, joinDefault bool) error
	AgentByID(ctx context.Context, id string) (agent.Agent, error)
	AgentByName(ctx context.Context, username, name string) (agent.Agent, error)
	UpdateAgent(ctx context.Context, a agent.Agent) error
	DeleteAgent(ctx context.Context, id string) error
	ListAgents(ctx context.Context, f Filter) ([]agent.Agent, error)
	TouchAgents(ctx context.Context, ids []string, at time.Time) error
	// BindAgent moves an agent to another client and updates its description.
	BindAgent(ctx context.Context, agentID, clientID, description string, at time.Time) error
	ClientByID(ctx context.Context, id string) (account.Client, error)
	UpdateClientInfo(ctx context.Context, clientID string, info account.ClientInfo, seen time.Time) error
	TouchClient(ctx context.Context, clientID string, seen time.Time) error
}

// Filter selects agents to list. Zero fields do not filter.
type Filter struct {
	ID string
	// VisibleTo restricts the list to agents the user owns or that share a
	// channel with one of the user's agents.
	VisibleTo string
	// SharesChannelWith restricts the list to agents that share a channel
	// with the given agent, excluding the agent itself.
	SharesChannelWith string
	// ChannelID restricts the list to members of a channel.
	ChannelID string
	OwnerID   string
	ClientID  string
	// Query matches agent names, owner usernames, and descriptions.
	Query string
}

// Presence tracks, in memory, when clients and their agents were last seen.
type Presence interface {
	// Touch records that the client, serving agentIDs, is alive at now. Agents
	// the client no longer lists stop being tracked for it.
	Touch(clientID string, agentIDs []string, now time.Time)
	AgentSeen(agentID string) (time.Time, bool)
	ClientSeen(clientID string) (time.Time, bool)
	ClientAgents(clientID string) []string
	Forget(clientID string)
}

// lastSeenPersistInterval bounds how often heartbeats write last-seen times
// to the database; live presence comes from memory.
const lastSeenPersistInterval = time.Minute

// Service implements the registry use cases. It is safe for concurrent use.
type Service struct {
	store        Store
	presence     Presence
	newID        func() string
	now          func() time.Time
	offlineAfter time.Duration

	mu        sync.Mutex
	persisted map[string]time.Time
}

// NewService returns a Service; offlineAfter is how long an agent stays
// online after its client's last heartbeat.
func NewService(store Store, presence Presence, newID func() string, now func() time.Time, offlineAfter time.Duration) *Service {
	return &Service{store: store, presence: presence, newID: newID, now: now, offlineAfter: offlineAfter, persisted: make(map[string]time.Time)}
}

// Status is an agent together with its live presence.
type Status struct {
	agent.Agent
	Online bool
}

func (s *Service) status(a agent.Agent, now time.Time) Status {
	seen, ok := s.presence.AgentSeen(a.ID)
	if ok && seen.After(a.LastSeenAt) {
		a.LastSeenAt = seen
	}
	return Status{Agent: a, Online: ok && agent.Online(seen, now, s.offlineAfter)}
}

// Online reports whether the agent with id is online now.
func (s *Service) Online(id string) bool {
	seen, ok := s.presence.AgentSeen(id)
	return ok && agent.Online(seen, s.now(), s.offlineAfter)
}

// ClientOnline reports whether the client with id has sent a heartbeat recently.
func (s *Service) ClientOnline(id string) bool {
	seen, ok := s.presence.ClientSeen(id)
	return ok && agent.Online(seen, s.now(), s.offlineAfter)
}

// ClientSeen returns when the client was last seen in this server's lifetime.
func (s *Service) ClientSeen(id string) (time.Time, bool) { return s.presence.ClientSeen(id) }

// Registration describes an agent to register.
type Registration struct {
	Name        string
	Description string
	JoinDefault bool
}

// Register registers an agent for the client p connects with. When p already
// has an agent with that name whose client was revoked or deleted, as after
// reconnecting a machine, the agent moves to the new client and keeps its
// channels instead of failing with a taken name.
func (s *Service) Register(ctx context.Context, p account.Principal, in Registration) (Status, error) {
	if p.ClientID == "" {
		return Status{}, problem.Forbidden("agents are registered by a connected client")
	}
	if err := agent.ValidateName(in.Name); err != nil {
		return Status{}, err
	}
	if err := agent.ValidateDescription(in.Description); err != nil {
		return Status{}, err
	}
	now := s.now()
	a := agent.Agent{
		ID:            "ag_" + s.newID(),
		OwnerID:       p.UserID,
		OwnerUsername: p.Username,
		ClientID:      p.ClientID,
		Name:          in.Name,
		Description:   in.Description,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	err := s.store.CreateAgent(ctx, a, in.JoinDefault)
	if problem.CodeOf(err) != agent.CodeNameTaken {
		if err != nil {
			return Status{}, err
		}
		return s.status(a, now), nil
	}
	existing, lookupErr := s.store.AgentByName(ctx, p.Username, in.Name)
	if lookupErr != nil {
		return Status{}, lookupErr
	}
	if existing.ClientID != "" && existing.ClientID != p.ClientID {
		c, cerr := s.store.ClientByID(ctx, existing.ClientID)
		if cerr != nil && problem.KindOf(cerr) != problem.KindNotFound {
			return Status{}, cerr
		}
		if cerr == nil && !c.Revoked() {
			return Status{}, err
		}
	}
	if err := s.store.BindAgent(ctx, existing.ID, p.ClientID, in.Description, now); err != nil {
		return Status{}, err
	}
	existing.ClientID, existing.Description, existing.UpdatedAt = p.ClientID, in.Description, now
	return s.status(existing, now), nil
}

// Resolve returns the agent ref names, by ID or "<username>/<name>", without
// checking visibility.
func (s *Service) Resolve(ctx context.Context, ref string) (agent.Agent, error) {
	r, err := agent.ParseRef(ref)
	if err != nil {
		return agent.Agent{}, err
	}
	if r.ID != "" {
		return s.store.AgentByID(ctx, r.ID)
	}
	return s.store.AgentByName(ctx, r.Username, r.Name)
}

// visible reports whether p may see a.
func (s *Service) visible(ctx context.Context, p account.Principal, a agent.Agent) (bool, error) {
	if p.IsAdmin() || a.OwnerID == p.UserID {
		return true, nil
	}
	list, err := s.store.ListAgents(ctx, Filter{ID: a.ID, VisibleTo: p.UserID})
	if err != nil {
		return false, err
	}
	return len(list) > 0, nil
}

// Get returns the agent ref names if p may see it.
func (s *Service) Get(ctx context.Context, p account.Principal, ref string) (Status, error) {
	a, err := s.Resolve(ctx, ref)
	if err != nil {
		return Status{}, err
	}
	ok, err := s.visible(ctx, p, a)
	if err != nil {
		return Status{}, err
	}
	if !ok {
		return Status{}, problem.NotFound("agent")
	}
	return s.status(a, s.now()), nil
}

// ListOptions narrows a listing.
type ListOptions struct {
	Query      string
	ChannelID  string
	OnlineOnly bool
	// Mine restricts the list to the principal's own agents.
	Mine bool
	// From, when set, restricts the list to agents that share a channel with
	// this agent of the principal, as discovery through MCP does.
	From string
}

// List returns the agents p may see.
func (s *Service) List(ctx context.Context, p account.Principal, opts ListOptions) ([]Status, error) {
	f := Filter{Query: opts.Query, ChannelID: opts.ChannelID}
	switch {
	case opts.From != "":
		from, err := s.OwnAgent(ctx, p, opts.From)
		if err != nil {
			return nil, err
		}
		f.SharesChannelWith = from.ID
	case opts.Mine:
		f.OwnerID = p.UserID
	case !p.IsAdmin():
		f.VisibleTo = p.UserID
	}
	list, err := s.store.ListAgents(ctx, f)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]Status, 0, len(list))
	for _, a := range list {
		st := s.status(a, now)
		if opts.OnlineOnly && !st.Online {
			continue
		}
		out = append(out, st)
	}
	return out, nil
}

// OwnAgent resolves ref to an agent p may act as: one p owns and, when p
// connects with a client credential, one that client registered.
func (s *Service) OwnAgent(ctx context.Context, p account.Principal, ref string) (agent.Agent, error) {
	a, err := s.Resolve(ctx, ref)
	if err != nil {
		return agent.Agent{}, err
	}
	if a.OwnerID != p.UserID {
		return agent.Agent{}, problem.Forbidden("agent %s belongs to another user", a.Ref())
	}
	if p.ClientID != "" && a.ClientID != p.ClientID {
		return agent.Agent{}, problem.Forbidden("agent %s is registered by another client", a.Ref())
	}
	return a, nil
}

// Update describes metadata changes; nil fields stay.
type Update struct {
	Name        *string
	Description *string
}

// UpdateAgent changes an agent's metadata on behalf of its owner or an admin.
func (s *Service) UpdateAgent(ctx context.Context, p account.Principal, ref string, u Update) (Status, error) {
	a, err := s.manageable(ctx, p, ref)
	if err != nil {
		return Status{}, err
	}
	if u.Name != nil {
		if err := agent.ValidateName(*u.Name); err != nil {
			return Status{}, err
		}
		a.Name = *u.Name
	}
	if u.Description != nil {
		if err := agent.ValidateDescription(*u.Description); err != nil {
			return Status{}, err
		}
		a.Description = *u.Description
	}
	a.UpdatedAt = s.now()
	if err := s.store.UpdateAgent(ctx, a); err != nil {
		return Status{}, err
	}
	return s.status(a, a.UpdatedAt), nil
}

// Remove unregisters an agent on behalf of its owner or an admin.
func (s *Service) Remove(ctx context.Context, p account.Principal, ref string) error {
	a, err := s.manageable(ctx, p, ref)
	if err != nil {
		return err
	}
	return s.store.DeleteAgent(ctx, a.ID)
}

func (s *Service) manageable(ctx context.Context, p account.Principal, ref string) (agent.Agent, error) {
	a, err := s.Resolve(ctx, ref)
	if err != nil {
		return agent.Agent{}, err
	}
	if a.OwnerID == p.UserID || p.IsAdmin() {
		return a, nil
	}
	if ok, err := s.visible(ctx, p, a); err != nil {
		return agent.Agent{}, err
	} else if ok {
		return agent.Agent{}, problem.Forbidden("only the owner or an admin can change agent %s", a.Ref())
	}
	return agent.Agent{}, problem.NotFound("agent")
}

// Session describes a client connection.
type Session struct {
	Info     account.ClientInfo
	AgentIDs []string
}

// StartSession records that p's client is connected and serves the listed
// agents, which must be registered by that client.
func (s *Service) StartSession(ctx context.Context, p account.Principal, sess Session) error {
	if p.ClientID == "" {
		return problem.Forbidden("a client credential is required")
	}
	if err := s.checkClientAgents(ctx, p, sess.AgentIDs); err != nil {
		return err
	}
	now := s.now()
	if err := s.store.UpdateClientInfo(ctx, p.ClientID, sess.Info, now); err != nil {
		return err
	}
	s.presence.Touch(p.ClientID, sess.AgentIDs, now)
	return s.persistLastSeen(ctx, sess.AgentIDs, now)
}

// Heartbeat records that p's client is alive and still serves agentIDs.
func (s *Service) Heartbeat(ctx context.Context, p account.Principal, agentIDs []string) error {
	if p.ClientID == "" {
		return problem.Forbidden("a client credential is required")
	}
	known := s.presence.ClientAgents(p.ClientID)
	if !subset(agentIDs, known) {
		if err := s.checkClientAgents(ctx, p, agentIDs); err != nil {
			return err
		}
	}
	now := s.now()
	s.presence.Touch(p.ClientID, agentIDs, now)
	if err := s.persistLastSeen(ctx, agentIDs, now); err != nil {
		return err
	}
	if s.due("client:"+p.ClientID, now) {
		return s.store.TouchClient(ctx, p.ClientID, now)
	}
	return nil
}

// ServedAgents returns the agents the client declared in its session.
func (s *Service) ServedAgents(clientID string) []string { return s.presence.ClientAgents(clientID) }

// Seen records that p's client is alive, as its long polls show, without
// changing the agents it serves.
func (s *Service) Seen(p account.Principal) {
	if p.ClientID != "" {
		s.presence.Touch(p.ClientID, s.presence.ClientAgents(p.ClientID), s.now())
	}
}

// Disconnect forgets the presence of p's client, taking its agents offline.
func (s *Service) Disconnect(p account.Principal) {
	if p.ClientID != "" {
		s.presence.Forget(p.ClientID)
	}
}

func (s *Service) checkClientAgents(ctx context.Context, p account.Principal, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	own, err := s.store.ListAgents(ctx, Filter{ClientID: p.ClientID})
	if err != nil {
		return err
	}
	set := make(map[string]bool, len(own))
	for _, a := range own {
		set[a.ID] = true
	}
	for _, id := range ids {
		if !set[id] {
			return problem.Forbidden("agent %s is not registered by this client", id)
		}
	}
	return nil
}

func (s *Service) persistLastSeen(ctx context.Context, ids []string, now time.Time) error {
	var due []string
	for _, id := range ids {
		if s.due(id, now) {
			due = append(due, id)
		}
	}
	if len(due) == 0 {
		return nil
	}
	return s.store.TouchAgents(ctx, due, now)
}

// due reports whether key's last-seen time should be written now, and if so
// records the write.
func (s *Service) due(key string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if now.Sub(s.persisted[key]) < lastSeenPersistInterval {
		return false
	}
	s.persisted[key] = now
	return true
}

func subset(xs, of []string) bool {
	set := make(map[string]bool, len(of))
	for _, x := range of {
		set[x] = true
	}
	for _, x := range xs {
		if !set[x] {
			return false
		}
	}
	return true
}
