package node

import (
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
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
			if path.Ext(name) != "" {
				http.NotFound(w, r)
				return
			}
			name = "index.html"
		}
		content, readErr := fs.ReadFile(uiFS, name)
		if readErr != nil {
			http.NotFound(w, r)
			return
		}
		contentType := mime.TypeByExtension(path.Ext(name))
		if name == "index.html" {
			contentType = "text/html; charset=utf-8"
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(content)))
		if r.Method != http.MethodHead {
			_, _ = w.Write(content)
		}
	})
}
