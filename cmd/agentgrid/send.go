package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/domain/message"
)

// send sends a message from a local agent and, by default, waits for the reply.
func send(ctx context.Context, args []string) error {
	fs, common := newFlags("send")
	channel := fs.String("channel", "general", "channel to send through")
	from := fs.String("from", "", "local agent that sends (default: the only local agent)")
	to := fs.String("to", "", "receiving agent: <username>/<agent> or an agent ID")
	timeout := fs.Duration("timeout", 0, "how long the receiver has (default: the server's)")
	wait := fs.Duration("wait", 2*time.Minute, "how long to wait for the reply (0: do not wait)")
	pos, _, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *to == "" {
		return errors.New("--to is required")
	}
	var content string
	if len(pos) == 0 || (len(pos) == 1 && pos[0] == "-") {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		content = string(b)
	} else {
		content = strings.Join(pos, " ")
	}
	s, err := common.load()
	if err != nil {
		return err
	}
	sender, err := pickSender(s, *from)
	if err != nil {
		return err
	}
	m, err := s.client.Send(ctx, wire.SendMessageRequest{Channel: *channel, From: sender, To: *to, Content: content, TimeoutSeconds: int(*timeout / time.Second)})
	if err != nil {
		return err
	}
	deadline := time.Now().Add(*wait)
	for !message.Status(m.Status).Terminal() && time.Now().Before(deadline) {
		step := min(time.Until(deadline), 20*time.Second)
		if m, err = s.client.GetMessage(ctx, m.ID, max(step, time.Second)); err != nil {
			return err
		}
	}
	if *common.json {
		return printJSON(m)
	}
	switch message.Status(m.Status) {
	case message.Completed:
		fmt.Println(m.Reply)
		return nil
	case message.Queued, message.Dispatched, message.Running:
		fmt.Fprintf(os.Stderr, "message %s is still %s; check later with the dashboard or MCP get_message\n", m.ID, m.Status)
		return nil
	default:
		return fmt.Errorf("message %s %s: %s %s", m.ID, m.Status, m.ErrorCode, m.ErrorMessage)
	}
}

// pickSender returns the sending agent's reference.
func pickSender(s *session, from string) (string, error) {
	if from == "" {
		if len(s.cfg.Agents) != 1 {
			return "", errors.New("--from is required when this machine serves zero or several agents")
		}
		return s.cfg.Agents[0].ID, nil
	}
	if a, _, ok := s.cfg.AgentByName(from); ok {
		return a.ID, nil
	}
	return from, nil
}
