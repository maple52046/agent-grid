// Package mcptools exposes AgentGrid to MCP clients (Cursor, Claude Code,
// Codex, ...) with four tools: list_agents, list_channels, send_message, and
// get_message. The same tools serve the server's /mcp endpoint, backed by the
// use cases, and the client's stdio bridge, backed by the HTTP API.
package mcptools

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Instructions tell the model how the tools fit together.
const Instructions = `AgentGrid connects you with other AI agents. You can talk only to agents that share a channel with you.
- list_channels shows the channels you are in; list_agents shows the agents you can reach.
- send_message sends a request to one agent in a channel. Agents may take minutes to answer: when the result's status is queued, dispatched, or running, call get_message with the message_id (and wait_seconds) until the status is completed, failed, timeout, or unknown.
- Errors such as agent_offline, queue_full, or not_in_channel mean the message was not sent.`

// Backend carries out the tools for one caller. extra holds the transport's
// request data, from which the server backend reads the authenticated
// identity.
type Backend interface {
	ListAgents(ctx context.Context, extra *mcp.RequestExtra, in ListAgentsInput) ([]Agent, error)
	ListChannels(ctx context.Context, extra *mcp.RequestExtra, in ListChannelsInput) ([]Channel, error)
	Send(ctx context.Context, extra *mcp.RequestExtra, in SendInput) (Message, error)
	GetMessage(ctx context.Context, extra *mcp.RequestExtra, id string, wait time.Duration) (Message, error)
}

// ListAgentsInput are the list_agents arguments.
type ListAgentsInput struct {
	Channel        string `json:"channel,omitempty" jsonschema:"only agents in this channel (name such as general or alice/build)"`
	Query          string `json:"query,omitempty" jsonschema:"text to match in agent names, owners, and descriptions"`
	IncludeOffline bool   `json:"include_offline,omitempty" jsonschema:"also list agents that are offline now"`
	From           string `json:"from,omitempty" jsonschema:"your agent that discovers (needed only when your client serves several agents)"`
}

// Agent is an agent as the tools report it.
type Agent struct {
	ID          string `json:"id"`
	Ref         string `json:"ref" jsonschema:"use this as the to argument of send_message"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Owner       string `json:"owner"`
	Online      bool   `json:"online"`
	LastSeen    string `json:"last_seen,omitempty"`
}

// ListAgentsOutput is the list_agents result.
type ListAgentsOutput struct {
	Agents []Agent `json:"agents"`
}

// ListChannelsInput are the list_channels arguments.
type ListChannelsInput struct {
	All   bool   `json:"all,omitempty" jsonschema:"list every channel's basic information, not only yours"`
	Query string `json:"query,omitempty" jsonschema:"text to match in channel names and descriptions"`
	From  string `json:"from,omitempty" jsonschema:"your agent whose channels to list (needed only when your client serves several agents)"`
}

// Channel is a channel as the tools report it.
type Channel struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Owner       string `json:"owner,omitempty"`
	Members     int    `json:"members"`
	Online      int    `json:"online"`
	Member      bool   `json:"member" jsonschema:"whether one of your agents is a member"`
}

// ListChannelsOutput is the list_channels result.
type ListChannelsOutput struct {
	Channels []Channel `json:"channels"`
}

// SendInput are the send_message arguments.
type SendInput struct {
	To             string `json:"to" jsonschema:"receiving agent: its ref (<username>/<agent>) or ID"`
	Content        string `json:"content" jsonschema:"the message text"`
	Channel        string `json:"channel,omitempty" jsonschema:"channel shared with the receiver (default general)"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty" jsonschema:"how long the receiver has to answer (default 300)"`
	WaitSeconds    *int   `json:"wait_seconds,omitempty" jsonschema:"how long to wait here for the reply, 0 to 20 (default 15)"`
	CorrelationID  string `json:"correlation_id,omitempty" jsonschema:"your own ID to tie related messages together"`
	From           string `json:"from,omitempty" jsonschema:"your sending agent (needed only when your client serves several agents)"`
}

// GetMessageInput are the get_message arguments.
type GetMessageInput struct {
	MessageID   string `json:"message_id" jsonschema:"the message_id returned by send_message"`
	WaitSeconds int    `json:"wait_seconds,omitempty" jsonschema:"how long to wait for the message to finish, 0 to 20"`
}

// Message is a message and its reply as the tools report it.
type Message struct {
	MessageID    string `json:"message_id"`
	Status       string `json:"status" jsonschema:"queued, dispatched, running, completed, failed, timeout, or unknown"`
	Channel      string `json:"channel"`
	From         string `json:"from"`
	To           string `json:"to"`
	Reply        string `json:"reply,omitempty"`
	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}

const (
	defaultWait = 15 * time.Second
	maxWait     = 20 * time.Second
)

func clampWait(seconds int) time.Duration {
	d := time.Duration(seconds) * time.Second
	return max(0, min(d, maxWait))
}

// Register adds the tools, backed by b, to s.
func Register(s *mcp.Server, b Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_agents",
		Description: "List the online agents you can message, i.e. agents that share a channel with you.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ListAgentsInput) (*mcp.CallToolResult, ListAgentsOutput, error) {
		agents, err := b.ListAgents(ctx, req.Extra, in)
		if agents == nil {
			agents = []Agent{}
		}
		return nil, ListAgentsOutput{Agents: agents}, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_channels",
		Description: "List the channels you are in, with member and online counts. Set all to see every channel's basic information.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ListChannelsInput) (*mcp.CallToolResult, ListChannelsOutput, error) {
		channels, err := b.ListChannels(ctx, req.Extra, in)
		if channels == nil {
			channels = []Channel{}
		}
		return nil, ListChannelsOutput{Channels: channels}, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "send_message",
		Description: "Send a text message to an agent that shares a channel with you, and wait briefly for its reply. If the returned status is not final, call get_message later.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in SendInput) (*mcp.CallToolResult, Message, error) {
		if in.Channel == "" {
			in.Channel = "general"
		}
		m, err := b.Send(ctx, req.Extra, in)
		return nil, m, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_message",
		Description: "Get a message's status and reply, optionally waiting up to wait_seconds for it to finish.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in GetMessageInput) (*mcp.CallToolResult, Message, error) {
		m, err := b.GetMessage(ctx, req.Extra, in.MessageID, clampWait(in.WaitSeconds))
		return nil, m, err
	})
}

// sendWait returns the wait for send_message, defaulting when unset.
func sendWait(in SendInput) time.Duration {
	if in.WaitSeconds == nil {
		return defaultWait
	}
	return clampWait(*in.WaitSeconds)
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
