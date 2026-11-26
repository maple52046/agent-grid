// Command agentgrid is the AgentGrid client. It connects this machine to an
// AgentGrid server, registers local agents, keeps them online, delivers
// messages to their runtimes, and offers an MCP bridge so a local agent can
// discover and message other agents.
//
// Usage:
//
//	agentgrid connect <server-url> [--pairing_token T | --username U]
//	agentgrid agent add [--preset claude|codex|cursor | -- <command>...]
//	agentgrid agent list
//	agentgrid agent remove <name>
//	agentgrid status
//	agentgrid run
//	agentgrid send --to <user>/<agent> [--channel C] [--from A] <text>
//	agentgrid mcp [--agent NAME]
//	agentgrid mcp config claude|codex|cursor [--agent NAME] [--write]
//
// Every command accepts --config_dir (default $AGENTGRID_CONFIG_DIR or the
// user configuration directory) and --json for machine-readable output.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
)

// version is set at build time through -ldflags "-X main.version=...".
var version = "dev"

const usage = `usage: agentgrid <command> [flags]

commands:
  connect <server-url>   pair this machine with an AgentGrid server
  agent add|list|remove  manage the agents this machine serves
  status                 show the connection and agent status
  run                    keep the agents online and deliver their messages
  send                   send a message to another agent
  mcp                    run the MCP bridge on stdio
  mcp config <tool>      print or write MCP settings for claude, codex, or cursor
  version                print the version`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	ctx := context.Background()
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "connect":
		err = connect(ctx, args)
	case "agent", "agents":
		err = agentCmd(ctx, args)
	case "status":
		err = status(ctx, args)
	case "run":
		err = run(ctx, args)
	case "send":
		err = send(ctx, args)
	case "mcp":
		err = mcpCmd(ctx, args)
	case "version":
		fmt.Println("agentgrid", version)
	case "help", "-h", "--help":
		fmt.Println(usage)
	default:
		err = fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "agentgrid:", err)
		os.Exit(1)
	}
}
