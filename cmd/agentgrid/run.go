package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"sort"
	"syscall"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/localconfig"
	"github.com/maple52046/agent-grid/internal/adapter/runtime/cmdruntime"
	"github.com/maple52046/agent-grid/internal/adapter/runtime/httpruntime"
	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/app/connector"
)

// run keeps the configured agents online and delivers their messages until
// interrupted.
func run(ctx context.Context, args []string) error {
	fs, common := newFlags("run")
	logLevel := fs.String("log_level", "info", "debug, info, warn, or error")
	if _, _, err := parse(fs, args); err != nil {
		return err
	}
	var lv slog.Level
	if err := lv.UnmarshalText([]byte(*logLevel)); err != nil {
		return fmt.Errorf("log_level: %w", err)
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lv}))
	s, err := common.load()
	if err != nil {
		return err
	}
	if len(s.cfg.Agents) == 0 {
		return errors.New("no agents configured; add one with: agentgrid agent add")
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	maxOutput := 1 << 20
	concurrency := 2
	if info, err := s.client.ServerInfo(ctx); err == nil {
		maxOutput, concurrency = info.Limits.MaxResultBytes, info.Limits.ConcurrencyPerAgent
	}
	if err := reconcile(ctx, s, log); err != nil {
		return err
	}
	if len(s.cfg.Agents) == 0 {
		return errors.New("no agents of this machine are registered any more; add one with: agentgrid agent add")
	}
	agents, err := buildAgents(s.cfg.Agents, maxOutput, concurrency)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(s.cfg.Agents))
	for _, a := range s.cfg.Agents {
		names = append(names, s.cfg.Username+"/"+a.Name)
	}
	sort.Strings(names)
	log.Info("serving agents", "server", s.cfg.Server, "agents", names)
	err = connector.New(s.client, agents, log, time.Now).Run(ctx)
	dctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if derr := s.client.Disconnect(dctx); derr != nil {
		log.Debug("disconnect", "error", derr)
	}
	return err
}

// reconcile aligns the local agents with the server: agents unregistered or
// moved to another client are dropped, renamed ones take the new name, and
// duplicates are removed. A server that cannot be reached leaves the list as
// it is; the connector then retries.
func reconcile(ctx context.Context, s *session, log *slog.Logger) error {
	remote, err := s.client.ListAgents(ctx, url.Values{"mine": {"true"}})
	if err != nil {
		log.Warn("could not check the agents with the server", "error", err)
		return nil
	}
	byID := make(map[string]wire.Agent, len(remote))
	for _, a := range remote {
		byID[a.ID] = a
	}
	var kept []localconfig.Agent
	seen := make(map[string]bool)
	changed := false
	for _, a := range s.cfg.Agents {
		r, ok := byID[a.ID]
		switch {
		case seen[a.ID]:
			changed = true
			continue
		case !ok:
			log.Warn("dropping an agent that is no longer registered", "agent", a.Name, "id", a.ID)
			changed = true
			continue
		case r.ClientID != "" && r.ClientID != s.cfg.ClientID:
			log.Warn("dropping an agent that another client now serves", "agent", r.Ref)
			changed = true
			continue
		case r.Name != a.Name:
			log.Info("agent renamed on the server", "from", a.Name, "to", r.Name)
			a.Name = r.Name
			changed = true
		}
		seen[a.ID] = true
		kept = append(kept, a)
	}
	if !changed {
		return nil
	}
	s.cfg.Agents = kept
	return s.save()
}

func buildAgents(local []localconfig.Agent, maxOutput, defaultConcurrency int) ([]connector.Agent, error) {
	out := make([]connector.Agent, 0, len(local))
	for _, a := range local {
		var rt connector.Runtime
		switch a.Runtime.Type {
		case "command", "":
			env := make([]string, 0, len(a.Runtime.Env))
			for k, v := range a.Runtime.Env {
				env = append(env, k+"="+v)
			}
			input := a.Runtime.Input
			if input == "" {
				input = "stdin"
			}
			rt = &cmdruntime.Runtime{Argv: a.Runtime.Command, Input: input, Dir: a.Runtime.Dir, Env: env, MaxOutput: maxOutput}
		case "http":
			rt = httpruntime.New(a.Runtime.URL, nil, maxOutput)
		default:
			return nil, fmt.Errorf("agent %s: unknown runtime %q", a.Name, a.Runtime.Type)
		}
		c := a.Concurrency
		if c <= 0 || c > defaultConcurrency {
			c = defaultConcurrency
		}
		out = append(out, connector.Agent{ID: a.ID, Concurrency: c, Runtime: rt})
	}
	return out, nil
}
