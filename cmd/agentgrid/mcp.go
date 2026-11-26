package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maple52046/agent-grid/internal/adapter/localconfig"
	"github.com/maple52046/agent-grid/internal/adapter/mcptools"
)

// mcpCmd runs the stdio MCP bridge, or with "config" prints or writes MCP
// settings for an agent CLI.
func mcpCmd(ctx context.Context, args []string) error {
	if len(args) > 0 && args[0] == "config" {
		return mcpConfig(args[1:])
	}
	fs, common := newFlags("mcp")
	agentName := fs.String("agent", "", "local agent the bridge acts as (default: the only local agent)")
	if _, _, err := parse(fs, args); err != nil {
		return err
	}
	s, err := common.load()
	if err != nil {
		return err
	}
	a, err := pickAgent(s.cfg, *agentName)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := mcptools.NewBridge(&mcptools.BridgeBackend{Client: s.client, AgentID: a.ID, AgentRef: s.cfg.Username + "/" + a.Name}, version)
	// Stdout carries the MCP protocol; diagnostics go to stderr only.
	return server.Run(ctx, &mcp.StdioTransport{})
}

func pickAgent(cfg localconfig.Config, name string) (localconfig.Agent, error) {
	if name != "" {
		a, _, ok := cfg.AgentByName(name)
		if !ok {
			return localconfig.Agent{}, fmt.Errorf("no local agent %q; see agentgrid agent list", name)
		}
		return a, nil
	}
	switch len(cfg.Agents) {
	case 1:
		return cfg.Agents[0], nil
	case 0:
		return localconfig.Agent{}, errors.New("no local agent; add one with: agentgrid agent add")
	default:
		names := make([]string, 0, len(cfg.Agents))
		for _, a := range cfg.Agents {
			names = append(names, a.Name)
		}
		return localconfig.Agent{}, fmt.Errorf("--agent is required: one of %s", strings.Join(names, ", "))
	}
}

// mcpConfig prints, and with --write stores, the MCP server entry an agent
// CLI needs to run the bridge. Only project-level files are written; tools
// that keep MCP servers in user-level configuration get the command to run.
func mcpConfig(args []string) error {
	fs, common := newFlags("mcp config")
	agentName := fs.String("agent", "", "local agent the bridge acts as (default: the only local agent)")
	write := fs.Bool("write", false, "write the project-level configuration file")
	project := fs.String("dir", ".", "project directory whose configuration file --write updates")
	serverName := fs.String("name", "agentgrid", "name of the MCP server entry")
	pos, _, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: agentgrid mcp config claude|codex|cursor [--agent NAME] [--write] [--dir DIR]")
	}
	s, err := common.load()
	if err != nil {
		return err
	}
	a, err := pickAgent(s.cfg, *agentName)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := filepath.Abs(s.dir)
	if err != nil {
		return err
	}
	bridgeArgs := []string{"mcp", "--agent", a.Name, "--config_dir", dir}
	entry := map[string]any{"command": exe, "args": bridgeArgs}

	var file string
	switch pos[0] {
	case "claude":
		entry = map[string]any{"type": "stdio", "command": exe, "args": bridgeArgs}
		file = filepath.Join(*project, ".mcp.json")
	case "cursor":
		file = filepath.Join(*project, ".cursor", "mcp.json")
	case "codex":
		cmdline := "codex mcp add " + *serverName + " -- " + shellQuote(append([]string{exe}, bridgeArgs...))
		if *common.json {
			return printJSON(map[string]any{"command": cmdline, "server": entry})
		}
		fmt.Printf("# Codex keeps MCP servers in ~/.codex/config.toml. Add this one with:\n%s\n\n# or add to ~/.codex/config.toml:\n[mcp_servers.%s]\ncommand = %q\nargs = [%s]\n",
			cmdline, *serverName, exe, tomlList(bridgeArgs))
		if *write {
			fmt.Fprintln(os.Stderr, "note: --write leaves Codex's user configuration unchanged; run the command above.")
		}
		return nil
	default:
		return fmt.Errorf("unknown tool %q; use claude, codex, or cursor", pos[0])
	}

	doc := map[string]any{"mcpServers": map[string]any{*serverName: entry}}
	if !*write {
		if *common.json {
			return printJSON(doc)
		}
		b, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return err
		}
		fmt.Printf("# %s\n%s\n", file, b)
		return nil
	}
	if err := mergeMCPFile(file, *serverName, entry); err != nil {
		return err
	}
	fmt.Printf("Wrote MCP server %q to %s\n", *serverName, file)
	return nil
}

// mergeMCPFile sets mcpServers[name] in the JSON file, keeping other entries.
// The file holds no secret: the credential stays in the agentgrid configuration.
func mergeMCPFile(file, name string, entry map[string]any) error {
	doc := map[string]any{}
	if b, err := os.ReadFile(file); err == nil {
		if err := json.Unmarshal(b, &doc); err != nil {
			return fmt.Errorf("%s is not valid JSON: %w", file, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	servers, _ := doc["mcpServers"].(map[string]any)
	if servers == nil {
		servers = map[string]any{}
	}
	servers[name] = entry
	doc["mcpServers"] = servers
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, append(b, '\n'), 0o644)
}

func shellQuote(args []string) string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		if a != "" && !strings.ContainsAny(a, " \t\"'\\$`") {
			out = append(out, a)
			continue
		}
		out = append(out, "'"+strings.ReplaceAll(a, "'", `'\''`)+"'")
	}
	return strings.Join(out, " ")
}

func tomlList(xs []string) string {
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		out = append(out, fmt.Sprintf("%q", x))
	}
	return strings.Join(out, ", ")
}
