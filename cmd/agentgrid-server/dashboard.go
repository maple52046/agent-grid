package main

import (
	"io/fs"
	"log/slog"
)

// dashboardFS returns the embedded dashboard, or nil while it is not built in.
func dashboardFS(_ *slog.Logger) fs.FS { return nil }
