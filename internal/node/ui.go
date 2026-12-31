package node

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// The production React build is copied here by the release workflow.
// A placeholder index.html is kept in source so plain Go tests still compile.
//go:embed web/*
var embeddedUI embed.FS

// serveUI serves the embedded single-page application without Node.js or npm.
func (n *Node) serveUI(mux *http.ServeMux) {
	uiFS, err := fs.Sub(embeddedUI, "web")
	if err != nil {
		return
	}
	files := http.FileServer(http.FS(uiFS))

	// Keep legacy UI entry points working after the React app is embedded.
	mux.HandleFunc("/ui/dashboard.html", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusFound)
	})
	mux.HandleFunc("/ui/wallet.html", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusFound)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" || name == "." {
			name = "index.html"
		}
		if info, statErr := fs.Stat(uiFS, name); statErr != nil || info.IsDir() {
			name = "index.html"
		}
		clone := r.Clone(r.Context())
		urlCopy := *r.URL
		urlCopy.Path = "/" + name
		clone.URL = &urlCopy
		files.ServeHTTP(w, clone)
	})
}
