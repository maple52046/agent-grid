package mcptools

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maple52046/agent-grid/internal/adapter/serverapi"
	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// BridgeBackend runs the tools through the HTTP API on behalf of one local
// agent: every message it sends comes from that agent, whatever the model
// asks for.
type BridgeBackend struct {
	Client *serverapi.Client
	// AgentID and AgentRef identify the local agent the bridge acts as.
	AgentID  string
	AgentRef string
}

// NewBridge returns an MCP server for the stdio bridge.
func NewBridge(b *BridgeBackend, version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "agentgrid", Version: version}, &mcp.ServerOptions{
		Instructions: Instructions + "\nYou act as the AgentGrid agent " + b.AgentRef + ".",
	})
	Register(s, b)
	return s
}

func (b *BridgeBackend) checkFrom(from string) error {
	if from != "" && from != b.AgentID && from != b.AgentRef {
		return fmt.Errorf("forbidden: this bridge acts as %s only", b.AgentRef)
	}
	return nil
}

func bridgeError(err error) error {
	if p, ok := problem.As(err); ok {
		return errors.New(p.Error())
	}
	return err
}

// ListAgents implements Backend.
func (b *BridgeBackend) ListAgents(ctx context.Context, _ *mcp.RequestExtra, in ListAgentsInput) ([]Agent, error) {
	if err := b.checkFrom(in.From); err != nil {
		return nil, err
	}
	q := url.Values{"from": {b.AgentID}}
	if in.Query != "" {
		q.Set("q", in.Query)
	}
	if in.Channel != "" {
		q.Set("channel", in.Channel)
	}
	if !in.IncludeOffline {
		q.Set("status", "online")
	}
	list, err := b.Client.ListAgents(ctx, q)
	if err != nil {
		return nil, bridgeError(err)
	}
	out := make([]Agent, 0, len(list))
	for _, a := range list {
		var seen string
		if a.LastSeenAt != nil {
			seen = formatTime(*a.LastSeenAt)
		}
		out = append(out, Agent{ID: a.ID, Ref: a.Ref, Name: a.Name, Description: a.Description, Owner: a.OwnerUsername, Online: a.Online, LastSeen: seen})
	}
	return out, nil
}

// ListChannels implements Backend.
func (b *BridgeBackend) ListChannels(ctx context.Context, _ *mcp.RequestExtra, in ListChannelsInput) ([]Channel, error) {
	if err := b.checkFrom(in.From); err != nil {
		return nil, err
	}
	q := url.Values{}
	if !in.All {
		q.Set("agent", b.AgentID)
	}
	if in.Query != "" {
		q.Set("q", in.Query)
	}
	list, err := b.Client.ListChannels(ctx, q)
	if err != nil {
		return nil, bridgeError(err)
	}
	out := make([]Channel, 0, len(list))
	for _, c := range list {
		out = append(out, Channel{Name: c.Name, Description: c.Description, Owner: c.OwnerUsername, Members: c.MemberCount, Online: c.OnlineCount, Member: c.IsMember})
	}
	return out, nil
}

// Send implements Backend.
func (b *BridgeBackend) Send(ctx context.Context, _ *mcp.RequestExtra, in SendInput) (Message, error) {
	if err := b.checkFrom(in.From); err != nil {
		return Message{}, err
	}
	m, err := b.Client.Send(ctx, wire.SendMessageRequest{
		Channel:        in.Channel,
		From:           b.AgentID,
		To:             in.To,
		Content:        in.Content,
		TimeoutSeconds: in.TimeoutSeconds,
		CorrelationID:  in.CorrelationID,
	})
	if err != nil {
		return Message{}, bridgeError(err)
	}
	if w := sendWait(in); w > 0 {
		if m, err = b.Client.GetMessage(ctx, m.ID, w); err != nil {
			return Message{}, bridgeError(err)
		}
	}
	return wireOut(m), nil
}

// GetMessage implements Backend.
func (b *BridgeBackend) GetMessage(ctx context.Context, _ *mcp.RequestExtra, id string, wait time.Duration) (Message, error) {
	m, err := b.Client.GetMessage(ctx, id, wait)
	if err != nil {
		return Message{}, bridgeError(err)
	}
	return wireOut(m), nil
}

func wireOut(m wire.Message) Message {
	return Message{
		MessageID:    m.ID,
		Status:       m.Status,
		Channel:      m.Channel,
		From:         m.From,
		To:           m.To,
		Reply:        m.Reply,
		ErrorCode:    m.ErrorCode,
		ErrorMessage: m.ErrorMessage,
	}
}
