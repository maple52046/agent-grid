//go:build !windows

package cmdruntime

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/maple52046/agent-grid/internal/app/connector"
	"github.com/maple52046/agent-grid/internal/domain/message"
)

func msg(content string) message.Message {
	return message.Message{ID: "msg_1", Content: content, SenderRef: "alice/planner", ChannelName: "general"}
}

func code(err error) string {
	var re *connector.RuntimeError
	if errors.As(err, &re) {
		return re.Code
	}
	return ""
}

func TestStdinInput(t *testing.T) {
	r := &Runtime{Argv: []string{"tr", "a-z", "A-Z"}, Input: "stdin", MaxOutput: 1024}
	got, err := r.Run(t.Context(), msg("hello"))
	if err != nil || got != "HELLO" {
		t.Errorf("Run(tr) = %q, %v; want HELLO", got, err)
	}
}

func TestArgInputIsNotShellExpanded(t *testing.T) {
	r := &Runtime{Argv: []string{"printf", "%s", "{message}"}, Input: "arg", MaxOutput: 1024}
	got, err := r.Run(t.Context(), msg("$(id) ; echo pwned"))
	if err != nil || got != "$(id) ; echo pwned" {
		t.Errorf("Run(printf) = %q, %v; want the literal message", got, err)
	}
}

func TestEnvironmentDescribesTheMessage(t *testing.T) {
	r := &Runtime{Argv: []string{"sh", "-c", "printf '%s %s' \"$AGENTGRID_SENDER\" \"$AGENTGRID_CHANNEL\""}, MaxOutput: 1024}
	got, err := r.Run(t.Context(), msg(""))
	if err != nil || got != "alice/planner general" {
		t.Errorf("Run(env) = %q, %v; want %q", got, err, "alice/planner general")
	}
}

func TestOutputLimit(t *testing.T) {
	r := &Runtime{Argv: []string{"head", "-c", "100", "/dev/zero"}, MaxOutput: 10}
	if _, err := r.Run(t.Context(), msg("")); code(err) != message.CodeResultTooLarge {
		t.Errorf("Run(large output) = %v, want %s", err, message.CodeResultTooLarge)
	}
}

func TestFailureReportsStderr(t *testing.T) {
	r := &Runtime{Argv: []string{"sh", "-c", "echo broken >&2; exit 3"}, MaxOutput: 1024}
	_, err := r.Run(t.Context(), msg(""))
	if code(err) != message.CodeRuntimeError || !strings.Contains(err.Error(), "broken") {
		t.Errorf("Run(failing) = %v, want runtime_error mentioning stderr", err)
	}
}

func TestTimeoutKillsTheProcessTree(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	// The shell starts a grandchild that would outlive a plain kill of the shell.
	r := &Runtime{Argv: []string{"sh", "-c", "sleep 30 & echo $! > " + pidFile + "; wait"}, MaxOutput: 1024}
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := r.Run(ctx, msg(""))
	if code(err) != message.CodeTimeout {
		t.Fatalf("Run(sleep) = %v, want %s", err, message.CodeTimeout)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("Run(sleep) took %s after the timeout", elapsed)
	}
	b, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("read child pid: %v", err)
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	deadline := time.Now().Add(2 * time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			t.Fatalf("grandchild %d still runs after the timeout", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
