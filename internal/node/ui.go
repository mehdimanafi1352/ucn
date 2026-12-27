package node

import (
	"net/http"
	"os"
	"path/filepath"
)

// serveUI serves the local GUI from internal/ui/ (relative to working dir).
// No embed: the HTML files are read from disk at runtime so they can be
// edited without recompiling.
func (n *Node) serveUI(mux *http.ServeMux) {
	root := filepath.Join("internal", "ui")
	if _, err := os.Stat(root); err != nil {
		return
	}
	fs := http.FileServer(http.Dir(root))
	mux.Handle("/ui/", http.StripPrefix("/ui/", fs))
	mux.HandleFunc("/ui/wallet.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("internal", "walletui", "index.html"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/ui/dashboard.html", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})
}
