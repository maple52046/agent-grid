package main

import (
	"log/slog"
	"net/http"
)

// newMCPHandler returns the MCP endpoint, or nil while MCP is not built in.
func newMCPHandler(_ *services, _ string, _ *slog.Logger) http.Handler { return nil }
