// Package channels implements channel management: creating and deleting
// channels, adding and removing member agents, and invitations that let the
// owner of an agent decide whether it joins another user's channel.
package channels

import (
	"context"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/agent"
	"github.com/maple52046/agent-grid/internal/domain/channel"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// Store persists channels, memberships, and invitations.
type Store interface {
	// CreateChannel inserts c; a taken name yields a conflict problem.
	CreateChannel(ctx context.Context, c channel.Channel) error
	ChannelByID(ctx context.Context, id string) (channel.Channel, error)
	ChannelByName(ctx context.Context, namespace, slug string) (channel.Channel, error)
	ListChannels(ctx context.Context, f Filter) ([]Summary, error)
	UpdateChannel(ctx context.Context, c channel.Channel) error
	DeleteChannel(ctx context.Context, id string) error

	// AddMember adds the agent to the channel; adding a member twice is a no-op.
	AddMember(ctx context.Context, channelID, agentID string, at time.Time) error
	RemoveMember(ctx context.Context, channelID, agentID string) error
	IsMember(ctx context.Context, channelID, agentID string) (bool, error)
	ListMembers(ctx context.Context, channelID string) ([]Member, error)
	// HasMemberOwnedBy reports whether any member agent belongs to userID.
	HasMemberOwnedBy(ctx context.Context, channelID, userID string) (bool, error)

	// CreateInvitation inserts inv; a second pending invitation for the same
	// agent and channel yields a conflict problem.
	CreateInvitation(ctx context.Context, inv channel.Invitation) error
	InvitationByID(ctx context.Context, id string) (channel.Invitation, error)
	// DecideInvitation sets the status of a pending invitation and, for an
	// accepted one, adds the member in the same transaction.
	DecideInvitation(ctx context.Context, id string, status channel.InvitationStatus, at time.Time) error
	ListInvitations(ctx context.Context, f InvitationFilter) ([]InvitationView, error)
}

// Agents resolves agents and reports their presence.
type Agents interface {
	Resolve(ctx context.Context, ref string) (agent.Agent, error)
	Online(id string) bool
}

// Filter selects channels. Zero fields do not filter.
type Filter struct {
	// RelatedTo restricts the list to channels the user owns or in which the
	// user owns a member agent.
	RelatedTo string
	// AgentID restricts the list to channels the agent belongs to.
	AgentID string
	Query   string
}

// Summary is a channel with its members' agent and owner IDs.
type Summary struct {
	channel.Channel
	Members []MemberRef
}

// MemberRef identifies a member agent and its owner.
type MemberRef struct {
	AgentID string
	OwnerID string
}

// Member is a member agent and when it joined.
type Member struct {
	agent.Agent
	JoinedAt time.Time
}

// InvitationFilter selects invitations. Zero fields do not filter.
type InvitationFilter struct {
	// UserID restricts the list to invitations for the user's agents and to
	// invitations into channels the user owns or sent.
	UserID string
	Status channel.InvitationStatus
}

// InvitationView is an invitation with the names a person reads.
type InvitationView struct {
	channel.Invitation
	ChannelName       string
	ChannelOwnerID    string
	AgentRef          string
	AgentOwnerID      string
	InvitedByUsername string
}

// Service implements the channel use cases. It is safe for concurrent use.
type Service struct {
	store  Store
	agents Agents
	newID  func() string
	now    func() time.Time
}

// NewService returns a Service.
func NewService(store Store, agents Agents, newID func() string, now func() time.Time) *Service {
	return &Service{store: store, agents: agents, newID: newID, now: now}
}

// View is a channel as one principal sees it.
type View struct {
	channel.Channel
	MemberCount int
	OnlineCount int
	// MembersVisible reports whether the principal may list the members.
	MembersVisible bool
	// IsMember reports whether one of the principal's agents is a member.
	IsMember bool
}

// Resolve returns the channel ref names, by ID or by name.
func (s *Service) Resolve(ctx context.Context, ref string) (channel.Channel, error) {
	if c, err := s.store.ChannelByID(ctx, ref); err == nil || problem.KindOf(err) != problem.KindNotFound {
		return c, err
	}
	ns, slug, err := channel.ParseName(ref)
	if err != nil {
		return channel.Channel{}, problem.NotFound("channel")
	}
	return s.store.ChannelByName(ctx, ns, slug)
}

// NewChannel describes a channel to create.
type NewChannel struct {
	Slug        string
	Description string
	// System creates an unprefixed channel; only admins may.
	System bool
}

// Create creates a channel. A user channel's name is prefixed with the
// creator's username, so names are unique globally and per owner at once.
func (s *Service) Create(ctx context.Context, p account.Principal, in NewChannel) (View, error) {
	if in.System && !p.IsAdmin() {
		return View{}, problem.Forbidden("only admins can create system channels")
	}
	if err := channel.ValidateSlug(in.Slug); err != nil {
		return View{}, err
	}
	if err := channel.ValidateDescription(in.Description); err != nil {
		return View{}, err
	}
	c := channel.Channel{
		ID:            "ch_" + s.newID(),
		Slug:          in.Slug,
		Description:   in.Description,
		OwnerID:       p.UserID,
		OwnerUsername: p.Username,
		CreatedAt:     s.now(),
	}
	if in.System {
		c.OwnerID, c.OwnerUsername = "", ""
	} else {
		c.Namespace = p.Username
	}
	if err := s.store.CreateChannel(ctx, c); err != nil {
		return View{}, err
	}
	return View{Channel: c, MembersVisible: true}, nil
}

// ListOptions narrows a listing.
type ListOptions struct {
	Query string
	// Related restricts the list to channels the principal owns or takes part in.
	Related bool
	// Agent, when set, restricts the list to channels of this agent of the
	// principal, as MCP listing does.
	Agent string
}

// List returns channel summaries. Every user may list every channel's basic
// information; member lists stay restricted (see Members).
func (s *Service) List(ctx context.Context, p account.Principal, opts ListOptions) ([]View, error) {
	f := Filter{Query: opts.Query}
	if opts.Related {
		f.RelatedTo = p.UserID
	}
	if opts.Agent != "" {
		a, err := s.agents.Resolve(ctx, opts.Agent)
		if err != nil {
			return nil, err
		}
		if a.OwnerID != p.UserID {
			return nil, problem.Forbidden("agent %s belongs to another user", a.Ref())
		}
		f.AgentID = a.ID
	}
	list, err := s.store.ListChannels(ctx, f)
	if err != nil {
		return nil, err
	}
	out := make([]View, 0, len(list))
	for _, c := range list {
		out = append(out, s.view(p, c))
	}
	return out, nil
}

func (s *Service) view(p account.Principal, c Summary) View {
	v := View{Channel: c.Channel, MemberCount: len(c.Members)}
	for _, m := range c.Members {
		if s.agents.Online(m.AgentID) {
			v.OnlineCount++
		}
		if m.OwnerID == p.UserID {
			v.IsMember = true
		}
	}
	v.MembersVisible = p.IsAdmin() || (c.OwnerID != "" && c.OwnerID == p.UserID) || v.IsMember
	return v
}

// Get returns one channel.
func (s *Service) Get(ctx context.Context, p account.Principal, ref string) (View, error) {
	c, err := s.Resolve(ctx, ref)
	if err != nil {
		return View{}, err
	}
	members, err := s.store.ListMembers(ctx, c.ID)
	if err != nil {
		return View{}, err
	}
	sum := Summary{Channel: c}
	for _, m := range members {
		sum.Members = append(sum.Members, MemberRef{AgentID: m.ID, OwnerID: m.OwnerID})
	}
	return s.view(p, sum), nil
}

// MemberStatus is a member with its live presence.
type MemberStatus struct {
	Member
	Online bool
}

// Members lists a channel's members for its owner, admins, and owners of
// member agents. Others get a forbidden problem: agents are discoverable only
// through a shared channel.
func (s *Service) Members(ctx context.Context, p account.Principal, ref string) ([]MemberStatus, error) {
	c, err := s.Resolve(ctx, ref)
	if err != nil {
		return nil, err
	}
	if !channel.CanManage(p, c) {
		ok, err := s.store.HasMemberOwnedBy(ctx, c.ID, p.UserID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, problem.Forbidden("members of %s are visible to its members only", c.Name())
		}
	}
	members, err := s.store.ListMembers(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	out := make([]MemberStatus, 0, len(members))
	for _, m := range members {
		out = append(out, MemberStatus{Member: m, Online: s.agents.Online(m.ID)})
	}
	return out, nil
}

// UpdateDescription changes a channel's description.
func (s *Service) UpdateDescription(ctx context.Context, p account.Principal, ref, description string) (View, error) {
	c, err := s.manageable(ctx, p, ref)
	if err != nil {
		return View{}, err
	}
	if err := channel.ValidateDescription(description); err != nil {
		return View{}, err
	}
	c.Description = description
	if err := s.store.UpdateChannel(ctx, c); err != nil {
		return View{}, err
	}
	return s.Get(ctx, p, c.ID)
}

// Delete deletes a channel. The default channel cannot be deleted.
func (s *Service) Delete(ctx context.Context, p account.Principal, ref string) error {
	c, err := s.manageable(ctx, p, ref)
	if err != nil {
		return err
	}
	if c.IsDefault {
		return problem.New(problem.KindForbidden, channel.CodeDefaultLocked, "the default channel cannot be deleted")
	}
	return s.store.DeleteChannel(ctx, c.ID)
}

func (s *Service) manageable(ctx context.Context, p account.Principal, ref string) (channel.Channel, error) {
	c, err := s.Resolve(ctx, ref)
	if err != nil {
		return channel.Channel{}, err
	}
	if !channel.CanManage(p, c) {
		return channel.Channel{}, problem.Forbidden("only the owner or an admin can manage %s", c.Name())
	}
	return c, nil
}

// AddResult reports whether an agent joined directly or was invited.
type AddResult struct {
	Joined     bool
	Invitation *InvitationView
}

// AddMember adds an agent to a channel. The principal's own agents join
// directly where the principal may (the default channel and channels the
// principal manages); another owner's agent is invited and joins once its
// owner accepts.
func (s *Service) AddMember(ctx context.Context, p account.Principal, channelRef, agentRef string) (AddResult, error) {
	c, err := s.Resolve(ctx, channelRef)
	if err != nil {
		return AddResult{}, err
	}
	a, err := s.agents.Resolve(ctx, agentRef)
	if err != nil {
		return AddResult{}, err
	}
	member, err := s.store.IsMember(ctx, c.ID, a.ID)
	if err != nil {
		return AddResult{}, err
	}
	if member {
		return AddResult{Joined: true}, nil
	}
	if a.OwnerID == p.UserID && channel.CanJoinDirectly(p, c) {
		if err := s.store.AddMember(ctx, c.ID, a.ID, s.now()); err != nil {
			return AddResult{}, err
		}
		return AddResult{Joined: true}, nil
	}
	if !channel.CanManage(p, c) {
		return AddResult{}, problem.Forbidden("only the owner of %s can invite agents into it", c.Name())
	}
	inv := channel.Invitation{
		ID:        "inv_" + s.newID(),
		ChannelID: c.ID,
		AgentID:   a.ID,
		InvitedBy: p.UserID,
		Status:    channel.InvitationPending,
		CreatedAt: s.now(),
	}
	if err := s.store.CreateInvitation(ctx, inv); err != nil {
		return AddResult{}, err
	}
	view := InvitationView{Invitation: inv, ChannelName: c.Name(), ChannelOwnerID: c.OwnerID, AgentRef: a.Ref(), AgentOwnerID: a.OwnerID, InvitedByUsername: p.Username}
	return AddResult{Invitation: &view}, nil
}

// RemoveMember removes an agent from a channel: its owner may take it out of
// any channel, and the channel's manager may remove any member.
func (s *Service) RemoveMember(ctx context.Context, p account.Principal, channelRef, agentRef string) error {
	c, err := s.Resolve(ctx, channelRef)
	if err != nil {
		return err
	}
	a, err := s.agents.Resolve(ctx, agentRef)
	if err != nil {
		return err
	}
	if a.OwnerID != p.UserID && !channel.CanManage(p, c) {
		return problem.Forbidden("only the agent's owner or the channel's manager can remove it")
	}
	return s.store.RemoveMember(ctx, c.ID, a.ID)
}

// ListInvitations returns invitations for p's agents and into p's channels.
// Admins see every invitation.
func (s *Service) ListInvitations(ctx context.Context, p account.Principal, status channel.InvitationStatus) ([]InvitationView, error) {
	f := InvitationFilter{Status: status}
	if !p.IsAdmin() {
		f.UserID = p.UserID
	}
	return s.store.ListInvitations(ctx, f)
}

// Decide accepts or declines an invitation on behalf of the invited agent's
// owner. The channel's manager may instead cancel it by declining.
func (s *Service) Decide(ctx context.Context, p account.Principal, invitationID string, accept bool) error {
	inv, err := s.store.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	if inv.Status != channel.InvitationPending {
		return problem.New(problem.KindConflict, "invitation_decided", "the invitation is already %s", inv.Status)
	}
	a, err := s.agents.Resolve(ctx, inv.AgentID)
	if err != nil {
		return err
	}
	c, err := s.store.ChannelByID(ctx, inv.ChannelID)
	if err != nil {
		return err
	}
	switch {
	case a.OwnerID == p.UserID:
		status := channel.InvitationDeclined
		if accept {
			status = channel.InvitationAccepted
		}
		return s.store.DecideInvitation(ctx, inv.ID, status, s.now())
	case !accept && channel.CanManage(p, c):
		return s.store.DecideInvitation(ctx, inv.ID, channel.InvitationCanceled, s.now())
	default:
		return problem.Forbidden("only the invited agent's owner can accept the invitation")
	}
}

// IsMember reports whether the agent belongs to the channel.
func (s *Service) IsMember(ctx context.Context, channelID, agentID string) (bool, error) {
	return s.store.IsMember(ctx, channelID, agentID)
}
