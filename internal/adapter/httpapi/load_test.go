//go:build load

package httpapi_test

import (
	"context"
	"flag"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/serverapi"
	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/message"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// TestLoad drives 30 agents with 20 senders and 50,000 messages while one
// agent is too slow to keep up, and checks that the slow agent only fills
// its own inbox: other agents stay fast, memory stays bounded, and no
// goroutine is left behind.
//
//	go test -tags load -run TestLoad -v ./internal/adapter/httpapi/
var loadMessages = flag.Int("load_messages", 50000, "messages TestLoad sends")

func TestLoad(t *testing.T) {
	const (
		users         = 10
		agentsPerUser = 3
		senders       = 20
	)
	messagesPerRun := *loadMessages
	h := newHarness(t, func(l *message.Limits) {
		l.Heartbeat = time.Second
		l.OfflineAfter = 5 * time.Second
		l.LongPoll = 2 * time.Second
	})
	goroutinesBefore := runtime.NumGoroutine()

	var fast []wire.Agent
	var slow wire.Agent
	clients := make([]*serverapi.Client, users)
	for u := range users {
		name := fmt.Sprintf("user%02d", u)
		h.user(name, account.RoleUser)
		clients[u] = h.client(name)
		var mine []wire.Agent
		for a := range agentsPerUser {
			mine = append(mine, h.agent(clients[u], fmt.Sprintf("agent%d", a), true))
		}
		if u == 0 {
			// A client runs one connector, whose session lists every agent it
			// serves, so the slow agent gets a client of its own.
			slowClient := h.client(name)
			slow = h.agent(slowClient, "slow", true)
			h.serve(slowClient, sleeper(2*time.Second), slow)
			mine = mine[1:]
		}
		h.serve(clients[u], echo(""), mine...)
		fast = append(fast, mine...)
	}
	senderAgent := fast[len(fast)-1]
	senderClient := clients[users-1]
	t.Logf("%d agents online (%d fast, 1 slow)", len(fast)+1, len(fast))

	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)

	var (
		mu        sync.Mutex
		latencies []time.Duration
		sent      atomic.Int64
		queueFull atomic.Int64
		failures  atomic.Int64
	)
	ctx := context.Background()
	start := time.Now()
	var wg sync.WaitGroup
	for s := range senders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(uint64(s), 1))
			for i := s; i < messagesPerRun; i += senders {
				// Every tenth message targets the slow agent without waiting,
				// which keeps its inbox full.
				if i%10 == 0 {
					_, err := senderClient.Send(ctx, wire.SendMessageRequest{Channel: "general", From: senderAgent.ID, To: slow.ID, Content: "slow"})
					switch {
					case problem.CodeOf(err) == message.CodeQueueFull:
						queueFull.Add(1)
					case err != nil:
						failures.Add(1)
					default:
						sent.Add(1)
					}
					continue
				}
				target := fast[rng.IntN(len(fast)-1)]
				t0 := time.Now()
				m, err := senderClient.Send(ctx, wire.SendMessageRequest{Channel: "general", From: senderAgent.ID, To: target.ID, Content: fmt.Sprint(i)})
				if err != nil {
					failures.Add(1)
					continue
				}
				sent.Add(1)
				for !message.Status(m.Status).Terminal() {
					if m, err = senderClient.GetMessage(ctx, m.ID, 20*time.Second); err != nil {
						failures.Add(1)
						break
					}
				}
				if m.Status != string(message.Completed) {
					failures.Add(1)
					continue
				}
				d := time.Since(t0)
				mu.Lock()
				latencies = append(latencies, d)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	slices.Sort(latencies)
	p := func(q float64) time.Duration { return latencies[int(float64(len(latencies)-1)*q)] }
	t.Logf("%d messages in %s (%.0f/s); accepted %d, queue_full %d, failures %d",
		messagesPerRun, elapsed.Round(time.Millisecond), float64(messagesPerRun)/elapsed.Seconds(), sent.Load(), queueFull.Load(), failures.Load())
	t.Logf("fast-agent round trip: p50 %s, p99 %s, max %s", p(0.5), p(0.99), latencies[len(latencies)-1])
	t.Logf("heap in use: %.1f MiB before, %.1f MiB after; goroutines %d", float64(before.HeapInuse)/(1<<20), float64(after.HeapInuse)/(1<<20), runtime.NumGoroutine())

	if failures.Load() > 0 {
		t.Errorf("%d messages failed, want none", failures.Load())
	}
	if queueFull.Load() == 0 {
		t.Error("the slow agent never reported queue_full; the test did not saturate it")
	}
	if p99 := p(0.99); p99 > time.Second {
		t.Errorf("fast-agent p99 = %s, want under 1s while the slow agent is saturated", p99)
	}
	// Finished results are capped by the result budget (64 MiB by default)
	// and queues by their limits, so the heap must not grow with traffic.
	if grown := int64(after.HeapInuse) - int64(before.HeapInuse); grown > 128<<20 {
		t.Errorf("heap grew by %d MiB, want bounded growth", grown>>20)
	}
	if n := runtime.NumGoroutine(); n > goroutinesBefore+200 {
		t.Errorf("goroutines = %d after the run, %d before; want no per-message leak", n, goroutinesBefore)
	}
}

func sleeper(d time.Duration) runtimeFunc {
	return func(ctx context.Context, m message.Message) (string, error) {
		select {
		case <-time.After(d):
			return m.Content, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}
