package message

import (
	"strings"
	"testing"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/problem"
)

func TestCanTransition(t *testing.T) {
	tests := []struct {
		from, to Status
		want     bool
	}{
		{Queued, Dispatched, true},
		{Queued, Running, false},
		{Queued, Unknown, false},
		{Dispatched, Running, true},
		{Dispatched, Completed, true},
		{Running, Unknown, true},
		{Running, Queued, false},
		{Completed, Failed, false},
		{Timeout, Completed, false},
	}
	for _, tt := range tests {
		if got := CanTransition(tt.from, tt.to); got != tt.want {
			t.Errorf("CanTransition(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.want)
		}
	}
}

func TestTerminal(t *testing.T) {
	for _, s := range []Status{Completed, Failed, Timeout, Unknown} {
		if !s.Terminal() {
			t.Errorf("%s.Terminal() = false, want true", s)
		}
	}
	for _, s := range []Status{Queued, Dispatched, Running} {
		if s.Terminal() {
			t.Errorf("%s.Terminal() = true, want false", s)
		}
	}
}

func TestDeadline(t *testing.T) {
	l := DefaultLimits()
	created := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	got, err := l.Deadline(created, 0)
	if err != nil || !got.Equal(created.Add(5*time.Minute)) {
		t.Errorf("Deadline(default) = %v, %v; want %v", got, err, created.Add(5*time.Minute))
	}
	if _, err := l.Deadline(created, 61*time.Minute); problem.CodeOf(err) != CodeInvalidTimeout {
		t.Errorf("Deadline(61m) error = %v, want %s", err, CodeInvalidTimeout)
	}
}

func TestValidateText(t *testing.T) {
	if err := ValidateText("hello", 10, CodePayloadTooLarge); err != nil {
		t.Errorf("ValidateText(hello) = %v, want nil", err)
	}
	if err := ValidateText(strings.Repeat("x", 11), 10, CodePayloadTooLarge); problem.CodeOf(err) != CodePayloadTooLarge {
		t.Errorf("ValidateText(too long) = %v, want %s", err, CodePayloadTooLarge)
	}
	if err := ValidateText("\xff", 10, CodePayloadTooLarge); problem.CodeOf(err) != CodeInvalidEncoding {
		t.Errorf("ValidateText(invalid UTF-8) = %v, want %s", err, CodeInvalidEncoding)
	}
}
