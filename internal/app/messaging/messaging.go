// Package messaging routes point-to-point messages between agents that share
// a channel. Messages are held in memory with best-effort delivery: each
// receiving agent has a bounded inbox, clients claim messages by long
// polling, and nothing is retried once a client has claimed it.
package messaging

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/agent"
	"github.com/maple52046/agent-grid/internal/domain/channel"
	"github.com/maple52046/agent-grid/internal/domain/message"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// Errors a Store returns from Enqueue and Update.
var (
	// ErrQueueFull means the receiver already has the maximum number of
	// queued messages.
	ErrQueueFull = errors.New("queue full")
	// ErrBusy means the receiver accepts no queued messages and already runs
	// the maximum number of messages.
	ErrBusy = errors.New("agent busy")
	// ErrNotFound means no message has the given ID.
	ErrNotFound = errors.New("message not found")
)

// Store holds messages in memory: a bounded inbox per receiving agent and
// the state of every message until it is evicted. Implementations must be
// safe for concurrent use and must not block while holding internal locks.
type Store interface {
	// Enqueue adds m, which is Queued, to its receiver's inbox. It returns
	// ErrQueueFull when the receiver has pending queued messages already, or
	// ErrBusy when pending is zero and the receiver has concurrency messages
	// in flight.
	Enqueue(m message.Message, pending, concurrency int) error
	// Claim moves up to max of agentID's queued messages, oldest first, to
	// Dispatched for clientID, keeping the agent's in-flight messages at or
	// below concurrency.
	Claim(agentID, clientID string, max, concurrency int, now time.Time) []message.Message
	// Update applies fn to the message with id atomically. An error from fn
	// leaves the message unchanged and is returned.
	Update(id string, fn func(*message.Message) error) (message.Message, error)
	Get(id string) (message.Message, bool)
	// Active returns copies of every message that is not terminal.
	Active() []message.Message
	// Evict drops terminal messages that finished before cutoff and then, oldest
	// first, terminal messages beyond budget bytes of content and replies.
	Evict(cutoff time.Time, budget int)
}

// Notifier signals, inside the server, that an inbox has work or that a
// message has finished. Signals carry no message data and may be coalesced;
// a woken waiter re-reads the Store.
type Notifier interface {
	NotifyInbox(agentID string)
	// WatchInbox returns a channel that receives a value after NotifyInbox for
	// any of agentIDs. Call stop to release the watch.
	WatchInbox(agentIDs []string) (wake <-chan struct{}, stop func())
	NotifyFinished(messageID string)
	WatchFinished(messageID string) (wake <-chan struct{}, stop func())
}

// Agents resolves agents and reports presence.
type Agents interface {
	Resolve(ctx context.Context, ref string) (agent.Agent, error)
	// OwnAgent resolves ref to an agent the principal may act as.
	OwnAgent(ctx context.Context, p account.Principal, ref string) (agent.Agent, error)
	Online(agentID string) bool
	ClientOnline(clientID string) bool
	// ServedAgents returns the agents the client declared in its session.
	ServedAgents(clientID string) []string
}

// Channels resolves channels and memberships.
type Channels interface {
	Resolve(ctx context.Context, ref string) (channel.Channel, error)
	IsMember(ctx context.Context, channelID, agentID string) (bool, error)
}

// maxCorrelationIDLength bounds caller-supplied correlation IDs.
const maxCorrelationIDLength = 128

// Service implements the messaging use cases. It is safe for concurrent use.
type Service struct {
	store    Store
	bus      Notifier
	agents   Agents
	channels Channels
	limits   message.Limits
	newID    func() string
	now      func() time.Time
}

// NewService returns a Service.
func NewService(store Store, bus Notifier, agents Agents, channels Channels, limits message.Limits, newID func() string, now func() time.Time) *Service {
	return &Service{store: store, bus: bus, agents: agents, channels: channels, limits: limits, newID: newID, now: now}
}

// Limits returns the limits the service enforces.
func (s *Service) Limits() message.Limits { return s.limits }

// SendInput describes a message to send.
type SendInput struct {
	// Channel is the channel's ID or name.
	Channel string
	// From is an agent of the sender, by ID or "<username>/<name>".
	From    string
	To      string
	Content string
	// Timeout is how long the receiver has; zero selects the default.
	Timeout       time.Duration
	CorrelationID string
}

// Send queues a message from one of p's agents to another agent of the same
// channel. It fails at once, without queuing, when the receiver is offline or
// its inbox is full.
func (s *Service) Send(ctx context.Context, p account.Principal, in SendInput) (message.Message, error) {
	if err := message.ValidateText(in.Content, s.limits.MaxRequestBytes, message.CodePayloadTooLarge); err != nil {
		return message.Message{}, err
	}
	if len(in.CorrelationID) > maxCorrelationIDLength {
		return message.Message{}, problem.Invalid("invalid_correlation_id", "correlation ID must be at most %d bytes", maxCorrelationIDLength)
	}
	from, err := s.agents.OwnAgent(ctx, p, in.From)
	if err != nil {
		return message.Message{}, err
	}
	ch, err := s.channels.Resolve(ctx, in.Channel)
	if err != nil {
		return message.Message{}, err
	}
	to, err := s.agents.Resolve(ctx, in.To)
	if problem.KindOf(err) == problem.KindNotFound {
		return message.Message{}, notInChannel(ch)
	}
	if err != nil {
		return message.Message{}, err
	}
	for _, id := range []string{from.ID, to.ID} {
		ok, err := s.channels.IsMember(ctx, ch.ID, id)
		if err != nil {
			return message.Message{}, err
		}
		if !ok {
			return message.Message{}, notInChannel(ch)
		}
	}
	if !s.agents.Online(to.ID) {
		return message.Message{}, problem.New(problem.KindUnavailable, message.CodeAgentOffline, "agent %s is offline", to.Ref())
	}
	now := s.now()
	deadline, err := s.limits.Deadline(now, in.Timeout)
	if err != nil {
		return message.Message{}, err
	}
	m := message.Message{
		ID:              "msg_" + s.newID(),
		ChannelID:       ch.ID,
		ChannelName:     ch.Name(),
		SenderAgentID:   from.ID,
		SenderRef:       from.Ref(),
		SenderOwnerID:   from.OwnerID,
		ReceiverAgentID: to.ID,
		ReceiverRef:     to.Ref(),
		ReceiverOwnerID: to.OwnerID,
		Content:         in.Content,
		Status:          message.Queued,
		CorrelationID:   in.CorrelationID,
		CreatedAt:       now,
		DeadlineAt:      deadline,
	}
	if m.CorrelationID == "" {
		m.CorrelationID = m.ID
	}
	switch err := s.store.Enqueue(m, s.limits.PendingPerAgent, s.limits.ConcurrencyPerAgent); {
	case errors.Is(err, ErrQueueFull):
		return message.Message{}, problem.New(problem.KindBusy, message.CodeQueueFull, "the inbox of %s is full", to.Ref())
	case errors.Is(err, ErrBusy):
		return message.Message{}, problem.New(problem.KindBusy, message.CodeAgentBusy, "agent %s is busy", to.Ref())
	case err != nil:
		return message.Message{}, err
	}
	s.bus.NotifyInbox(to.ID)
	return m, nil
}

// notInChannel reports one problem whether the sender or the receiver is
// missing from the channel, so that callers cannot probe for agents.
func notInChannel(ch channel.Channel) error {
	return problem.New(problem.KindForbidden, channel.CodeNotInChannel, "sender and receiver must both be members of %s", ch.Name())
}

// canView reports whether p may read m: the owners of its sender and
// receiver, and admins.
func canView(p account.Principal, m message.Message) bool {
	return p.IsAdmin() || p.UserID == m.SenderOwnerID || p.UserID == m.ReceiverOwnerID
}

// Get returns a message p may read. When wait is positive and the message is
// not finished, Get waits up to wait (capped at the long-poll limit) for it
// to finish.
func (s *Service) Get(ctx context.Context, p account.Principal, id string, wait time.Duration) (message.Message, error) {
	m, ok := s.store.Get(id)
	if !ok || !canView(p, m) {
		return message.Message{}, problem.NotFound("message")
	}
	if m.Status.Terminal() || wait <= 0 {
		return m, nil
	}
	wake, stop := s.bus.WatchFinished(id)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, min(wait, s.limits.LongPoll))
	defer cancel()
	for {
		if m, ok = s.store.Get(id); !ok {
			return message.Message{}, problem.NotFound("message")
		}
		if m.Status.Terminal() {
			return m, nil
		}
		select {
		case <-wake:
		case <-ctx.Done():
			return m, nil
		}
	}
}

// Inbox claims messages for p's client. slots maps each agent the client
// serves to the most messages the client runs for it at once; the server
// counts what is already in flight, so a long poll can stay open while an
// agent is at capacity and still claim the moment a message finishes. When
// nothing can be claimed, Inbox waits up to wait (capped at the long-poll
// limit) and then returns what it could claim, possibly nothing.
func (s *Service) Inbox(ctx context.Context, p account.Principal, slots map[string]int, wait time.Duration) ([]message.Message, error) {
	if p.ClientID == "" {
		return nil, problem.Forbidden("a client credential is required")
	}
	served := s.agents.ServedAgents(p.ClientID)
	var ids []string
	for id, n := range slots {
		if n > 0 && slices.Contains(served, id) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	claim := func() []message.Message {
		var out []message.Message
		now := s.now()
		for _, id := range ids {
			limit := min(slots[id], s.limits.ConcurrencyPerAgent)
			out = append(out, s.store.Claim(id, p.ClientID, limit, limit, now)...)
		}
		return out
	}
	if got := claim(); len(got) > 0 || wait <= 0 || len(ids) == 0 {
		return got, nil
	}
	wake, stop := s.bus.WatchInbox(ids)
	defer stop()
	// A message queued between the first claim and the watch would otherwise
	// wait for the next poll.
	if got := claim(); len(got) > 0 {
		return got, nil
	}
	ctx, cancel := context.WithTimeout(ctx, min(wait, s.limits.LongPoll))
	defer cancel()
	for {
		select {
		case <-wake:
			if got := claim(); len(got) > 0 {
				return got, nil
			}
		case <-ctx.Done():
			return nil, nil
		}
	}
}

// Start records that p's client began running a claimed message. Reporting
// the start twice is harmless.
func (s *Service) Start(_ context.Context, p account.Principal, id string) error {
	_, err := s.store.Update(id, func(m *message.Message) error {
		if m.ClientID != p.ClientID || p.ClientID == "" {
			return problem.NotFound("message")
		}
		switch m.Status {
		case message.Running:
			return nil
		case message.Dispatched:
			m.Status = message.Running
			m.StartedAt = s.now()
			return nil
		default:
			return problem.New(problem.KindConflict, message.CodeWrongState, "message is %s", m.Status)
		}
	})
	return s.mapStoreErr(err)
}

// Reply describes the outcome a client reports for a message.
type Reply struct {
	OK           bool
	Content      string
	ErrorCode    string
	ErrorMessage string
}

// maxErrorMessageLength bounds error messages reported by clients.
const maxErrorMessageLength = 4096

// Reply records the outcome of a message claimed by p's client. A reply for
// a message that already finished is rejected with a conflict problem. A
// reply that arrives after the deadline, or reports the client's own timeout,
// finishes the message as timed out.
func (s *Service) Reply(_ context.Context, p account.Principal, id string, r Reply) error {
	late := false
	m, err := s.store.Update(id, func(m *message.Message) error {
		if m.ClientID != p.ClientID || p.ClientID == "" {
			return problem.NotFound("message")
		}
		if m.Status.Terminal() {
			return problem.New(problem.KindConflict, message.CodeWrongState, "message is already %s", m.Status)
		}
		now := s.now()
		content := strings.ToValidUTF8(r.Content, "\uFFFD")
		switch {
		case !now.Before(m.DeadlineAt) || (!r.OK && r.ErrorCode == message.CodeTimeout):
			late = r.OK
			m.Status = message.Timeout
			m.ErrorCode = message.CodeTimeout
			m.ErrorMessage = "the receiver did not reply before the deadline"
		case !r.OK:
			m.Status = message.Failed
			m.ErrorCode = r.ErrorCode
			if m.ErrorCode == "" {
				m.ErrorCode = message.CodeRuntimeError
			}
			m.ErrorMessage = truncate(r.ErrorMessage, maxErrorMessageLength)
			m.Reply = truncate(content, s.limits.MaxResultBytes)
		case len(content) > s.limits.MaxResultBytes:
			m.Status = message.Failed
			m.ErrorCode = message.CodeResultTooLarge
			m.ErrorMessage = "the reply exceeds the result size limit"
		default:
			m.Status = message.Completed
			m.Reply = content
		}
		m.FinishedAt = now
		return nil
	})
	if err != nil {
		return s.mapStoreErr(err)
	}
	s.bus.NotifyFinished(id)
	// The finished message freed a slot; a long poll may claim the next one.
	s.bus.NotifyInbox(m.ReceiverAgentID)
	if late {
		return problem.New(problem.KindConflict, message.CodeTimeout, "the reply arrived after the deadline")
	}
	return nil
}

func (s *Service) mapStoreErr(err error) error {
	if errors.Is(err, ErrNotFound) {
		return problem.NotFound("message")
	}
	return err
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "")
}

// Sweep finishes messages whose deadline passed, fails queued messages whose
// receiver went offline, marks claimed messages of vanished clients as
// unknown, and evicts old results. The server calls it periodically.
func (s *Service) Sweep() {
	now := s.now()
	for _, m := range s.store.Active() {
		var status message.Status
		var code, text string
		switch {
		case !now.Before(m.DeadlineAt):
			status, code, text = message.Timeout, message.CodeTimeout, "the receiver did not reply before the deadline"
		case m.Status == message.Queued && !s.agents.Online(m.ReceiverAgentID):
			status, code, text = message.Failed, message.CodeAgentOffline, "the receiver went offline before claiming the message"
		case m.Status.InFlight() && !s.agents.ClientOnline(m.ClientID):
			status, code, text = message.Unknown, message.CodeClientLost, "the receiving client disconnected; the outcome is unknown"
		default:
			continue
		}
		prev := m.Status
		_, err := s.store.Update(m.ID, func(cur *message.Message) error {
			if cur.Status != prev || !message.CanTransition(prev, status) {
				return errStale
			}
			cur.Status, cur.ErrorCode, cur.ErrorMessage, cur.FinishedAt = status, code, text, now
			return nil
		})
		if err == nil {
			s.bus.NotifyFinished(m.ID)
			if prev.InFlight() {
				s.bus.NotifyInbox(m.ReceiverAgentID)
			}
		}
	}
	s.store.Evict(now.Add(-s.limits.ResultRetention), s.limits.ResultBudgetBytes)
}

// errStale aborts a sweep update when the message changed in the meantime.
var errStale = errors.New("message changed")
