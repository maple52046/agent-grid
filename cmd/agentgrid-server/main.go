// Command agentgrid-server runs the AgentGrid hub: registry, channels,
// message routing, the HTTP API, the MCP server, and the dashboard.
//
// Usage:
//
//	agentgrid-server [serve] [flags]      run the server (default)
//	agentgrid-server admin create [flags] create an admin user
//	agentgrid-server migrate [flags]      apply database migrations
//	agentgrid-server backup --out FILE    snapshot the database
//	agentgrid-server healthcheck [--url]  probe a running server
//	agentgrid-server version
//
// Every flag can also be set through an AGENTGRID_<FLAG> environment
// variable, for example AGENTGRID_LISTEN_ADDR.
package main

import (
	"context"
	"fmt"
	"os"
)

// version is set at build time through -ldflags "-X main.version=...".
var version = "dev"

func main() {
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		cmd, args = args[0], args[1:]
	}
	ctx := context.Background()
	var err error
	switch cmd {
	case "serve":
		err = serve(ctx, args)
	case "admin":
		err = admin(ctx, args)
	case "migrate":
		err = migrate(ctx, args)
	case "backup":
		err = backup(ctx, args)
	case "healthcheck":
		err = healthcheck(ctx, args)
	case "version":
		fmt.Println("agentgrid-server", version)
	case "help", "-h", "--help":
		fmt.Println("usage: agentgrid-server [serve|admin create|migrate|backup|healthcheck|version] [flags]")
	default:
		err = fmt.Errorf("unknown command %q; run agentgrid-server help", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentgrid-server:", err)
		os.Exit(1)
	}
}
