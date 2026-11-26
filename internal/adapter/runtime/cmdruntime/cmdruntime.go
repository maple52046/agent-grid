// Package cmdruntime runs a message through a local command: the message
// arrives on stdin (or as an argument), and stdout is the reply.
package cmdruntime

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/app/connector"
	"github.com/maple52046/agent-grid/internal/domain/message"
)

// Placeholder in an argument is replaced by the message content when Input
// is "arg". The substitution never involves a shell.
const Placeholder = "{message}"

// Runtime is a command runtime.
type Runtime struct {
	// Argv is the command and its arguments.
	Argv []string
	// Input is "stdin" or "arg".
	Input string
	Dir   string
	// Env holds extra environment variables as "KEY=value".
	Env       []string
	MaxOutput int
}

// stderrTail bounds how much of stderr a failure reports.
const stderrTail = 4 << 10

// Run implements connector.Runtime.
func (r *Runtime) Run(ctx context.Context, m message.Message) (string, error) {
	if len(r.Argv) == 0 {
		return "", &connector.RuntimeError{Code: message.CodeRuntimeError, Err: errors.New("no command configured")}
	}
	argv := make([]string, len(r.Argv))
	for i, a := range r.Argv {
		if r.Input == "arg" {
			a = strings.ReplaceAll(a, Placeholder, m.Content)
		}
		argv[i] = a
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = r.Dir
	cmd.Env = append(os.Environ(), r.Env...)
	cmd.Env = append(cmd.Env,
		"AGENTGRID_MESSAGE_ID="+m.ID,
		"AGENTGRID_CHANNEL="+m.ChannelName,
		"AGENTGRID_SENDER="+m.SenderRef,
		"AGENTGRID_AGENT="+m.ReceiverRef,
		"AGENTGRID_CORRELATION_ID="+m.CorrelationID,
	)
	if r.Input != "arg" {
		cmd.Stdin = strings.NewReader(m.Content)
	}
	stdout := &capped{limit: r.MaxOutput}
	stderr := &tail{limit: stderrTail}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	tree := newProcessTree(cmd)
	cmd.Cancel = tree.kill
	// Grandchildren may keep stdout open after the tree is killed; WaitDelay
	// stops Wait from blocking on them forever.
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		return "", &connector.RuntimeError{Code: message.CodeRuntimeError, Err: fmt.Errorf("start %s: %w", argv[0], err)}
	}
	tree.attach()
	err := cmd.Wait()
	tree.release()
	switch {
	case ctx.Err() != nil:
		return "", &connector.RuntimeError{Code: message.CodeTimeout, Err: fmt.Errorf("stopped %s: %w", argv[0], ctx.Err())}
	case stdout.overflow:
		return "", &connector.RuntimeError{Code: message.CodeResultTooLarge, Err: fmt.Errorf("output exceeds %d bytes", r.MaxOutput)}
	case err != nil:
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		} else {
			msg = err.Error() + ": " + msg
		}
		return strings.TrimRight(stdout.String(), "\r\n"), &connector.RuntimeError{Code: message.CodeRuntimeError, Err: errors.New(msg)}
	}
	return strings.TrimRight(stdout.String(), "\r\n"), nil
}

// capped keeps up to limit bytes and records whether more arrived. It does
// not embed bytes.Buffer: io.Copy would use the promoted ReadFrom and bypass
// the limit.
type capped struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (c *capped) Write(p []byte) (int, error) {
	if room := c.limit - c.buf.Len(); room < len(p) {
		c.overflow = true
		if room > 0 {
			c.buf.Write(p[:room])
		}
		return len(p), nil
	}
	return c.buf.Write(p)
}

func (c *capped) String() string { return c.buf.String() }

// tail keeps the last limit bytes written.
type tail struct {
	buf   []byte
	limit int
}

func (t *tail) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.limit {
		t.buf = t.buf[len(t.buf)-t.limit:]
	}
	return len(p), nil
}

func (t *tail) String() string { return string(t.buf) }
