// Package memstate keeps the server's volatile state in memory: message
// inboxes and states, client presence, and pending pairing codes. Nothing
// here survives a restart.
package memstate

import (
	"container/list"
	"sync"
	"time"

	"github.com/maple52046/agent-grid/internal/app/messaging"
	"github.com/maple52046/agent-grid/internal/domain/message"
)

// Messages is an in-memory messaging.Store. One mutex guards all state;
// every operation is a short, non-blocking update, so a busy or slow agent
// never delays dispatch to other agents. It is safe for concurrent use.
type Messages struct {
	mu       sync.Mutex
	byID     map[string]*message.Message
	inboxes  map[string]*inbox
	finished *list.List // *message.Message in finishing order
	elems    map[string]*list.Element
	// finishedBytes is the content and reply size held by finished messages.
	finishedBytes int
}

// inbox is one receiving agent's queue and in-flight count.
type inbox struct {
	queued   []string
	inFlight int
}

// NewMessages returns an empty store.
func NewMessages() *Messages {
	return &Messages{
		byID:     make(map[string]*message.Message),
		inboxes:  make(map[string]*inbox),
		finished: list.New(),
		elems:    make(map[string]*list.Element),
	}
}

func (s *Messages) inbox(agentID string) *inbox {
	in := s.inboxes[agentID]
	if in == nil {
		in = &inbox{}
		s.inboxes[agentID] = in
	}
	return in
}

// Enqueue implements messaging.Store.
func (s *Messages) Enqueue(m message.Message, pending, concurrency int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	in := s.inbox(m.ReceiverAgentID)
	switch {
	case pending == 0 && in.inFlight+len(in.queued) >= concurrency:
		return messaging.ErrBusy
	case pending > 0 && len(in.queued) >= pending:
		return messaging.ErrQueueFull
	}
	cp := m
	s.byID[m.ID] = &cp
	in.queued = append(in.queued, m.ID)
	return nil
}

// Claim implements messaging.Store.
func (s *Messages) Claim(agentID, clientID string, max, concurrency int, now time.Time) []message.Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	in := s.inboxes[agentID]
	if in == nil {
		return nil
	}
	var out []message.Message
	for len(out) < max && in.inFlight < concurrency && len(in.queued) > 0 {
		id := in.queued[0]
		in.queued = in.queued[1:]
		m := s.byID[id]
		if m == nil || m.Status != message.Queued {
			continue
		}
		m.Status = message.Dispatched
		m.ClientID = clientID
		m.DispatchedAt = now
		in.inFlight++
		out = append(out, *m)
	}
	return out
}

// Update implements messaging.Store.
func (s *Messages) Update(id string, fn func(*message.Message) error) (message.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.byID[id]
	if m == nil {
		return message.Message{}, messaging.ErrNotFound
	}
	next := *m
	if err := fn(&next); err != nil {
		return message.Message{}, err
	}
	prev := m.Status
	*m = next
	s.account(m, prev)
	return *m, nil
}

// account keeps inbox counters and the finished list consistent with a
// status change from prev to m.Status.
func (s *Messages) account(m *message.Message, prev message.Status) {
	if prev == m.Status {
		return
	}
	in := s.inbox(m.ReceiverAgentID)
	if prev.InFlight() && !m.Status.InFlight() {
		in.inFlight--
	}
	if prev == message.Queued && m.Status != message.Queued {
		for i, id := range in.queued {
			if id == m.ID {
				in.queued = append(in.queued[:i], in.queued[i+1:]...)
				break
			}
		}
	}
	if m.Status.Terminal() && !prev.Terminal() {
		s.elems[m.ID] = s.finished.PushBack(m)
		s.finishedBytes += m.Size()
	}
	if in.inFlight == 0 && len(in.queued) == 0 {
		delete(s.inboxes, m.ReceiverAgentID)
	}
}

// Get implements messaging.Store.
func (s *Messages) Get(id string) (message.Message, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.byID[id]
	if m == nil {
		return message.Message{}, false
	}
	return *m, true
}

// Active implements messaging.Store.
func (s *Messages) Active() []message.Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]message.Message, 0, len(s.byID)-s.finished.Len())
	for _, m := range s.byID {
		if !m.Status.Terminal() {
			out = append(out, *m)
		}
	}
	return out
}

// Evict implements messaging.Store.
func (s *Messages) Evict(cutoff time.Time, budget int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for e := s.finished.Front(); e != nil; e = s.finished.Front() {
		m := e.Value.(*message.Message)
		if !m.FinishedAt.Before(cutoff) && s.finishedBytes <= budget {
			return
		}
		s.finished.Remove(e)
		delete(s.elems, m.ID)
		delete(s.byID, m.ID)
		s.finishedBytes -= m.Size()
	}
}

// Stats reports how many messages the store holds, for tests and metrics.
func (s *Messages) Stats() (active, finished, finishedBytes int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byID) - s.finished.Len(), s.finished.Len(), s.finishedBytes
}
