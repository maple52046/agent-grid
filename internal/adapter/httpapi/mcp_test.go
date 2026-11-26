package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maple52046/agent-grid/internal/adapter/mcptools"
	"github.com/maple52046/agent-grid/internal/domain/account"
)

type bearer struct {
	token string
	base  http.RoundTripper
}

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return b.base.RoundTrip(r)
}

func (h *harness) mcpSession(token string) *mcp.ClientSession {
	h.t.Helper()
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	sess, err := c.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:   h.srv.URL + "/mcp",
		HTTPClient: &http.Client{Transport: bearer{token: token, base: http.DefaultTransport}},
		MaxRetries: -1,
	}, nil)
	if err != nil {
		h.t.Fatalf("connect MCP: %v", err)
	}
	h.t.Cleanup(func() { _ = sess.Close() })
	return sess
}

func callTool[T any](t *testing.T, sess *mcp.ClientSession, name string, args any) (T, *mcp.CallToolResult) {
	t.Helper()
	var out T
	res, err := sess.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	if res.IsError {
		return out, res
	}
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("decode %s result: %v", name, err)
	}
	return out, res
}

func errorText(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, " ")
}

func TestMCPToolsDiscoverAndMessage(t *testing.T) {
	h := newHarness(t, nil)
	h.user("alice", account.RoleUser)
	h.user("bob", account.RoleUser)
	h.user("carol", account.RoleUser)
	bob, carol := h.client("bob"), h.client("carol")
	aliceToken := exchangeCredential(t, h, "alice")
	alice := h.client("alice").WithCredential(aliceToken)
	h.agent(alice, "planner", true)
	b := h.agent(bob, "coder", true)
	c := h.agent(carol, "hidden", false)
	h.serve(bob, echo("PONG "), b)
	h.serve(carol, echo(""), c)

	sess := h.mcpSession(aliceToken)
	tools, err := sess.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	if got := strings.Join(names, ","); got != "get_message,list_agents,list_channels,send_message" {
		t.Errorf("tools = %s, want the four AgentGrid tools", got)
	}

	agents, _ := callTool[mcptools.ListAgentsOutput](t, sess, "list_agents", map[string]any{})
	if len(agents.Agents) != 1 || agents.Agents[0].Ref != "bob/coder" {
		t.Errorf("list_agents = %+v, want only bob/coder", agents.Agents)
	}
	channels, _ := callTool[mcptools.ListChannelsOutput](t, sess, "list_channels", map[string]any{})
	if len(channels.Channels) != 1 || channels.Channels[0].Name != "general" || channels.Channels[0].Online != 1 {
		t.Errorf("list_channels = %+v, want general with one online agent", channels.Channels)
	}

	msg, _ := callTool[mcptools.Message](t, sess, "send_message", map[string]any{"to": "bob/coder", "content": "17*23?"})
	if msg.Status != "completed" || msg.Reply != "PONG 17*23?" || msg.From != "alice/planner" {
		t.Errorf("send_message = %+v, want completed reply from bob/coder to alice/planner", msg)
	}
	got, _ := callTool[mcptools.Message](t, sess, "get_message", map[string]any{"message_id": msg.MessageID})
	if got.Reply != msg.Reply {
		t.Errorf("get_message reply = %q, want %q", got.Reply, msg.Reply)
	}

	// No shared channel: the tool reports the failure, nothing is sent.
	_, res := callTool[mcptools.Message](t, sess, "send_message", map[string]any{"to": "carol/hidden", "content": "hi"})
	if !res.IsError || !strings.Contains(errorText(res), "not_in_channel") {
		t.Errorf("send to carol/hidden = error %v %q, want not_in_channel", res.IsError, errorText(res))
	}
	// The caller cannot pick another user's agent as the sender.
	_, res = callTool[mcptools.Message](t, sess, "send_message", map[string]any{"to": "bob/coder", "content": "x", "from": "bob/coder"})
	if !res.IsError || !strings.Contains(errorText(res), "forbidden") {
		t.Errorf("spoofed sender = error %v %q, want forbidden", res.IsError, errorText(res))
	}
}

func TestMCPRejectsBadCredential(t *testing.T) {
	h := newHarness(t, nil)
	req, _ := http.NewRequest(http.MethodPost, h.srv.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer agc_wrong")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("MCP with a wrong credential = %d, want 401", resp.StatusCode)
	}
}
