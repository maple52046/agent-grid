package main

import (
	"context"
	"errors"
)

// mcpCmd runs the MCP bridge or prints MCP settings.
func mcpCmd(_ context.Context, _ []string) error {
	return errors.New("the MCP bridge is not part of this build yet")
}
