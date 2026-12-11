package app

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// spaHandler serves the built frontend and falls back to index.html for
// client-side routes, so reloading on e.g. /settings (Cmd+R) does not show
// a blank window. Paths with an extension are real assets and may 404.
func spaHandler(assets fs.FS) http.Handler {
	files := application.AssetFileServerFS(assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" && path.Ext(name) == "" {
			if _, err := fs.Stat(assets, name); err != nil {
				r = r.Clone(r.Context())
				r.URL.Path = "/"
			}
		}
		files.ServeHTTP(w, r)
	})
}
