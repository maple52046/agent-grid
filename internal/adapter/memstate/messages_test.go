package memstate

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/maple52046/agent-grid/internal/app/messaging"
	"github.com/maple52046/agent-grid/internal/domain/message"
)

var t0 = time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)

func msg(id, to string) message.Message {
	return message.Message{ID: id, ReceiverAgentID: to, Status: message.Queued, Content: "x", CreatedAt: t0, DeadlineAt: t0.Add(time.Minute)}
}

func TestEnqueueBoundsTheInbox(t *testing.T) {
	s := NewMessages()
	for i := range 3 {
		if err := s.Enqueue(msg(fmt.Sprint(i), "a"), 3, 2); err != nil {
			t.Fatalf("Enqueue(%d) = %v", i, err)
		}
	}
	if err := s.Enqueue(msg("over", "a"), 3, 2); !errors.Is(err, messaging.ErrQueueFull) {
		t.Errorf("Enqueue over pending limit = %v, want ErrQueueFull", err)
	}
	if err := s.Enqueue(msg("other", "b"), 3, 2); err != nil {
		t.Errorf("Enqueue to another agent = %v, want nil", err)
	}
}

func TestEnqueueWithoutPendingReportsBusy(t *testing.T) {
	s := NewMessages()
	if err := s.Enqueue(msg("1", "a"), 0, 1); err != nil {
		t.Fatalf("Enqueue(1) = %v", err)
	}
	if err := s.Enqueue(msg("2", "a"), 0, 1); !errors.Is(err, messaging.ErrBusy) {
		t.Errorf("Enqueue at concurrency with pending 0 = %v, want ErrBusy", err)
	}
}

func TestClaimRespectsConcurrency(t *testing.T) {
	s := NewMessages()
	for i := range 4 {
		if err := s.Enqueue(msg(fmt.Sprint(i), "a"), 16, 2); err != nil {
			t.Fatal(err)
		}
	}
	got := s.Claim("a", "c1", 5, 2, t0)
	if len(got) != 2 || got[0].ID != "0" || got[1].ID != "1" {
		t.Fatalf("Claim = %v, want the two oldest messages", ids(got))
	}
	if again := s.Claim("a", "c1", 5, 2, t0); len(again) != 0 {
		t.Errorf("Claim at concurrency = %v, want none", ids(again))
	}
	finish(t, s, "0", message.Completed)
	if next := s.Claim("a", "c1", 5, 2, t0); len(next) != 1 || next[0].ID != "2" {
		t.Errorf("Claim after one finished = %v, want [2]", ids(next))
	}
}

func TestSweptQueuedMessageLeavesTheQueue(t *testing.T) {
	s := NewMessages()
	if err := s.Enqueue(msg("1", "a"), 1, 1); err != nil {
		t.Fatal(err)
	}
	finish(t, s, "1", message.Timeout)
	if err := s.Enqueue(msg("2", "a"), 1, 1); err != nil {
		t.Errorf("Enqueue after the queued message timed out = %v, want room", err)
	}
	active, finished, _ := s.Stats()
	if active != 1 || finished != 1 {
		t.Errorf("Stats = %d active, %d finished; want 1, 1", active, finished)
	}
}

func TestEvictDropsOldAndOverBudget(t *testing.T) {
	s := NewMessages()
	for i := range 3 {
		m := msg(fmt.Sprint(i), "a")
		m.Content = "0123456789"
		if err := s.Enqueue(m, 16, 2); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 3 {
		id := fmt.Sprint(i)
		if _, err := s.Update(id, func(m *message.Message) error {
			m.Status, m.FinishedAt = message.Completed, t0.Add(time.Duration(i)*time.Minute)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	s.Evict(t0.Add(30*time.Second), 1<<20)
	if _, ok := s.Get("0"); ok {
		t.Error("message finished before the cutoff was not evicted")
	}
	s.Evict(t0, msg("x", "a").Size()+10)
	if _, ok := s.Get("1"); ok {
		t.Error("oldest message beyond the byte budget was not evicted")
	}
	if _, ok := s.Get("2"); !ok {
		t.Error("newest message within the budget was evicted")
	}
}

func finish(t *testing.T, s *Messages, id string, status message.Status) {
	t.Helper()
	if _, err := s.Update(id, func(m *message.Message) error {
		m.Status, m.FinishedAt = status, t0
		return nil
	}); err != nil {
		t.Fatalf("Update(%s) = %v", id, err)
	}
}

func ids(ms []message.Message) []string {
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m.ID)
	}
	return out
}
