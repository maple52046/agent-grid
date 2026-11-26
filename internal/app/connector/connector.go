// Package connector implements the client side of AgentGrid: it keeps local
// agents online, claims their messages by long polling, runs each message
// through the agent's runtime, and reports the reply.
package connector

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/message"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// Hub is the server as the connector sees it.
type Hub interface {
	StartSession(ctx context.Context, agentIDs []string) (SessionConfig, error)
	Heartbeat(ctx context.Context, agentIDs []string) error
	// Inbox claims messages; slots maps agent IDs to free capacity.
	Inbox(ctx context.Context, slots map[string]int, wait time.Duration) ([]message.Message, error)
	Start(ctx context.Context, messageID string) error
	Reply(ctx context.Context, messageID string, r Result) error
}

// SessionConfig is what the server tells a client when its session starts.
type SessionConfig struct {
	Heartbeat time.Duration
	LongPoll  time.Duration
}

// Runtime runs one message through a local agent runtime and returns its
// reply. It must stop when ctx is done.
type Runtime interface {
	Run(ctx context.Context, m message.Message) (string, error)
}

// RuntimeError is an error a Runtime returns with a code for the reply.
type RuntimeError struct {
	Code string
	Err  error
}

// Error implements the error interface.
func (e *RuntimeError) Error() string { return e.Code + ": " + e.Err.Error() }

// Unwrap returns the underlying error.
func (e *RuntimeError) Unwrap() error { return e.Err }

// Result is the outcome reported for a message.
type Result struct {
	OK           bool
	Content      string
	ErrorCode    string
	ErrorMessage string
}

// Agent is a local agent the connector serves.
type Agent struct {
	ID          string
	Concurrency int
	Runtime     Runtime
}

// Connector serves local agents until its context ends.
type Connector struct {
	hub    Hub
	agents map[string]Agent
	log    *slog.Logger
	now    func() time.Time

	mu      sync.Mutex
	running map[string]int
	seen    map[string]time.Time
	freed   chan struct{}
	wg      sync.WaitGroup
}

// New returns a Connector for agents.
func New(hub Hub, agents []Agent, log *slog.Logger, now func() time.Time) *Connector {
	c := &Connector{
		hub:     hub,
		agents:  make(map[string]Agent, len(agents)),
		log:     log,
		now:     now,
		running: make(map[string]int),
		seen:    make(map[string]time.Time),
		freed:   make(chan struct{}, 1),
	}
	for _, a := range agents {
		if a.Concurrency <= 0 {
			a.Concurrency = 1
		}
		c.agents[a.ID] = a
	}
	return c
}

// Fatal reports whether err ends the connector: the server rejected the
// credential or the session request itself.
func Fatal(err error) bool {
	switch problem.KindOf(err) {
	case problem.KindUnauthenticated, problem.KindForbidden, problem.KindInvalid:
		return true
	default:
		return false
	}
}

// Run serves the agents until ctx ends or the server rejects the client. It
// reconnects with backoff after network failures, and before returning waits
// for running messages, whose contexts are canceled with ctx.
func (c *Connector) Run(ctx context.Context) error {
	defer c.wg.Wait()
	ids := make([]string, 0, len(c.agents))
	for id := range c.agents {
		ids = append(ids, id)
	}
	backoff := time.Second
	for {
		cfg, err := c.hub.StartSession(ctx, ids)
		if err == nil {
			c.log.Info("connected", "agents", len(ids))
			backoff = time.Second
			err = c.serve(ctx, ids, cfg)
		}
		if ctx.Err() != nil {
			return nil
		}
		if Fatal(err) {
			return err
		}
		c.log.Warn("connection lost; reconnecting", "error", err, "in", backoff)
		if !sleep(ctx, backoff) {
			return nil
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func (c *Connector) serve(ctx context.Context, ids []string, cfg SessionConfig) error {
	sctx, cancel := context.WithCancel(ctx)
	defer cancel()
	hbErr := make(chan error, 1)
	go func() {
		t := time.NewTicker(cfg.Heartbeat)
		defer t.Stop()
		for {
			select {
			case <-sctx.Done():
				return
			case <-t.C:
				if err := c.hub.Heartbeat(sctx, ids); err != nil && sctx.Err() == nil {
					hbErr <- err
					return
				}
			}
		}
	}()
	for {
		slots := c.freeSlots()
		if len(slots) == 0 {
			select {
			case <-sctx.Done():
				return sctx.Err()
			case err := <-hbErr:
				return err
			case <-c.freed:
				continue
			}
		}
		msgs, err := c.hub.Inbox(sctx, slots, cfg.LongPoll)
		if err != nil {
			return err
		}
		select {
		case err := <-hbErr:
			return err
		default:
		}
		for _, m := range msgs {
			c.launch(ctx, m)
		}
	}
}

func (c *Connector) freeSlots() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	slots := make(map[string]int)
	for id, a := range c.agents {
		if n := a.Concurrency - c.running[id]; n > 0 {
			slots[id] = n
		}
	}
	return slots
}

// seenRetention bounds how long claimed message IDs are remembered for
// de-duplication; it exceeds the longest message timeout.
const seenRetention = 2 * time.Hour

func (c *Connector) launch(ctx context.Context, m message.Message) {
	a, ok := c.agents[m.ReceiverAgentID]
	if !ok {
		return
	}
	c.mu.Lock()
	now := c.now()
	if _, dup := c.seen[m.ID]; dup {
		c.mu.Unlock()
		return
	}
	c.seen[m.ID] = now
	for id, at := range c.seen {
		if now.Sub(at) > seenRetention {
			delete(c.seen, id)
		}
	}
	c.running[a.ID]++
	c.mu.Unlock()

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		defer c.release(a.ID)
		c.handle(ctx, a, m)
	}()
}

func (c *Connector) release(agentID string) {
	c.mu.Lock()
	c.running[agentID]--
	c.mu.Unlock()
	select {
	case c.freed <- struct{}{}:
	default:
	}
}

func (c *Connector) handle(ctx context.Context, a Agent, m message.Message) {
	log := c.log.With("message", m.ID, "agent", m.ReceiverRef, "from", m.SenderRef)
	if err := c.hub.Start(ctx, m.ID); err != nil {
		log.Warn("could not report start", "error", err)
		if problem.KindOf(err) == problem.KindConflict || problem.KindOf(err) == problem.KindNotFound {
			return
		}
	}
	runCtx, cancel := context.WithDeadline(ctx, m.DeadlineAt)
	defer cancel()
	log.Info("running")
	out, err := a.Runtime.Run(runCtx, m)
	res := Result{OK: err == nil, Content: out}
	if err != nil {
		res.ErrorCode = message.CodeRuntimeError
		var rerr *RuntimeError
		if errors.As(err, &rerr) {
			res.ErrorCode = rerr.Code
		}
		if runCtx.Err() == context.DeadlineExceeded {
			res.ErrorCode = message.CodeTimeout
		}
		res.ErrorMessage = err.Error()
		log.Warn("runtime failed", "error", err)
	}
	c.reply(ctx, m, res, log)
}

// reply reports res, retrying network failures until the message's deadline.
func (c *Connector) reply(ctx context.Context, m message.Message, res Result, log *slog.Logger) {
	backoff := 500 * time.Millisecond
	for {
		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		err := c.hub.Reply(rctx, m.ID, res)
		cancel()
		if err == nil {
			log.Info("replied", "ok", res.OK)
			return
		}
		if problem.KindOf(err) != "" || c.now().After(m.DeadlineAt) || ctx.Err() != nil {
			log.Warn("reply rejected or abandoned", "error", err)
			return
		}
		if !sleep(ctx, backoff) {
			return
		}
		backoff = min(backoff*2, 10*time.Second)
	}
}

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
