// Package watermillbus implements messaging.Notifier on Watermill's
// in-process GoChannel Pub/Sub, so the server needs no external broker.
package watermillbus

import (
	"context"
	"log/slog"
	"sync"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

const (
	topicInbox    = "inbox.ready"
	topicFinished = "message.finished"
)

// Bus publishes inbox and completion signals through GoChannel and wakes
// local watchers. Delivery of work does not depend on it: GoChannel drops
// messages that have no subscriber and starts one goroutine per message and
// subscriber until it is acknowledged, so each topic has exactly one
// dispatcher that acknowledges at once and never blocks on a watcher.
type Bus struct {
	pubsub *gochannel.GoChannel
	log    *slog.Logger
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu       sync.Mutex
	inbox    map[string]map[*watch]struct{}
	finished map[string]map[*watch]struct{}
}

type watch struct{ ch chan struct{} }

// New starts a Bus; call Close to stop it.
func New(log *slog.Logger) (*Bus, error) {
	ps := gochannel.NewGoChannel(gochannel.Config{
		OutputChannelBuffer: 1024,
		// Persistent would keep every signal in memory forever.
		Persistent:                     false,
		BlockPublishUntilSubscriberAck: false,
	}, watermill.NopLogger{})
	ctx, cancel := context.WithCancel(context.Background())
	b := &Bus{
		pubsub:   ps,
		log:      log,
		cancel:   cancel,
		inbox:    make(map[string]map[*watch]struct{}),
		finished: make(map[string]map[*watch]struct{}),
	}
	for topic, watchers := range map[string]map[string]map[*watch]struct{}{topicInbox: b.inbox, topicFinished: b.finished} {
		msgs, err := ps.Subscribe(ctx, topic)
		if err != nil {
			cancel()
			return nil, err
		}
		b.wg.Add(1)
		go b.dispatch(msgs, watchers)
	}
	return b, nil
}

func (b *Bus) dispatch(msgs <-chan *message.Message, watchers map[string]map[*watch]struct{}) {
	defer b.wg.Done()
	for m := range msgs {
		m.Ack()
		b.wake(watchers, string(m.Payload))
	}
}

func (b *Bus) wake(watchers map[string]map[*watch]struct{}, key string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for w := range watchers[key] {
		select {
		case w.ch <- struct{}{}:
		default:
		}
	}
}

func (b *Bus) publish(topic, key string) {
	if err := b.pubsub.Publish(topic, message.NewMessage(watermill.NewUUID(), []byte(key))); err != nil {
		b.log.Warn("publish signal", "topic", topic, "error", err)
	}
}

func (b *Bus) watch(watchers map[string]map[*watch]struct{}, keys []string) (<-chan struct{}, func()) {
	w := &watch{ch: make(chan struct{}, 1)}
	b.mu.Lock()
	for _, k := range keys {
		if watchers[k] == nil {
			watchers[k] = make(map[*watch]struct{})
		}
		watchers[k][w] = struct{}{}
	}
	b.mu.Unlock()
	return w.ch, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		for _, k := range keys {
			delete(watchers[k], w)
			if len(watchers[k]) == 0 {
				delete(watchers, k)
			}
		}
	}
}

// NotifyInbox signals that the agent's inbox has work.
func (b *Bus) NotifyInbox(agentID string) { b.publish(topicInbox, agentID) }

// WatchInbox watches the inboxes of agentIDs.
func (b *Bus) WatchInbox(agentIDs []string) (<-chan struct{}, func()) {
	return b.watch(b.inbox, agentIDs)
}

// NotifyFinished signals that the message finished.
func (b *Bus) NotifyFinished(messageID string) { b.publish(topicFinished, messageID) }

// WatchFinished watches for the message to finish.
func (b *Bus) WatchFinished(messageID string) (<-chan struct{}, func()) {
	return b.watch(b.finished, []string{messageID})
}

// Close stops the dispatchers and releases the Pub/Sub.
func (b *Bus) Close() error {
	b.cancel()
	err := b.pubsub.Close()
	b.wg.Wait()
	return err
}
