package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	maxCoverBytes    = 8 << 20
	coverConcurrency = 4
	maxVideoEntries  = 128
	maxCoverEntries  = 512
)

type videoTarget struct {
	localPath string
	remoteURL string
}

// MediaServer serves allowlisted local decrypted MP4 files (with HTTP Range seeking),
// proxied unprotected remote streams, and disk-cached poster images over loopback.
type MediaServer struct {
	coversDir  string
	token      string
	baseURL    string
	ln         net.Listener
	srv        *http.Server
	httpClient *http.Client
	coverSem   chan struct{}
	findFFmpeg func() (string, error)

	mu          sync.RWMutex
	videoOrder  []string
	videoMap    map[string]videoTarget
	coverOrder  []string
	coverURLs   map[string]string
	coverFailed map[string]time.Time
}

func NewMediaServer(coversDir string) (*MediaServer, error) {
	tokBytes := make([]byte, 16)
	if _, err := rand.Read(tokBytes); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(tokBytes)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	ms := &MediaServer{
		coversDir:   coversDir,
		token:       token,
		baseURL:     "http://" + ln.Addr().String() + "/" + token,
		ln:          ln,
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		coverSem:    make(chan struct{}, coverConcurrency),
		findFFmpeg:  FindFFmpeg,
		videoMap:    make(map[string]videoTarget),
		coverURLs:   make(map[string]string),
		coverFailed: make(map[string]time.Time),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/"+token+"/video", ms.handleVideo)
	mux.HandleFunc("/"+token+"/cover", ms.handleCover)
	ms.srv = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		_ = ms.srv.Serve(ln)
	}()
	return ms, nil
}

func (ms *MediaServer) Close() {
	if ms == nil || ms.srv == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = ms.srv.Shutdown(ctx)
}

func (ms *MediaServer) RegisterVideoFile(localPath string) string {
	if ms == nil || localPath == "" {
		return ""
	}
	return ms.putVideoTarget("file:"+localPath, videoTarget{localPath: localPath})
}

func (ms *MediaServer) RegisterVideoURL(rawURL string) string {
	if ms == nil || rawURL == "" {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	clean := u.String()
	return ms.putVideoTarget("url:"+clean, videoTarget{remoteURL: clean})
}

func (ms *MediaServer) putVideoTarget(rawKey string, target videoTarget) string {
	sum := sha256.Sum256([]byte(rawKey))
	key := hex.EncodeToString(sum[:16])

	ms.mu.Lock()
	if _, exists := ms.videoMap[key]; !exists {
		ms.videoMap[key] = target
		ms.videoOrder = append(ms.videoOrder, key)
		for len(ms.videoOrder) > maxVideoEntries {
			evict := ms.videoOrder[0]
			ms.videoOrder = ms.videoOrder[1:]
			delete(ms.videoMap, evict)
		}
	} else {
		ms.videoMap[key] = target
	}
	ms.mu.Unlock()
	return ms.baseURL + "/video?id=" + url.QueryEscape(key)
}

func (ms *MediaServer) RegisterCover(rawURL string) string {
	if ms == nil || rawURL == "" {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	clean := u.String()
	sum := sha1.Sum([]byte(clean))
	key := hex.EncodeToString(sum[:])

	ms.mu.Lock()
	if _, exists := ms.coverURLs[key]; !exists {
		ms.coverURLs[key] = clean
		ms.coverOrder = append(ms.coverOrder, key)
		for len(ms.coverOrder) > maxCoverEntries {
			evict := ms.coverOrder[0]
			ms.coverOrder = ms.coverOrder[1:]
			delete(ms.coverURLs, evict)
		}
	}
	ms.mu.Unlock()
	return ms.baseURL + "/cover?id=" + url.QueryEscape(key)
}

func (ms *MediaServer) handleVideo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	ms.mu.RLock()
	target, ok := ms.videoMap[id]
	ms.mu.RUnlock()
	if !ok {
		http.NotFound(w, r)
		return
	}

	if target.localPath != "" {
		f, err := os.Open(target.localPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil || st.IsDir() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Cache-Control", "no-store")
		http.ServeContent(w, r, filepath.Base(target.localPath), st.ModTime(), f)
		return
	}

	ms.proxyVideo(w, r, target.remoteURL)
}

func (ms *MediaServer) proxyVideo(w http.ResponseWriter, r *http.Request, rawURL string) {
	req, err := http.NewRequestWithContext(r.Context(), r.Method, rawURL, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if rng := r.Header.Get("Range"); rng != "" {
		req.Header.Set("Range", rng)
	}
	resp, err := mediaHTTPClient.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for _, hdr := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := resp.Header.Get(hdr); v != "" {
			w.Header().Set(hdr, v)
		}
	}
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "video/mp4")
	}
	w.WriteHeader(resp.StatusCode)
	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, resp.Body)
	}
}

func (ms *MediaServer) handleCover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	key := r.URL.Query().Get("id")
	if !safeIDRegex.MatchString(key) {
		http.NotFound(w, r)
		return
	}
	ms.mu.RLock()
	rawURL, ok := ms.coverURLs[key]
	failedAt := ms.coverFailed[key]
	ms.mu.RUnlock()
	if !ok {
		http.NotFound(w, r)
		return
	}

	if ms.coversDir != "" {
		cachedPath := filepath.Join(ms.coversDir, key+".img")
		if data, err := os.ReadFile(cachedPath); err == nil && len(data) > 0 {
			serveCoverBytes(w, data)
			return
		}
		// Reuse legacy covers cached as <sha1>.jpg too.
		legacyPath := filepath.Join(ms.coversDir, key+".jpg")
		if data, err := os.ReadFile(legacyPath); err == nil && len(data) > 0 {
			serveCoverBytes(w, data)
			return
		}
	}

	if !failedAt.IsZero() && time.Since(failedAt) < 5*time.Minute {
		http.Error(w, "cover temporarily unavailable", http.StatusBadGateway)
		return
	}

	data, err := ms.fetchAndPrepareCover(r.Context(), key, rawURL)
	if err != nil {
		ms.mu.Lock()
		ms.coverFailed[key] = time.Now()
		ms.mu.Unlock()
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	ms.mu.Lock()
	delete(ms.coverFailed, key)
	ms.mu.Unlock()
	serveCoverBytes(w, data)
}

func serveCoverBytes(w http.ResponseWriter, data []byte) {
	ct := http.DetectContentType(data)
	if !strings.HasPrefix(ct, "image/") {
		ct = "image/jpeg"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

func (ms *MediaServer) fetchAndPrepareCover(ctx context.Context, key, rawURL string) ([]byte, error) {
	select {
	case ms.coverSem <- struct{}{}:
		defer func() { <-ms.coverSem }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	data, err := ms.downloadCover(ctx, rawURL)
	if err != nil {
		return nil, err
	}

	ct := http.DetectContentType(data)
	if ct == "image/jpeg" || ct == "image/png" || ct == "image/webp" || ct == "image/gif" {
		if ms.coversDir != "" {
			_ = writeAtomic(filepath.Join(ms.coversDir, key+".img"), data)
		}
		return data, nil
	}

	if ms.coversDir == "" {
		return nil, errors.New("cannot convert cover without cache directory")
	}
	if err := os.MkdirAll(ms.coversDir, 0o700); err != nil {
		return nil, err
	}
	rawPath := filepath.Join(ms.coversDir, fmt.Sprintf("%s.%d.raw", key, time.Now().UnixNano()))
	tmpJPG := filepath.Join(ms.coversDir, fmt.Sprintf("%s.%d.jpg", key, time.Now().UnixNano()))
	defer func() {
		_ = os.Remove(rawPath)
		_ = os.Remove(tmpJPG)
	}()
	if err := os.WriteFile(rawPath, data, 0o600); err != nil {
		return nil, err
	}
	if err := ms.convertCoverToJPEG(ctx, rawPath, tmpJPG); err != nil {
		return nil, err
	}
	converted, err := os.ReadFile(tmpJPG)
	if err != nil || len(converted) == 0 {
		return nil, errors.New("cover conversion produced empty file")
	}
	_ = writeAtomic(filepath.Join(ms.coversDir, key+".img"), converted)
	return converted, nil
}

func (ms *MediaServer) downloadCover(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := range 2 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, err
		}
		resp, err := ms.httpClient.Do(req)
		if err != nil {
			lastErr = err
			if attempt == 0 {
				time.Sleep(250 * time.Millisecond)
			}
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxCoverBytes+1))
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			lastErr = fmt.Errorf("cover HTTP %d", resp.StatusCode)
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				return nil, lastErr
			}
			continue
		}
		if readErr != nil {
			lastErr = readErr
			continue
		}
		if len(body) > maxCoverBytes {
			return nil, errors.New("cover too large")
		}
		return bytes.Clone(body), nil
	}
	if lastErr == nil {
		return nil, errors.New("cover download failed")
	}
	return nil, lastErr
}

func (ms *MediaServer) convertCoverToJPEG(ctx context.Context, rawPath, outPath string) error {
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if runtime.GOOS == "darwin" {
		cmd := exec.CommandContext(cctx, "sips", "-s", "format", "jpeg", "-s", "formatOptions", "70", "--resampleWidth", "280", rawPath, "--out", outPath)
		if out, err := cmd.CombinedOutput(); err == nil {
			return nil
		} else if ms.findFFmpeg == nil {
			return fmt.Errorf("sips failed: %v (%s)", err, string(out))
		}
	}
	if ms.findFFmpeg == nil {
		return ErrFFmpegMissing
	}
	bin, err := ms.findFFmpeg()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(cctx, bin, "-v", "error", "-y", "-i", rawPath, "-frames:v", "1", "-vf", "scale=280:-2", "-q:v", "6", "-update", "1", outPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg cover failed: %v (%s)", err, string(out))
	}
	return nil
}
