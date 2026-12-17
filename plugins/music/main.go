package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/smallnest/hyla-plugins/internal/pluginkit"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

// pluginVersion must equal the version in hyla-plugin.toml. The build script
// overrides it with -ldflags -X main.pluginVersion=<manifest version>.
var pluginVersion = "1.0.3"

const (
	pluginID   = "hyla.music"
	paneSlotID = "music"
	miniSlotID = "miniplayer"
)

type musicService struct {
	mu               sync.RWMutex
	host             *hylaplugin.Host
	store            *Store
	covers           *CoverServer
	engine           *AudioEngine
	locale           string
	autoPauseOnAgent bool
	autoFetchLyrics  bool
	scanning         bool
	rescanQueued     bool
	lastSessionID    string
	bgCtx            context.Context
	bgCancel         context.CancelFunc
	bgWG             sync.WaitGroup
	lyricsFetcher    *LyricsFetcher
	lyricsMu         sync.Mutex
	lyricsInFlight   map[string]bool
	lyricsMissed     map[string]bool
	lyricsSearchRef  map[string]int
	lyricsAutoCancel context.CancelFunc
	scanWG           sync.WaitGroup
	scanMu           sync.Mutex
}

func newMusicService() *musicService {
	bgCtx, bgCancel := context.WithCancel(context.Background())
	return &musicService{
		locale:          "en",
		autoFetchLyrics: true,
		bgCtx:           bgCtx,
		bgCancel:        bgCancel,
		lyricsFetcher:   NewLyricsFetcher(nil),
		lyricsInFlight:  make(map[string]bool),
		lyricsMissed:    make(map[string]bool),
		lyricsSearchRef: make(map[string]int),
	}
}

func (s *musicService) shutdown() {
	s.lyricsMu.Lock()
	cancelAuto := s.lyricsAutoCancel
	s.lyricsAutoCancel = nil
	s.lyricsMu.Unlock()
	if cancelAuto != nil {
		cancelAuto()
	}
	s.bgCancel()
	s.scanWG.Wait()
	s.bgWG.Wait()
	s.mu.Lock()
	eng := s.engine
	cs := s.covers
	s.engine = nil
	s.covers = nil
	s.mu.Unlock()
	if eng != nil {
		eng.Close()
	}
	if cs != nil {
		cs.Close()
	}
}

func (s *musicService) initRuntime(ctx context.Context, host *hylaplugin.Host, dataDir, locale string, rawSettings map[string]any) error {
	if strings.TrimSpace(locale) != "" {
		s.setLocale(locale)
	}
	if strings.TrimSpace(dataDir) == "" {
		var err error
		dataDir, err = os.MkdirTemp("", "hyla-music-data-*")
		if err != nil {
			return err
		}
	}
	st, err := NewStore(dataDir)
	if err != nil {
		return err
	}
	cs, err := StartCoverServer(st.CoversDir())
	if err != nil {
		return err
	}

	_, _, _, vol, shuffle, repeat, _ := st.Snapshot(cs.URLFor)
	if v, ok := parseVolumeSetting(rawSettings); ok {
		vol = v
	}
	eng := NewAudioEngine(
		st.CacheDir(),
		vol,
		shuffle,
		repeat,
		func(ps PlayerState) {
			s.onPlayerStateChanged(ps)
		},
		func(ps PlayerState, lyricChanged, secChanged bool) {
			s.onPlayerTick(ps, lyricChanged, secChanged)
		},
	)
	eng.SetCoverResolver(st.CoversDir(), cs.URLFor, func(trackID, coverKey string) {
		if st.SetTrackCover(trackID, coverKey) {
			s.mu.RLock()
			h := s.host
			s.mu.RUnlock()
			if h != nil {
				ctx, cancel := context.WithTimeout(s.bgCtx, 2*time.Second)
				defer cancel()
				_ = h.WebViewEmit(ctx, paneSlotID, "music.library", s.libraryPayload(st, cs))
			}
		}
	})
	eng.SetOnTrackPlay(s.onTrackPlay)

	s.mu.Lock()
	s.host = host
	s.store = st
	s.covers = cs
	s.engine = eng
	s.applySettingsLocked(rawSettings)
	s.mu.Unlock()

	if host != nil {
		go func() {
			rctx, cancel := context.WithTimeout(s.bgCtx, 5*time.Second)
			defer cancel()
			s.reloadSettings(rctx)
		}()
	}
	return nil
}

func (s *musicService) ensureReady() (*Store, *CoverServer, *AudioEngine, error) {
	s.mu.RLock()
	st, cs, eng := s.store, s.covers, s.engine
	h := s.host
	loc := s.locale
	s.mu.RUnlock()
	if st != nil && eng != nil {
		return st, cs, eng, nil
	}
	if err := s.initRuntime(context.Background(), h, "", loc, nil); err != nil {
		return nil, nil, nil, err
	}
	s.mu.RLock()
	st, cs, eng = s.store, s.covers, s.engine
	s.mu.RUnlock()
	return st, cs, eng, nil
}

func (s *musicService) setLocale(loc string) {
	s.mu.Lock()
	s.locale = pluginkit.NormalizeLocale(loc)
	s.mu.Unlock()
}

func (s *musicService) resolveLocale(explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return pluginkit.NormalizeLocale(explicit)
	}
	s.mu.RLock()
	loc := s.locale
	s.mu.RUnlock()
	return pluginkit.NormalizeLocale(loc)
}

func localizedMusicTitle(loc string) string {
	switch pluginkit.NormalizeLocale(loc) {
	case "zh-Hans":
		return "音乐"
	case "ja":
		return "ミュージック"
	default:
		return "Music"
	}
}

func parseVolumeSetting(raw map[string]any) (float64, bool) {
	if raw == nil {
		return 0, false
	}
	v, ok := raw["default_volume"]
	if !ok {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return min(max(n/100.0, 0), 1), true
	case int:
		return min(max(float64(n)/100.0, 0), 1), true
	case int64:
		return min(max(float64(n)/100.0, 0), 1), true
	default:
		return 0, false
	}
}

func (s *musicService) applySettingsLocked(raw map[string]any) {
	if raw == nil {
		return
	}
	if ap, ok := raw["auto_pause_on_agent"].(bool); ok {
		s.autoPauseOnAgent = ap
	}
	if af, ok := raw["auto_fetch_lyrics"].(bool); ok {
		s.autoFetchLyrics = af
	}
	if foldersRaw, ok := raw["music_folders"].(string); ok && strings.TrimSpace(foldersRaw) != "" && s.store != nil {
		changed := false
		for _, part := range splitFolders(foldersRaw) {
			before := len(s.store.Folders())
			if list, err := s.store.AddFolder(part); err == nil && len(list) > before {
				changed = true
			}
		}
		if changed {
			s.startRescan()
		}
	}
}

func splitFolders(raw string) []string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, ",", "\n")
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func (s *musicService) reloadSettings(ctx context.Context) {
	s.mu.RLock()
	h := s.host
	s.mu.RUnlock()
	if h == nil {
		return
	}
	res, err := h.GetSettings(ctx, false)
	if err != nil || res == nil {
		return
	}
	s.mu.Lock()
	s.applySettingsLocked(res.Settings)
	s.mu.Unlock()
}

func (s *musicService) onPlayerStateChanged(ps PlayerState) {
	s.mu.RLock()
	st := s.store
	h := s.host
	s.mu.RUnlock()

	if st != nil {
		lastID := ""
		if ps.Track != nil {
			lastID = ps.Track.ID
		}
		_ = st.SetPlaybackPrefs(ps.Volume, ps.Shuffle, ps.Repeat, lastID)
	}
	if h == nil {
		return
	}
	ctx, cancel := context.WithTimeout(s.bgCtx, 2*time.Second)
	defer cancel()
	_ = h.WebViewEmit(ctx, paneSlotID, "music.state", ps)
	_ = h.InvalidateUI(ctx, miniSlotID)
}

func (s *musicService) onPlayerTick(ps PlayerState, lyricChanged, secChanged bool) {
	s.mu.RLock()
	h := s.host
	s.mu.RUnlock()
	if h == nil {
		return
	}
	if !lyricChanged && !secChanged {
		return
	}
	ctx, cancel := context.WithTimeout(s.bgCtx, 2*time.Second)
	defer cancel()
	_ = h.WebViewEmit(ctx, paneSlotID, "music.tick", map[string]any{
		"positionMs":       ps.PositionMS,
		"durationMs":       ps.DurationMS,
		"activeLyricIndex": ps.ActiveLyricIndex,
		"activeLyricText":  ps.ActiveLyricText,
		"activeLyricTrans": ps.ActiveLyricTrans,
		"playing":          ps.Playing,
	})
	if lyricChanged {
		_ = h.InvalidateUI(ctx, miniSlotID)
	}
}

func (s *musicService) beginLyricsSearch(eng *AudioEngine, trackID string) {
	s.lyricsMu.Lock()
	s.lyricsSearchRef[trackID]++
	first := s.lyricsSearchRef[trackID] == 1
	s.lyricsMu.Unlock()
	if first && eng != nil {
		eng.SetLyricsSearching(trackID, true)
	}
}

func (s *musicService) endLyricsSearch(eng *AudioEngine, trackID string) {
	s.lyricsMu.Lock()
	n := s.lyricsSearchRef[trackID] - 1
	last := n <= 0
	if last {
		delete(s.lyricsSearchRef, trackID)
	} else {
		s.lyricsSearchRef[trackID] = n
	}
	s.lyricsMu.Unlock()
	if last && eng != nil {
		eng.SetLyricsSearching(trackID, false)
	}
}

func (s *musicService) onTrackPlay(tr Track) {
	s.bgWG.Add(1)
	go func() {
		defer s.bgWG.Done()
		s.maybeAutoFetchLyrics(tr)
	}()
}

func (s *musicService) maybeAutoFetchLyrics(tr Track) {
	s.mu.RLock()
	autoFetch := s.autoFetchLyrics
	st := s.store
	cs := s.covers
	eng := s.engine
	h := s.host
	fetcher := s.lyricsFetcher
	s.mu.RUnlock()

	if !autoFetch || st == nil || eng == nil || fetcher == nil {
		return
	}
	if len(ParseLRC(tr.Lyrics)) > 0 || st.HasCustomLyrics(tr.ID) {
		return
	}
	if tr.Source == "local" && tr.Path != "" {
		if sidecar := LoadSidecarLRC(tr.Path); len(ParseLRC(sidecar)) > 0 {
			st.SetTrackLyrics(tr.ID, sidecar, false)
			s.applyFetchedLyricsToEngine(st, cs, eng, h, tr, sidecar)
			return
		}
	}

	s.lyricsMu.Lock()
	if s.lyricsMissed[tr.ID] || s.lyricsInFlight[tr.ID] {
		s.lyricsMu.Unlock()
		return
	}
	prevCancel := s.lyricsAutoCancel
	ctx, cancel := context.WithTimeout(s.bgCtx, 15*time.Second)
	s.lyricsAutoCancel = cancel
	s.lyricsInFlight[tr.ID] = true
	s.lyricsMu.Unlock()

	if prevCancel != nil {
		prevCancel()
	}

	s.beginLyricsSearch(eng, tr.ID)
	defer func() {
		cancel()
		s.lyricsMu.Lock()
		delete(s.lyricsInFlight, tr.ID)
		s.lyricsMu.Unlock()
		s.endLyricsSearch(eng, tr.ID)
	}()

	res, _, err := s.fetchAndSaveLyrics(ctx, tr)
	if err != nil {
		if !errors.Is(err, context.Canceled) && ctx.Err() != context.Canceled {
			s.lyricsMu.Lock()
			s.lyricsMissed[tr.ID] = true
			s.lyricsMu.Unlock()
		}
		return
	}
	if res.LRC != "" {
		s.lyricsMu.Lock()
		delete(s.lyricsMissed, tr.ID)
		s.lyricsMu.Unlock()
	}
}

func (s *musicService) fetchAndSaveLyrics(ctx context.Context, tr Track) (LyricsSearchResult, string, error) {
	s.mu.RLock()
	st := s.store
	cs := s.covers
	eng := s.engine
	h := s.host
	fetcher := s.lyricsFetcher
	s.mu.RUnlock()

	if st == nil || eng == nil || fetcher == nil {
		return LyricsSearchResult{}, "", ErrLyricsNotFound
	}

	res, err := fetcher.Fetch(ctx, tr)
	if err != nil {
		return LyricsSearchResult{}, "", err
	}

	var savedPath string
	if tr.Source == "local" && tr.Path != "" {
		if p, werr := SaveSidecarLRC(tr.Path, res.LRC); werr == nil {
			savedPath = p
			st.SetTrackLyrics(tr.ID, res.LRC, true)
		} else if serr := st.SaveLyrics(tr.ID, res.LRC); serr != nil {
			return LyricsSearchResult{}, "", serr
		}
	} else {
		if serr := st.SaveLyrics(tr.ID, res.LRC); serr != nil {
			return LyricsSearchResult{}, "", serr
		}
	}

	s.applyFetchedLyricsToEngine(st, cs, eng, h, tr, res.LRC)
	return res, savedPath, nil
}

func (s *musicService) applyFetchedLyricsToEngine(st *Store, cs *CoverServer, eng *AudioEngine, h *hylaplugin.Host, tr Track, lrc string) {
	var coverFn func(string) string
	if cs != nil {
		coverFn = cs.URLFor
	}
	updated, ok := st.TrackByID(tr.ID, coverFn)
	if !ok {
		updated = tr
		updated.Lyrics = lrc
	} else if strings.TrimSpace(updated.Lyrics) == "" {
		updated.Lyrics = lrc
	}
	eng.UpdateTrackMetadata(updated)
	if h != nil {
		emitCtx, cancel := context.WithTimeout(s.bgCtx, 2*time.Second)
		defer cancel()
		_ = h.WebViewEmit(emitCtx, paneSlotID, "music.library", s.libraryPayload(st, cs))
	}
}

// startRescan runs a library scan in the background. Scans are serialized:
// a request that arrives while one runs sets a flag so the running scan
// repeats with the newest folder list. The earlier "drop if scanning" guard
// lost that second scan and left the library stale.
func (s *musicService) startRescan() {
	s.mu.Lock()
	if s.scanning {
		s.rescanQueued = true
		s.mu.Unlock()
		return
	}
	s.scanning = true
	s.scanWG.Add(1)
	s.mu.Unlock()
	s.bgWG.Add(1)
	go func() {
		defer s.bgWG.Done()
		defer s.scanWG.Done()
		for {
			s.scanMu.Lock()
			s.scanLibraryOnce()
			s.scanMu.Unlock()
			s.mu.Lock()
			if s.rescanQueued && s.bgCtx.Err() == nil {
				s.rescanQueued = false
				s.mu.Unlock()
				continue
			}
			s.scanning = false
			s.mu.Unlock()
			return
		}
	}()
}

// scanLibrarySync runs one scan on the calling goroutine. The add-folder and
// rescan RPCs return the new library in their result, so the scan must finish
// before the result is built. Concurrent scans wait for the running one.
func (s *musicService) scanLibrarySync() {
	s.scanMu.Lock()
	defer s.scanMu.Unlock()
	s.scanLibraryOnce()
}

func (s *musicService) scanLibraryOnce() {
	st, cs, eng, err := s.ensureReady()
	if err != nil {
		return
	}
	s.mu.RLock()
	h := s.host
	s.mu.RUnlock()

	defer func() {
		if h != nil {
			ctx, cancel := context.WithTimeout(s.bgCtx, 2*time.Second)
			defer cancel()
			_ = h.WebViewEmit(ctx, paneSlotID, "music.library", s.libraryPayload(st, cs))
		}
	}()

	tracks := ScanFolders(s.bgCtx, st.Folders(), st.CoversDir())
	if s.bgCtx.Err() != nil {
		return
	}
	if err := st.ReplaceLocalTracks(tracks); err != nil {
		log.Printf("music rescan save error: %v", err)
		return
	}
	cur := eng.State().Track
	if cur != nil {
		if updated, ok := st.TrackByID(cur.ID, cs.URLFor); ok {
			eng.UpdateTrackMetadata(updated)
		}
	}
}

func (s *musicService) libraryPayload(st *Store, cs *CoverServer) map[string]any {
	var coverFn func(string) string
	if cs != nil {
		coverFn = cs.URLFor
	}
	folders, tracks, playlists, _, _, _, _ := st.Snapshot(coverFn)
	albums := BuildAlbums(tracks)
	s.mu.RLock()
	scanning := s.scanning
	s.mu.RUnlock()
	return map[string]any{
		"folders":   folders,
		"tracks":    tracks,
		"albums":    albums,
		"playlists": playlists,
		"scanning":  scanning,
	}
}

func (s *musicService) openMusicPane(ctx context.Context, host *hylaplugin.Host, sessionID, paneID, locale string) error {
	if host == nil {
		return nil
	}
	loc := s.resolveLocale(locale)
	st, err := host.GetState(ctx)
	if err != nil {
		return err
	}
	sess := pluginkit.FindSession(st, sessionID, paneID)
	var sessID, splitID string
	if sess != nil {
		sessID = sess.ID
		s.rememberSession(sessID)
		splitID = paneID
		if splitID == "" {
			splitID = sess.Focus
		}
		if splitID == "" {
			splitID = st.FocusedPane
		}
	}
	return host.OpenPane(ctx, hylaplugin.UIOpenPaneParams{
		Session:       sessID,
		Split:         splitID,
		Plugin:        pluginID,
		View:          paneSlotID,
		Title:         localizedMusicTitle(loc),
		Direction:     "right",
		FocusExisting: true,
	})
}

func (s *musicService) rememberSession(id string) {
	if strings.TrimSpace(id) == "" {
		return
	}
	s.mu.Lock()
	s.lastSessionID = id
	s.mu.Unlock()
}

func newPlugin() *hylaplugin.Plugin {
	svc := newMusicService()
	return &hylaplugin.Plugin{
		Name:          pluginID,
		Version:       pluginVersion,
		Capabilities:  []string{"ui.webview", "ui.slot", "actions"},
		Subscriptions: []string{"settings.changed", "locale.changed", "session.status"},
		OnInitialize: func(ctx context.Context, host *hylaplugin.Host, p hylaplugin.InitializeParams) error {
			return svc.initRuntime(ctx, host, p.DataDir, p.Locale, p.Settings)
		},
		OnAction:     svc.handleAction,
		OnUIRender:   svc.handleUIRender,
		OnUIEvent:    svc.handleUIEvent,
		OnWebViewRPC: svc.handleWebRPC,
		OnNotify:     svc.handleNotify,
		OnShutdown: func(context.Context) {
			svc.shutdown()
		},
	}
}

func main() {
	if err := hylaplugin.Run(newPlugin()); err != nil {
		log.Fatal(err)
	}
}
