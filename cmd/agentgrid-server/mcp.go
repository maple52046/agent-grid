package main

import (
	"log/slog"
	"net/http"

	"github.com/maple52046/agent-grid/internal/adapter/mcptools"
)

// newMCPHandler returns the /mcp endpoint.
func newMCPHandler(svc *services, version string, _ *slog.Logger) http.Handler {
	return mcptools.NewHandler(svc.accounts, &mcptools.ServerBackend{
		Registry:  svc.registry,
		Channels:  svc.channels,
		Messaging: svc.messaging,
	}, version)
}
