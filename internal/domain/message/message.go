// Package message defines agent-to-agent messages, their lifecycle, and the
// limits that bound how many may be pending or running at once.
package message

import (
	"time"
	"unicode/utf8"

	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// Status is the lifecycle state of a message.
type Status string

// Message states. Completed, Failed, Timeout, and Unknown are terminal.
const (
	Queued     Status = "queued"
	Dispatched Status = "dispatched"
	Running    Status = "running"
	Completed  Status = "completed"
	Failed     Status = "failed"
	Timeout    Status = "timeout"
	// Unknown means the receiving client disappeared after claiming the
	// message, so whether it ran is unknown; it is never re-delivered.
	Unknown Status = "unknown"
)

// Terminal reports whether s is a final state.
func (s Status) Terminal() bool {
	switch s {
	case Completed, Failed, Timeout, Unknown:
		return true
	default:
		return false
	}
}

// InFlight reports whether a client holds the message.
func (s Status) InFlight() bool { return s == Dispatched || s == Running }

// transitions lists the allowed state changes. A client may reply without
// reporting the start, so Dispatched may go straight to Completed or Failed.
var transitions = map[Status][]Status{
	Queued:     {Dispatched, Failed, Timeout},
	Dispatched: {Running, Completed, Failed, Timeout, Unknown},
	Running:    {Completed, Failed, Timeout, Unknown},
}

// CanTransition reports whether a message may move from one state to another.
func CanTransition(from, to Status) bool {
	for _, s := range transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

// Problem codes reported for messages, both as request errors and as the
// ErrorCode of a failed message.
const (
	CodeAgentOffline    = "agent_offline"
	CodeQueueFull       = "queue_full"
	CodeAgentBusy       = "agent_busy"
	CodePayloadTooLarge = "payload_too_large"
	CodeResultTooLarge  = "result_too_large"
	CodeInvalidEncoding = "invalid_encoding"
	CodeInvalidTimeout  = "invalid_timeout"
	CodeTimeout         = "timeout"
	CodeClientLost      = "client_lost"
	CodeRuntimeError    = "runtime_error"
	CodeWrongState      = "wrong_state"
)

// Message is a request from one agent to another within a channel, and its
// reply. Messages live only in memory.
type Message struct {
	ID              string
	ChannelID       string
	ChannelName     string
	SenderAgentID   string
	SenderRef       string
	SenderOwnerID   string
	ReceiverAgentID string
	ReceiverRef     string
	ReceiverOwnerID string
	// ClientID is the client that claimed the message.
	ClientID      string
	Content       string
	Reply         string
	Status        Status
	ErrorCode     string
	ErrorMessage  string
	CorrelationID string
	CreatedAt     time.Time
	DeadlineAt    time.Time
	DispatchedAt  time.Time
	StartedAt     time.Time
	FinishedAt    time.Time
}

// overheadBytes approximates the memory a message holds besides its texts
// (IDs, references, timestamps), so that budgets also bound many tiny messages.
const overheadBytes = 512

// Size returns the approximate memory the message holds.
func (m Message) Size() int {
	return overheadBytes + len(m.Content) + len(m.Reply) + len(m.ErrorMessage)
}

// Limits bounds concurrency, queue depth, timing, and sizes.
type Limits struct {
	// ConcurrencyPerAgent bounds the messages an agent handles at once.
	ConcurrencyPerAgent int
	// PendingPerAgent bounds the queued messages waiting for an agent.
	PendingPerAgent int
	DefaultTimeout  time.Duration
	MaxTimeout      time.Duration
	LongPoll        time.Duration
	Heartbeat       time.Duration
	OfflineAfter    time.Duration
	// MaxRequestBytes bounds a send request, content included.
	MaxRequestBytes int
	MaxResultBytes  int
	// ResultRetention is how long finished messages stay queryable.
	ResultRetention time.Duration
	// ResultBudgetBytes bounds the memory held by finished messages; the
	// oldest are evicted first.
	ResultBudgetBytes int
}

// DefaultLimits returns the MVP defaults.
func DefaultLimits() Limits {
	return Limits{
		ConcurrencyPerAgent: 2,
		PendingPerAgent:     16,
		DefaultTimeout:      5 * time.Minute,
		MaxTimeout:          60 * time.Minute,
		LongPoll:            20 * time.Second,
		Heartbeat:           15 * time.Second,
		OfflineAfter:        45 * time.Second,
		MaxRequestBytes:     64 << 10,
		MaxResultBytes:      1 << 20,
		ResultRetention:     15 * time.Minute,
		ResultBudgetBytes:   64 << 20,
	}
}

// Deadline returns when a message created at created must finish, given the
// requested timeout (zero selects the default).
func (l Limits) Deadline(created time.Time, requested time.Duration) (time.Time, error) {
	if requested == 0 {
		requested = l.DefaultTimeout
	}
	if requested < 0 || requested > l.MaxTimeout {
		return time.Time{}, problem.Invalid(CodeInvalidTimeout, "timeout must be between 1s and %s", l.MaxTimeout)
	}
	return created.Add(requested), nil
}

// ValidateText reports whether s is UTF-8 text of at most limit bytes.
func ValidateText(s string, limit int, tooLargeCode string) error {
	if len(s) > limit {
		return problem.New(problem.KindTooLarge, tooLargeCode, "text exceeds %d bytes", limit)
	}
	if !utf8.ValidString(s) {
		return problem.Invalid(CodeInvalidEncoding, "text must be valid UTF-8")
	}
	return nil
}
