package server

import (
	"net/http"
	"path/filepath"
)

func RegisterRoutes(mux *http.ServeMux, wsManager *WSManager, webDir string) {
	mux.HandleFunc("/ws", wsManager.HandleUpgrade)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
			return
		}
		http.FileServer(http.Dir(webDir)).ServeHTTP(w, r)
	})
}
