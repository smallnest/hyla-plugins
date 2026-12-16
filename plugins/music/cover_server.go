package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// CoverServer serves cached album artwork from coversDir on loopback HTTP.
type CoverServer struct {
	coversDir string
	srv       *http.Server
	ln        net.Listener
	baseURL   string
}

// StartCoverServer binds 127.0.0.1:0 and serves /cover/<filename> safely.
func StartCoverServer(coversDir string) (*CoverServer, error) {
	if err := os.MkdirAll(coversDir, 0o755); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	cs := &CoverServer{
		coversDir: coversDir,
		ln:        ln,
		baseURL:   fmt.Sprintf("http://%s", ln.Addr().String()),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/cover/", cs.handleCover)
	cs.srv = &http.Server{Handler: mux}
	go func() {
		_ = cs.srv.Serve(ln)
	}()
	return cs, nil
}

func (cs *CoverServer) URLFor(key string) string {
	if cs == nil || strings.TrimSpace(key) == "" {
		return ""
	}
	return cs.baseURL + "/cover/" + filepath.Base(key)
}

func (cs *CoverServer) Close() {
	if cs != nil && cs.srv != nil {
		_ = cs.srv.Close()
	}
}

func (cs *CoverServer) handleCover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/cover/")
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(cs.coversDir, name)
	data, err := os.ReadFile(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".webp":
		w.Header().Set("Content-Type", "image/webp")
	case ".gif":
		w.Header().Set("Content-Type", "image/gif")
	default:
		w.Header().Set("Content-Type", "image/jpeg")
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(data)
	}
}
