package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sort"
	"syscall"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/localconfig"
	"github.com/maple52046/agent-grid/internal/adapter/runtime/cmdruntime"
	"github.com/maple52046/agent-grid/internal/adapter/runtime/httpruntime"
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
