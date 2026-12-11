// Package frontend embeds the built UI (react-router build → dist/client) so
// the desktop app and the headless server ship the exact same bundle.
package frontend

import (
	"embed"
	"io/fs"
)

//go:embed all:dist/client
var dist embed.FS

// Dist returns the built UI rooted at dist/client.
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist/client")
	if err != nil {
		panic(err) // fixed path embedded above: cannot fail at runtime
	}
	return sub
}
