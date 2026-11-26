package mcptools

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maple52046/agent-grid/internal/app/accounts"
	"github.com/maple52046/agent-grid/internal/app/channels"
	"github.com/maple52046/agent-grid/internal/app/messaging"
	"github.com/maple52046/agent-grid/internal/app/registry"
	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/message"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// principalKey stores the authenticated principal in auth.TokenInfo.Extra.
const principalKey = "agentgrid.principal"

// ServerBackend runs the tools in the server process.
type ServerBackend struct {
	Registry  *registry.Service
	Channels  *channels.Service
	Messaging *messaging.Service
}

// NewHandler returns the /mcp endpoint: a stateless Streamable HTTP MCP server
// that accepts client credentials as bearer tokens.
func NewHandler(acc *accounts.Service, b *ServerBackend, version string) http.Handler {
	s := mcp.NewServer(&mcp.Implementation{Name: "agentgrid", Version: version}, &mcp.ServerOptions{Instructions: Instructions})
	Register(s, b)
	// Stateless mode needs no session cleanup and is the only mode MCP clients
	// of protocol version 2026-07-28 accept.
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, &mcp.StreamableHTTPOptions{Stateless: true})
	verify := func(ctx context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		p, err := acc.AuthenticateClient(ctx, token)
		if problem.KindOf(err) == problem.KindUnauthenticated {
			return nil, fmt.Errorf("%w: %w", auth.ErrInvalidToken, err)
		}
		if err != nil {
			return nil, err
		}
		return &auth.TokenInfo{UserID: p.UserID, Extra: map[string]any{principalKey: p}}, nil
	}
	// Client credentials do not expire (they are revoked instead), so the
	// middleware must accept tokens without an expiration.
	return auth.RequireBearerToken(verify, &auth.RequireBearerTokenOptions{AllowMissingExpiration: true})(h)
}

func principal(extra *mcp.RequestExtra) (account.Principal, error) {
	if extra != nil && extra.TokenInfo != nil {
		if p, ok := extra.TokenInfo.Extra[principalKey].(account.Principal); ok {
			return p, nil
		}
	}
	return account.Principal{}, problem.Unauthenticated("no credential")
}

// from resolves the caller's acting agent: the named one, or the client's
// only agent.
func (b *ServerBackend) from(ctx context.Context, p account.Principal, ref string) (string, error) {
	if ref != "" {
		a, err := b.Registry.OwnAgent(ctx, p, ref)
		if err != nil {
			return "", err
		}
		return a.ID, nil
	}
	own, err := b.Registry.List(ctx, p, registry.ListOptions{Mine: true})
	if err != nil {
		return "", err
	}
	var names, ids []string
	for _, a := range own {
		if a.ClientID == p.ClientID {
			names, ids = append(names, a.Ref()), append(ids, a.ID)
		}
	}
	switch len(ids) {
	case 1:
		return ids[0], nil
	case 0:
		return "", problem.Invalid("no_agent", "this client has no registered agent; run agentgrid agent add")
	default:
		return "", problem.Invalid("from_required", "set from to one of your agents: %s", strings.Join(names, ", "))
	}
}

// toolError turns a problem into an error whose text starts with its code.
func toolError(err error) error {
	if p, ok := problem.As(err); ok {
		return errors.New(p.Error())
	}
	return err
}

// ListAgents implements Backend.
func (b *ServerBackend) ListAgents(ctx context.Context, extra *mcp.RequestExtra, in ListAgentsInput) ([]Agent, error) {
	p, err := principal(extra)
	if err != nil {
		return nil, toolError(err)
	}
	from, err := b.from(ctx, p, in.From)
	if err != nil {
		return nil, toolError(err)
	}
	opts := registry.ListOptions{From: from, Query: in.Query, OnlineOnly: !in.IncludeOffline}
	if in.Channel != "" {
		ch, err := b.Channels.Resolve(ctx, in.Channel)
		if err != nil {
			return nil, toolError(err)
		}
		opts.ChannelID = ch.ID
	}
	list, err := b.Registry.List(ctx, p, opts)
	if err != nil {
		return nil, toolError(err)
	}
	out := make([]Agent, 0, len(list))
	for _, a := range list {
		out = append(out, Agent{ID: a.ID, Ref: a.Ref(), Name: a.Name, Description: a.Description, Owner: a.OwnerUsername, Online: a.Online, LastSeen: formatTime(a.LastSeenAt)})
	}
	return out, nil
}

// ListChannels implements Backend.
func (b *ServerBackend) ListChannels(ctx context.Context, extra *mcp.RequestExtra, in ListChannelsInput) ([]Channel, error) {
	p, err := principal(extra)
	if err != nil {
		return nil, toolError(err)
	}
	opts := channels.ListOptions{Query: in.Query}
	if !in.All {
		if opts.Agent, err = b.from(ctx, p, in.From); err != nil {
			return nil, toolError(err)
		}
	}
	list, err := b.Channels.List(ctx, p, opts)
	if err != nil {
		return nil, toolError(err)
	}
	out := make([]Channel, 0, len(list))
	for _, c := range list {
		out = append(out, Channel{Name: c.Name(), Description: c.Description, Owner: c.OwnerUsername, Members: c.MemberCount, Online: c.OnlineCount, Member: c.IsMember})
	}
	return out, nil
}

// Send implements Backend.
func (b *ServerBackend) Send(ctx context.Context, extra *mcp.RequestExtra, in SendInput) (Message, error) {
	p, err := principal(extra)
	if err != nil {
		return Message{}, toolError(err)
	}
	from, err := b.from(ctx, p, in.From)
	if err != nil {
		return Message{}, toolError(err)
	}
	m, err := b.Messaging.Send(ctx, p, messaging.SendInput{
		Channel:       in.Channel,
		From:          from,
		To:            in.To,
		Content:       in.Content,
		Timeout:       time.Duration(in.TimeoutSeconds) * time.Second,
		CorrelationID: in.CorrelationID,
	})
	if err != nil {
		return Message{}, toolError(err)
	}
	if w := sendWait(in); w > 0 {
		if m, err = b.Messaging.Get(ctx, p, m.ID, w); err != nil {
			return Message{}, toolError(err)
		}
	}
	return messageOut(m), nil
}

// GetMessage implements Backend.
func (b *ServerBackend) GetMessage(ctx context.Context, extra *mcp.RequestExtra, id string, wait time.Duration) (Message, error) {
	p, err := principal(extra)
	if err != nil {
		return Message{}, toolError(err)
	}
	m, err := b.Messaging.Get(ctx, p, id, wait)
	if err != nil {
		return Message{}, toolError(err)
	}
	return messageOut(m), nil
}

func messageOut(m message.Message) Message {
	return Message{
		MessageID:    m.ID,
		Status:       string(m.Status),
		Channel:      m.ChannelName,
		From:         m.SenderRef,
		To:           m.ReceiverRef,
		Reply:        m.Reply,
		ErrorCode:    m.ErrorCode,
		ErrorMessage: m.ErrorMessage,
	}
}
