// Command agentgrid-server runs the AgentGrid hub: registry, channels,
// message routing, the HTTP API, and the MCP server.
package main

import (
	"fmt"
)

// version is set at build time through -ldflags "-X main.version=...".
var version = "dev"

func main() {
	fmt.Printf("agentgrid-server %s\n", version)
}
