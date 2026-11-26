// Package serverapi is the client side of the AgentGrid HTTP API, used by
// the agentgrid CLI, its connector, and its MCP bridge.
package serverapi

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/app/connector"
	"github.com/maple52046/agent-grid/internal/domain/message"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// requestTimeout bounds ordinary requests; long polls add their wait.
const requestTimeout = 30 * time.Second

// Client calls the AgentGrid server.
type Client struct {
	base       string
	credential string
	http       *http.Client
	// Info describes this machine in session requests.
	Info wire.ClientInfo
	now  func() time.Time
}

// New returns a Client for the server at baseURL ("http://host:31080").
// credential may be empty for unauthenticated calls such as pairing.
func New(baseURL, credential string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{base: strings.TrimRight(baseURL, "/"), credential: credential, http: httpClient, now: time.Now}
}

// WithCredential returns a copy of c that authenticates with credential.
func (c *Client) WithCredential(credential string) *Client {
	cp := *c
	cp.credential = credential
	return &cp
}

// BaseURL returns the server URL.
func (c *Client) BaseURL() string { return c.base }

// NewHTTPClient returns an HTTP client that also trusts the PEM certificates
// in caFile, when set, for servers behind a private CA.
func NewHTTPClient(caFile string) (*http.Client, error) {
	if caFile == "" {
		return &http.Client{}, nil
	}
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("read CA file: %w", err)
	}
	pool, err := x509.SystemCertPool()
	if err != nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("CA file %s holds no PEM certificates", caFile)
	}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	return &http.Client{Transport: t}, nil
}

// do sends a request and decodes a JSON response into out (when non-nil).
// It returns the HTTP status; error responses become problem errors.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any, timeout time.Duration) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	u := c.base + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.credential != "" {
		req.Header.Set("Authorization", "Bearer "+c.credential)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return resp.StatusCode, decodeError(resp)
	}
	if out != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return resp.StatusCode, fmt.Errorf("decode %s %s response: %w", method, path, err)
		}
	}
	return resp.StatusCode, nil
}

func decodeError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10)) // best effort; the status alone is reported otherwise
	var e wire.Error
	if json.Unmarshal(body, &e) == nil && e.Error.Code != "" {
		return &problem.Error{Kind: problem.Kind(e.Error.Kind), Code: e.Error.Code, Message: e.Error.Message}
	}
	return fmt.Errorf("server returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
}

// ServerInfo returns the server's version and limits.
func (c *Client) ServerInfo(ctx context.Context) (wire.ServerInfo, error) {
	var out wire.ServerInfo
	_, err := c.do(ctx, http.MethodGet, "/api/v1/server-info", nil, nil, &out, requestTimeout)
	return out, err
}

// Me returns the authenticated user.
func (c *Client) Me(ctx context.Context) (wire.Me, error) {
	var out wire.Me
	_, err := c.do(ctx, http.MethodGet, "/api/v1/auth/me", nil, nil, &out, requestTimeout)
	return out, err
}

// Exchange trades a pairing token or a username and password for a credential.
func (c *Client) Exchange(ctx context.Context, req wire.ExchangeRequest) (wire.Credential, error) {
	var out wire.Credential
	_, err := c.do(ctx, http.MethodPost, "/api/v1/clients", nil, req, &out, requestTimeout)
	return out, err
}

// StartPairing starts a pairing-code request.
func (c *Client) StartPairing(ctx context.Context, info wire.ClientInfo) (wire.StartPairingResponse, error) {
	var out wire.StartPairingResponse
	_, err := c.do(ctx, http.MethodPost, "/api/v1/pairings", nil, wire.StartPairingRequest{Client: info}, &out, requestTimeout)
	return out, err
}

// PollPairing polls a pairing.
func (c *Client) PollPairing(ctx context.Context, id, deviceSecret string) (wire.PollPairingResponse, error) {
	var out wire.PollPairingResponse
	_, err := c.do(ctx, http.MethodPost, "/api/v1/pairings/"+url.PathEscape(id)+"/poll", nil, wire.PollPairingRequest{DeviceSecret: deviceSecret}, &out, requestTimeout)
	return out, err
}

// RegisterAgent registers an agent for this client.
func (c *Client) RegisterAgent(ctx context.Context, req wire.RegisterAgentRequest) (wire.Agent, error) {
	var out wire.Agent
	_, err := c.do(ctx, http.MethodPost, "/api/v1/agents", nil, req, &out, requestTimeout)
	return out, err
}

// ListAgents lists agents; query takes q, status, mine, channel, and from.
func (c *Client) ListAgents(ctx context.Context, query url.Values) ([]wire.Agent, error) {
	var out wire.AgentList
	_, err := c.do(ctx, http.MethodGet, "/api/v1/agents", query, nil, &out, requestTimeout)
	return out.Agents, err
}

// GetAgent returns an agent by ID or "<username>/<name>".
func (c *Client) GetAgent(ctx context.Context, ref string) (wire.Agent, error) {
	var out wire.Agent
	_, err := c.do(ctx, http.MethodGet, "/api/v1/agents/"+url.PathEscape(ref), nil, nil, &out, requestTimeout)
	return out, err
}

// RemoveAgent unregisters an agent.
func (c *Client) RemoveAgent(ctx context.Context, ref string) error {
	_, err := c.do(ctx, http.MethodDelete, "/api/v1/agents/"+url.PathEscape(ref), nil, nil, nil, requestTimeout)
	return err
}

// ListChannels lists channels; query takes q, related, and agent.
func (c *Client) ListChannels(ctx context.Context, query url.Values) ([]wire.Channel, error) {
	var out wire.ChannelList
	_, err := c.do(ctx, http.MethodGet, "/api/v1/channels", query, nil, &out, requestTimeout)
	return out.Channels, err
}

// Send sends a message.
func (c *Client) Send(ctx context.Context, req wire.SendMessageRequest) (wire.Message, error) {
	var out wire.Message
	_, err := c.do(ctx, http.MethodPost, "/api/v1/messages", nil, req, &out, requestTimeout)
	return out, err
}

// GetMessage returns a message, waiting up to wait for it to finish.
func (c *Client) GetMessage(ctx context.Context, id string, wait time.Duration) (wire.Message, error) {
	var out wire.Message
	q := url.Values{}
	if wait > 0 {
		q.Set("wait", strconv.Itoa(int(wait/time.Second)))
	}
	_, err := c.do(ctx, http.MethodGet, "/api/v1/messages/"+url.PathEscape(id), q, nil, &out, requestTimeout+wait)
	return out, err
}

// RevokeClient revokes a client credential.
func (c *Client) RevokeClient(ctx context.Context, id string) error {
	_, err := c.do(ctx, http.MethodDelete, "/api/v1/clients/"+url.PathEscape(id), nil, nil, nil, requestTimeout)
	return err
}

// Disconnect takes this client's agents offline at once.
func (c *Client) Disconnect(ctx context.Context) error {
	_, err := c.do(ctx, http.MethodPost, "/api/v1/client/disconnect", nil, struct{}{}, nil, requestTimeout)
	return err
}

// StartSession implements connector.Hub.
func (c *Client) StartSession(ctx context.Context, agentIDs []string) (connector.SessionConfig, error) {
	var out wire.ClientSessionResponse
	if _, err := c.do(ctx, http.MethodPost, "/api/v1/client/sessions", nil, wire.ClientSessionRequest{Client: c.Info, Agents: agentIDs}, &out, requestTimeout); err != nil {
		return connector.SessionConfig{}, err
	}
	cfg := connector.SessionConfig{
		Heartbeat: time.Duration(out.Limits.HeartbeatSeconds) * time.Second,
		LongPoll:  time.Duration(out.Limits.LongPollSeconds) * time.Second,
	}
	if cfg.Heartbeat <= 0 {
		cfg.Heartbeat = 15 * time.Second
	}
	if cfg.LongPoll <= 0 {
		cfg.LongPoll = 20 * time.Second
	}
	return cfg, nil
}

// Heartbeat implements connector.Hub.
func (c *Client) Heartbeat(ctx context.Context, agentIDs []string) error {
	_, err := c.do(ctx, http.MethodPost, "/api/v1/client/heartbeat", nil, wire.HeartbeatRequest{Agents: agentIDs}, nil, requestTimeout)
	return err
}

// Inbox implements connector.Hub.
func (c *Client) Inbox(ctx context.Context, slots map[string]int, wait time.Duration) ([]message.Message, error) {
	q := url.Values{"wait": {strconv.Itoa(int(wait / time.Second))}}
	for id, n := range slots {
		q.Add("slot", id+":"+strconv.Itoa(n))
	}
	var out wire.InboxResponse
	status, err := c.do(ctx, http.MethodGet, "/api/v1/client/inbox", q, nil, &out, requestTimeout+wait)
	if err != nil || status == http.StatusNoContent {
		return nil, err
	}
	now := c.now()
	msgs := make([]message.Message, 0, len(out.Deliveries))
	for _, d := range out.Deliveries {
		msgs = append(msgs, message.Message{
			ID:              d.MessageID,
			ChannelName:     d.Channel,
			SenderRef:       d.From,
			ReceiverAgentID: d.AgentID,
			ReceiverRef:     d.AgentRef,
			Content:         d.Content,
			CorrelationID:   d.CorrelationID,
			Status:          message.Dispatched,
			DeadlineAt:      now.Add(time.Duration(d.TimeoutMillis) * time.Millisecond),
		})
	}
	return msgs, nil
}

// Start implements connector.Hub.
func (c *Client) Start(ctx context.Context, messageID string) error {
	_, err := c.do(ctx, http.MethodPost, "/api/v1/client/messages/"+url.PathEscape(messageID)+"/start", nil, struct{}{}, nil, requestTimeout)
	return err
}

// Reply implements connector.Hub.
func (c *Client) Reply(ctx context.Context, messageID string, r connector.Result) error {
	req := wire.ReplyRequest{Status: wire.ReplyCompleted, Content: r.Content}
	if !r.OK {
		req = wire.ReplyRequest{Status: wire.ReplyFailed, Content: r.Content, ErrorCode: r.ErrorCode, ErrorMessage: r.ErrorMessage}
	}
	_, err := c.do(ctx, http.MethodPost, "/api/v1/client/messages/"+url.PathEscape(messageID)+"/reply", nil, req, nil, requestTimeout)
	return err
}

// IsUnauthenticated reports whether err means the credential was rejected.
func IsUnauthenticated(err error) bool {
	var p *problem.Error
	return errors.As(err, &p) && p.Kind == problem.KindUnauthenticated
}
