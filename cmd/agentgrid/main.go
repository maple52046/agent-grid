// Command agentgrid is the AgentGrid client: it registers local agents,
// keeps them online, delivers messages to their runtimes, and bridges MCP.
package main

import (
	"fmt"
)

// version is set at build time through -ldflags "-X main.version=...".
var version = "dev"

func main() {
	fmt.Printf("agentgrid %s\n", version)
}
