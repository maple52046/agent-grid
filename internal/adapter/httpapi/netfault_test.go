//go:build netfault

package httpapi_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/serverapi"
	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/message"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// faultProxy forwards TCP connections to the server and can cut them or
// refuse new ones, simulating a network outage between client and server.
type faultProxy struct {
	ln     net.Listener
	target string

	mu      sync.Mutex
	blocked bool
	conns   map[net.Conn]struct{}
}

func newFaultProxy(t *testing.T, target string) *faultProxy {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &faultProxy{ln: ln, target: target, conns: make(map[net.Conn]struct{})}
	go p.accept()
	t.Cleanup(func() {
		_ = ln.Close()
		p.cut()
	})
	return p
}

func (p *faultProxy) url() string { return "http://" + p.ln.Addr().String() }

func (p *faultProxy) accept() {
	for {
		c, err := p.ln.Accept()
		if err != nil {
			return
		}
		p.mu.Lock()
		blocked := p.blocked
		p.mu.Unlock()
		if blocked {
			_ = c.Close()
			continue
		}
		up, err := net.Dial("tcp", p.target)
		if err != nil {
			_ = c.Close()
			continue
		}
		p.track(c, up)
		go p.pipe(c, up)
		go p.pipe(up, c)
	}
}

func (p *faultProxy) track(conns ...net.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range conns {
		p.conns[c] = struct{}{}
	}
}

func (p *faultProxy) pipe(dst, src net.Conn) {
	_, _ = io.Copy(dst, src) // ends when either side is cut
	_ = dst.Close()
	_ = src.Close()
}

// cut closes every open connection.
func (p *faultProxy) cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for c := range p.conns {
		_ = c.Close()
		delete(p.conns, c)
	}
}

func (p *faultProxy) block(on bool) {
	p.mu.Lock()
	p.blocked = on
	p.mu.Unlock()
}

// TestNetworkFaults checks reconnection after a short outage, unknown
// outcomes after a long one, fast failures while the agent is offline, and
// recovery afterwards.
//
//	go test -tags netfault -run TestNetworkFaults -v ./internal/adapter/httpapi/
func TestNetworkFaults(t *testing.T) {
	h := newHarness(t, func(l *message.Limits) {
		l.Heartbeat = time.Second
		l.OfflineAfter = 3 * time.Second
		l.LongPoll = time.Second
	})
	h.user("alice", account.RoleUser)
	h.user("bob", account.RoleUser)
	alice := h.client("alice")
	a := h.agent(alice, "planner", true)

	proxy := newFaultProxy(t, strings.TrimPrefix(h.srv.URL, "http://"))
	bob := serverapi.New(proxy.url(), exchangeCredential(t, h, "bob"), &http.Client{})
	b := h.agent(bob, "coder", true)

	var mu sync.Mutex
	release := make(chan struct{})
	gate := false
	rt := runtimeFunc(func(ctx context.Context, m message.Message) (string, error) {
		mu.Lock()
		wait := gate
		mu.Unlock()
		if wait {
			select {
			case <-release:
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
		return "ok " + m.Content, nil
	})
	h.serve(bob, rt, b)
	ctx := context.Background()
	send := func(content string) (wire.Message, error) {
		return alice.Send(ctx, wire.SendMessageRequest{Channel: "general", From: a.ID, To: b.ID, Content: content})
	}

	// 1. A short cut: the connector reconnects and messages keep flowing.
	proxy.cut()
	h.waitFor(func() bool {
		m, err := send("after short cut")
		if err != nil {
			return false
		}
		m, err = alice.GetMessage(ctx, m.ID, 5*time.Second)
		return err == nil && m.Status == string(message.Completed)
	}, "a message delivered after a short outage")

	// 2. A long outage while a message runs: its outcome becomes unknown.
	mu.Lock()
	gate = true
	mu.Unlock()
	running, err := send("during outage")
	if err != nil {
		t.Fatal(err)
	}
	h.waitFor(func() bool {
		m, err := alice.GetMessage(ctx, running.ID, 0)
		return err == nil && m.Status == string(message.Running)
	}, "the message to start running")
	proxy.block(true)
	proxy.cut()
	h.waitFor(func() bool {
		h.msg.Sweep()
		m, err := alice.GetMessage(ctx, running.ID, 0)
		return err == nil && m.Status == string(message.Unknown)
	}, "the running message to become unknown")

	// 3. While the agent is offline, new messages fail at once.
	if _, err := send("while offline"); problem.CodeOf(err) != message.CodeAgentOffline {
		t.Errorf("send while offline = %v, want %s", err, message.CodeAgentOffline)
	}

	// 4. After the outage the agent returns; the late reply is rejected and
	// new messages complete.
	mu.Lock()
	gate = false
	mu.Unlock()
	close(release)
	proxy.block(false)
	h.waitFor(func() bool { return h.reg.Online(b.ID) }, "the agent back online")
	m, err := send("after recovery")
	if err != nil {
		t.Fatalf("send after recovery: %v", err)
	}
	m, err = alice.GetMessage(ctx, m.ID, 5*time.Second)
	if err != nil || m.Status != string(message.Completed) || m.Reply != "ok after recovery" {
		t.Errorf("message after recovery = %+v, %v; want completed", m, err)
	}
	if got, _ := alice.GetMessage(ctx, running.ID, 0); got.Status != string(message.Unknown) {
		t.Errorf("the message cut off by the outage = %s, want unknown (never re-run)", got.Status)
	}
	if errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
