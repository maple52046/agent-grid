package main

import (
	"io/fs"
	"log/slog"

	"github.com/maple52046/agent-grid/dashboard"
)

// dashboardFS returns the embedded dashboard, or nil if the build lacks it.
func dashboardFS(log *slog.Logger) fs.FS {
	files, err := dashboard.FS()
	if err != nil {
		log.Warn("dashboard unavailable", "error", err)
		return nil
	}
	if _, err := fs.Stat(files, "index.html"); err != nil {
		log.Warn("dashboard unavailable: build it with `make dashboard`", "error", err)
		return nil
	}
	return files
}
