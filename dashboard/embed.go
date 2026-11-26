// Package dashboard embeds the built web dashboard (dashboard/dist) so the
// server binary serves it without a separate frontend server. Build the
// dashboard (make dashboard) before building Go code that imports it.
package dashboard

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// FS returns the built dashboard, with index.html at its root.
func FS() (fs.FS, error) { return fs.Sub(dist, "dist") }
