package watermillbus

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"go.uber.org/goleak"
)

func TestMain(m *testing.M) { goleak.VerifyTestMain(m) }

func newBus(t *testing.T) *Bus {
	t.Helper()
	b, err := New(slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := b.Close(); err != nil {
			t.Errorf("Close = %v", err)
		}
	})
	return b
}

func received(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	case <-time.After(2 * time.Second):
		return false
	}
}

func TestInboxWakesOnlyWatchersOfThatAgent(t *testing.T) {
	b := newBus(t)
	wakeA, stopA := b.WatchInbox([]string{"a"})
	defer stopA()
	wakeB, stopB := b.WatchInbox([]string{"b"})
	defer stopB()
	b.NotifyInbox("a")
	if !received(wakeA) {
		t.Fatal("watcher of a was not woken")
	}
	select {
	case <-wakeB:
		t.Error("watcher of b was woken by a's signal")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestSignalsCoalesceWithoutBlocking(t *testing.T) {
	b := newBus(t)
	wake, stop := b.WatchFinished("m1")
	defer stop()
	// A watcher that never reads must not stall publishers or the dispatcher.
	for range 1000 {
		b.NotifyFinished("m1")
	}
	other, stopOther := b.WatchFinished("m2")
	defer stopOther()
	b.NotifyFinished("m2")
	if !received(other) {
		t.Fatal("a slow watcher blocked signals for other messages")
	}
	if !received(wake) {
		t.Error("coalesced signals did not wake the watcher")
	}
}

func TestStoppedWatchIsForgotten(t *testing.T) {
	b := newBus(t)
	_, stop := b.WatchInbox([]string{"a"})
	stop()
	b.mu.Lock()
	n := len(b.inbox)
	b.mu.Unlock()
	if n != 0 {
		t.Errorf("%d inbox watch entries remain after stop, want 0", n)
	}
}
