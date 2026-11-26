// Package httpruntime runs a message by posting it to a local agent's HTTP
// endpoint and using the response as the reply.
package httpruntime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/app/connector"
	"github.com/maple52046/agent-grid/internal/domain/message"
)

// Runtime is an http runtime.
type Runtime struct {
	URL       string
	Client    *http.Client
	MaxOutput int
	now       func() time.Time
}

// New returns a Runtime posting to url.
func New(url string, client *http.Client, maxOutput int) *Runtime {
	if client == nil {
		client = &http.Client{}
	}
	return &Runtime{URL: url, Client: client, MaxOutput: maxOutput, now: time.Now}
}

// Request is the JSON body posted to the endpoint.
type Request struct {
	MessageID     string `json:"message_id"`
	Channel       string `json:"channel"`
	Sender        string `json:"sender"`
	Agent         string `json:"agent"`
	Content       string `json:"content"`
	CorrelationID string `json:"correlation_id"`
	TimeoutMillis int64  `json:"timeout_ms"`
}

// Response is the JSON reply an endpoint may return; a non-JSON body is used
// as the reply text as is.
type Response struct {
	Content string `json:"content"`
}

// Run implements connector.Runtime.
func (r *Runtime) Run(ctx context.Context, m message.Message) (string, error) {
	body, err := json.Marshal(Request{
		MessageID:     m.ID,
		Channel:       m.ChannelName,
		Sender:        m.SenderRef,
		Agent:         m.ReceiverRef,
		Content:       m.Content,
		CorrelationID: m.CorrelationID,
		TimeoutMillis: max(m.DeadlineAt.Sub(r.now()).Milliseconds(), 0),
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.URL, bytes.NewReader(body))
	if err != nil {
		return "", &connector.RuntimeError{Code: message.CodeRuntimeError, Err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.Client.Do(req)
	if err != nil {
		code := message.CodeRuntimeError
		if ctx.Err() != nil {
			code = message.CodeTimeout
		}
		return "", &connector.RuntimeError{Code: code, Err: err}
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(io.LimitReader(resp.Body, int64(r.MaxOutput)+1))
	if err != nil {
		return "", &connector.RuntimeError{Code: message.CodeRuntimeError, Err: fmt.Errorf("read response: %w", err)}
	}
	if len(out) > r.MaxOutput {
		return "", &connector.RuntimeError{Code: message.CodeResultTooLarge, Err: fmt.Errorf("response exceeds %d bytes", r.MaxOutput)}
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", &connector.RuntimeError{Code: message.CodeRuntimeError, Err: fmt.Errorf("endpoint returned %s: %s", resp.Status, strings.TrimSpace(string(out)))}
	}
	if mt, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type")); mt == "application/json" {
		var res Response
		if err := json.Unmarshal(out, &res); err != nil {
			return "", &connector.RuntimeError{Code: message.CodeRuntimeError, Err: fmt.Errorf("decode JSON reply: %w", err)}
		}
		return res.Content, nil
	}
	return string(out), nil
}
