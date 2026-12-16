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
	go s.maybeAutoFetchLyrics(tr)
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
	go func() {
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

func (s *musicService) handleAction(ctx context.Context, host *hylaplugin.Host, p hylaplugin.ActionInvokeParams) (hylaplugin.ActionInvokeResult, error) {
	_, _, eng, err := s.ensureReady()
	if err != nil {
		return hylaplugin.ActionInvokeResult{}, err
	}
	switch p.ActionID {
	case "", "open", pluginID + ".open":
		if err := s.openMusicPane(ctx, host, p.SessionID, p.PaneID, p.Locale); err != nil {
			return hylaplugin.ActionInvokeResult{}, err
		}
		return hylaplugin.ActionInvokeResult{OK: true}, nil
	case "toggle_play", pluginID + ".toggle_play":
		eng.TogglePlay()
		return hylaplugin.ActionInvokeResult{OK: true}, nil
	case "next", pluginID + ".next":
		eng.Next()
		return hylaplugin.ActionInvokeResult{OK: true}, nil
	case "prev", pluginID + ".prev":
		eng.Prev()
		return hylaplugin.ActionInvokeResult{OK: true}, nil
	default:
		return hylaplugin.ActionInvokeResult{}, hylaplugin.NewError(hylaplugin.ErrCodeMethodNotFound, "unknown action: "+p.ActionID)
	}
}

func (s *musicService) handleUIRender(_ context.Context, _ *hylaplugin.Host, p hylaplugin.UIRenderParams) (hylaplugin.UIRenderResult, error) {
	if p.SlotID != miniSlotID {
		return hylaplugin.UIRenderResult{}, nil
	}
	_, _, eng, err := s.ensureReady()
	if err != nil {
		return hylaplugin.UIRenderResult{}, nil
	}
	st := eng.State()
	if st.Track == nil {
		return hylaplugin.UIRenderResult{Root: nil}, nil
	}

	loc := s.resolveLocale(p.Locale)
	sub := st.ActiveLyricText
	subTone := "accent"
	if strings.TrimSpace(sub) == "" {
		subTone = "muted"
		if st.Track.Album != "" {
			sub = st.Track.Artist + " · " + st.Track.Album
		} else {
			sub = st.Track.Artist
		}
	}

	var pct float64
	if st.DurationMS > 0 {
		pct = min(max(float64(st.PositionMS)/float64(st.DurationMS), 0), 1)
	}
	timeStr := formatTimeMS(st.PositionMS) + " / " + formatTimeMS(st.DurationMS)
	playGlyph := "▶"
	if st.Playing {
		playGlyph = "⏸"
	}

	openTip, prevTip, playTip, nextTip, stopTip := miniTooltips(loc)

	root := hylaplugin.Column([]*hylaplugin.UINode{
		hylaplugin.Row([]*hylaplugin.UINode{
			hylaplugin.Text("♪ "+st.Track.Title,
				hylaplugin.WithStyle(hylaplugin.UIStyle{FontSize: 12.5, FontWeight: 600, Flex: 1, MinWidth: 0}),
				hylaplugin.WithProp("singleLine", true),
				hylaplugin.WithProp("ellipsis", "…"),
			),
			hylaplugin.Button("open", "↗", "ghost",
				hylaplugin.WithProp("tooltip", openTip),
			),
			hylaplugin.Button("stop", "×", "ghost",
				hylaplugin.WithProp("tooltip", stopTip),
			),
		}, hylaplugin.WithStyle(hylaplugin.UIStyle{Align: "center", Gap: 4})),
		hylaplugin.Text(sub,
			hylaplugin.WithStyle(hylaplugin.UIStyle{FontSize: 11.5}),
			hylaplugin.WithProp("tone", subTone),
			hylaplugin.WithProp("singleLine", true),
			hylaplugin.WithProp("ellipsis", "…"),
		),
		hylaplugin.Progress(pct, "accent",
			hylaplugin.WithStyle(hylaplugin.UIStyle{Height: 4}),
		),
		hylaplugin.Row([]*hylaplugin.UINode{
			hylaplugin.Text(timeStr,
				hylaplugin.WithStyle(hylaplugin.UIStyle{FontSize: 11, Monospace: true, Tabular: true, Flex: 1}),
				hylaplugin.WithProp("tone", "faint"),
				hylaplugin.WithProp("singleLine", true),
			),
			hylaplugin.Button("prev", "⏮", "ghost",
				hylaplugin.WithProp("tooltip", prevTip),
			),
			hylaplugin.Button("toggle", playGlyph, "ghost",
				hylaplugin.WithProp("tooltip", playTip),
			),
			hylaplugin.Button("next", "⏭", "ghost",
				hylaplugin.WithProp("tooltip", nextTip),
			),
		}, hylaplugin.WithStyle(hylaplugin.UIStyle{Align: "center", Gap: 2})),
	}, hylaplugin.WithStyle(hylaplugin.UIStyle{Gap: 5, Align: "stretch"}))

	refreshMS := 0
	if st.Playing {
		refreshMS = 1000
	}
	return hylaplugin.UIRenderResult{
		Title:     localizedMusicTitle(loc),
		Root:      root,
		RefreshMS: refreshMS,
	}, nil
}

func miniTooltips(loc string) (openTip, prevTip, playTip, nextTip, stopTip string) {
	switch pluginkit.NormalizeLocale(loc) {
	case "zh-Hans":
		return "打开音乐窗格", "上一首", "播放 / 暂停", "下一首", "停止并收起"
	case "ja":
		return "ミュージックペインを開く", "前の曲", "再生 / 一時停止", "次の曲", "停止して閉じる"
	default:
		return "Open Music Pane", "Previous", "Play / Pause", "Next", "Stop"
	}
}

func formatTimeMS(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	total := int(ms / 1000)
	m := total / 60
	sec := total % 60
	return fmt.Sprintf("%02d:%02d", m, sec)
}

func (s *musicService) handleUIEvent(ctx context.Context, host *hylaplugin.Host, p hylaplugin.UIEventParams) (hylaplugin.UIEventResult, error) {
	_, _, eng, err := s.ensureReady()
	if err != nil {
		return hylaplugin.UIEventResult{}, err
	}
	switch p.ComponentID {
	case "prev":
		eng.Prev()
	case "toggle":
		eng.TogglePlay()
	case "next":
		eng.Next()
	case "stop":
		eng.Stop()
	case "open":
		s.mu.RLock()
		sid := s.lastSessionID
		s.mu.RUnlock()
		if p.SessionID != "" {
			sid = p.SessionID
		}
		_ = s.openMusicPane(ctx, host, sid, p.PaneID, "")
		return hylaplugin.UIEventResult{Handled: true}, nil
	default:
		return hylaplugin.UIEventResult{Handled: false}, nil
	}
	res, rerr := s.handleUIRender(ctx, host, hylaplugin.UIRenderParams{SlotID: p.SlotID})
	if rerr != nil {
		return hylaplugin.UIEventResult{Handled: true, Invalidate: true}, nil
	}
	return hylaplugin.UIEventResult{
		Handled:    true,
		Root:       res.Root,
		Invalidate: true,
	}, nil
}

func (s *musicService) handleWebRPC(ctx context.Context, host *hylaplugin.Host, p hylaplugin.WebViewRPCParams) (hylaplugin.WebViewRPCResult, error) {
	if p.SessionID != "" {
		s.rememberSession(p.SessionID)
	}
	st, cs, eng, err := s.ensureReady()
	if err != nil {
		return hylaplugin.WebViewRPCResult{}, err
	}
	var coverFn func(string) string
	if cs != nil {
		coverFn = cs.URLFor
	}

	var data any
	switch p.Method {
	case "state.get":
		data = map[string]any{
			"player":  eng.State(),
			"library": s.libraryPayload(st, cs),
			"locale":  s.resolveLocale(p.Locale),
		}

	case "library.get":
		data = s.libraryPayload(st, cs)

	case "library.addFolder":
		var req struct {
			Path string `json:"path"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if _, err := st.AddFolder(req.Path); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		s.scanLibrarySync()
		data = s.libraryPayload(st, cs)

	case "library.removeFolder":
		var req struct {
			Path string `json:"path"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if _, err := st.RemoveFolder(req.Path); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		data = s.libraryPayload(st, cs)

	case "library.rescan":
		s.scanLibrarySync()
		data = s.libraryPayload(st, cs)

	case "library.addUrl":
		var req struct {
			URL    string `json:"url"`
			Title  string `json:"title"`
			Artist string `json:"artist"`
			Album  string `json:"album"`
			Lyrics string `json:"lyrics"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if strings.TrimSpace(req.URL) == "" {
			return hylaplugin.WebViewRPCResult{}, fmt.Errorf("url is required")
		}
		tr := BuildURLTrack(strings.TrimSpace(req.URL), req.Title, req.Artist, req.Album)
		if strings.TrimSpace(req.Lyrics) != "" {
			tr.Lyrics = req.Lyrics
		}
		if _, err := st.AddTracks([]Track{tr}); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		data = s.libraryPayload(st, cs)

	case "library.importM3U":
		var req struct {
			Path         string `json:"path"`
			Content      string `json:"content"`
			PlaylistName string `json:"playlistName"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		raw := req.Content
		baseDir := ""
		plName := strings.TrimSpace(req.PlaylistName)
		if strings.TrimSpace(raw) == "" && strings.TrimSpace(req.Path) != "" {
			pPath := strings.TrimSpace(req.Path)
			if strings.HasPrefix(pPath, "~/") {
				if home, herr := os.UserHomeDir(); herr == nil {
					pPath = filepath.Join(home, strings.TrimPrefix(pPath, "~/"))
				}
			}
			b, rerr := os.ReadFile(pPath)
			if rerr != nil {
				return hylaplugin.WebViewRPCResult{}, rerr
			}
			raw = string(b)
			baseDir = filepath.Dir(pPath)
			if plName == "" {
				plName = strings.TrimSuffix(filepath.Base(pPath), filepath.Ext(pPath))
			}
		}
		entries := ParseM3U(raw, baseDir)
		if len(entries) == 0 {
			return hylaplugin.WebViewRPCResult{}, fmt.Errorf("no playable entries found in M3U")
		}
		var imported []Track
		var ids []string
		now := time.Now().UnixMilli()
		for _, ent := range entries {
			var tr Track
			if strings.HasPrefix(strings.ToLower(ent.Target), "http://") || strings.HasPrefix(strings.ToLower(ent.Target), "https://") {
				tr = BuildURLTrack(ent.Target, ent.Title, "", plName)
				if ent.DurationMS > 0 {
					tr.DurationMS = ent.DurationMS
				}
			} else {
				tr = ReadTrackFile(ent.Target, st.CoversDir(), now)
				if ent.Title != "" && tr.Title == strings.TrimSuffix(filepath.Base(ent.Target), filepath.Ext(ent.Target)) {
					tr.Title = ent.Title
				}
			}
			imported = append(imported, tr)
			ids = append(ids, tr.ID)
		}
		if _, err := st.AddTracks(imported); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		if plName == "" {
			plName = "Imported Playlist"
		}
		if _, err := st.CreatePlaylist(plName, ids); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		data = s.libraryPayload(st, cs)

	case "library.removeTrack":
		var req struct {
			TrackID string `json:"trackId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if err := st.RemoveTrack(req.TrackID); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		eng.RemoveFromQueue(req.TrackID)
		data = s.libraryPayload(st, cs)

	case "player.playTrack":
		var req struct {
			TrackID  string   `json:"trackId"`
			QueueIDs []string `json:"queueIds"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		_, allTracks, _, _, _, _, _ := st.Snapshot(coverFn)
		var q []Track
		if len(req.QueueIDs) > 0 {
			byID := make(map[string]Track, len(allTracks))
			for _, tr := range allTracks {
				byID[tr.ID] = tr
			}
			for _, id := range req.QueueIDs {
				if tr, ok := byID[id]; ok {
					q = append(q, tr)
				}
			}
		} else {
			q = allTracks
		}
		if len(q) == 0 {
			if tr, ok := st.TrackByID(req.TrackID, coverFn); ok {
				q = []Track{tr}
			}
		}
		if len(q) > 0 {
			eng.PlayQueue(q, req.TrackID)
		}
		data = eng.State()

	case "player.playAlbum":
		var req struct {
			AlbumID      string `json:"albumId"`
			StartTrackID string `json:"startTrackId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		_, allTracks, _, _, _, _, _ := st.Snapshot(coverFn)
		albums := BuildAlbums(allTracks)
		byID := make(map[string]Track, len(allTracks))
		for _, tr := range allTracks {
			byID[tr.ID] = tr
		}
		for _, al := range albums {
			if al.ID == req.AlbumID {
				var q []Track
				for _, tid := range al.TrackIDs {
					if tr, ok := byID[tid]; ok {
						q = append(q, tr)
					}
				}
				if len(q) > 0 {
					eng.PlayQueue(q, req.StartTrackID)
				}
				break
			}
		}
		data = eng.State()

	case "player.playPlaylist":
		var req struct {
			PlaylistID   string `json:"playlistId"`
			StartTrackID string `json:"startTrackId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		_, allTracks, playlists, _, _, _, _ := st.Snapshot(coverFn)
		var q []Track
		if req.PlaylistID == "__favorites__" {
			for _, tr := range allTracks {
				if tr.Favorite {
					q = append(q, tr)
				}
			}
		} else {
			byID := make(map[string]Track, len(allTracks))
			for _, tr := range allTracks {
				byID[tr.ID] = tr
			}
			for _, pl := range playlists {
				if pl.ID == req.PlaylistID {
					for _, tid := range pl.TrackIDs {
						if tr, ok := byID[tid]; ok {
							q = append(q, tr)
						}
					}
					break
				}
			}
		}
		if len(q) > 0 {
			eng.PlayQueue(q, req.StartTrackID)
		}
		data = eng.State()

	case "player.togglePlay":
		eng.TogglePlay()
		data = eng.State()

	case "player.next":
		eng.Next()
		data = eng.State()

	case "player.prev":
		eng.Prev()
		data = eng.State()

	case "player.seek":
		var req struct {
			PositionMS int64 `json:"positionMs"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		eng.SeekMS(req.PositionMS)
		data = eng.State()

	case "player.setVolume":
		var req struct {
			Volume float64 `json:"volume"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		eng.SetVolume(req.Volume)
		data = eng.State()

	case "player.toggleMute":
		eng.ToggleMute()
		data = eng.State()

	case "player.toggleShuffle":
		eng.ToggleShuffle()
		data = eng.State()

	case "player.cycleRepeat":
		eng.CycleRepeat()
		data = eng.State()

	case "player.stop":
		eng.Stop()
		data = eng.State()

	case "player.queueAdd":
		var req struct {
			TrackID string `json:"trackId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if tr, ok := st.TrackByID(req.TrackID, coverFn); ok {
			eng.AddToQueue(tr)
		}
		data = eng.State()

	case "player.queueRemove":
		var req struct {
			TrackID string `json:"trackId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		eng.RemoveFromQueue(req.TrackID)
		data = eng.State()

	case "player.queueClear":
		eng.ClearQueue()
		data = eng.State()

	case "playlist.create":
		var req struct {
			Name     string   `json:"name"`
			TrackIDs []string `json:"trackIds"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if _, err := st.CreatePlaylist(req.Name, req.TrackIDs); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		data = s.libraryPayload(st, cs)

	case "playlist.rename":
		var req struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if err := st.RenamePlaylist(req.ID, req.Name); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		data = s.libraryPayload(st, cs)

	case "playlist.delete":
		var req struct {
			ID string `json:"id"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if err := st.DeletePlaylist(req.ID); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		data = s.libraryPayload(st, cs)

	case "playlist.addTrack":
		var req struct {
			PlaylistID string `json:"playlistId"`
			TrackID    string `json:"trackId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if err := st.AddTrackToPlaylist(req.PlaylistID, req.TrackID); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		data = s.libraryPayload(st, cs)

	case "playlist.removeTrack":
		var req struct {
			PlaylistID string `json:"playlistId"`
			TrackID    string `json:"trackId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if err := st.RemoveTrackFromPlaylist(req.PlaylistID, req.TrackID); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		data = s.libraryPayload(st, cs)

	case "favorite.toggle":
		var req struct {
			TrackID string `json:"trackId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if _, err := st.ToggleFavorite(req.TrackID); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		if updated, ok := st.TrackByID(req.TrackID, coverFn); ok {
			eng.UpdateTrackMetadata(updated)
		}
		data = map[string]any{
			"library": s.libraryPayload(st, cs),
			"player":  eng.State(),
		}

	case "lyrics.save":
		var req struct {
			TrackID string `json:"trackId"`
			Lyrics  string `json:"lyrics"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if err := st.SaveLyrics(req.TrackID, req.Lyrics); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		s.lyricsMu.Lock()
		if strings.TrimSpace(req.Lyrics) == "" {
			s.lyricsMissed[req.TrackID] = true
		} else {
			delete(s.lyricsMissed, req.TrackID)
		}
		s.lyricsMu.Unlock()
		if updated, ok := st.TrackByID(req.TrackID, coverFn); ok {
			eng.UpdateTrackMetadata(updated)
		}
		data = map[string]any{
			"library": s.libraryPayload(st, cs),
			"player":  eng.State(),
		}

	case "lyrics.fetch":
		var req struct {
			TrackID string `json:"trackId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		tr, ok := st.TrackByID(req.TrackID, coverFn)
		if !ok {
			if cur := eng.State().Track; cur != nil && (req.TrackID == "" || cur.ID == req.TrackID) {
				tr = *cur
				ok = true
			}
		} else if cur := eng.State().Track; cur != nil && cur.ID == tr.ID && tr.DurationMS == 0 && cur.DurationMS > 0 {
			tr.DurationMS = cur.DurationMS
		}
		if !ok {
			return hylaplugin.WebViewRPCResult{}, fmt.Errorf("track %q not found", req.TrackID)
		}
		s.lyricsMu.Lock()
		delete(s.lyricsMissed, tr.ID)
		s.lyricsMu.Unlock()
		s.beginLyricsSearch(eng, tr.ID)
		defer s.endLyricsSearch(eng, tr.ID)

		fetchCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		res, savedPath, ferr := s.fetchAndSaveLyrics(fetchCtx, tr)
		if ferr != nil {
			if errors.Is(ferr, ErrLyricsNotFound) {
				data = map[string]any{
					"found":   false,
					"library": s.libraryPayload(st, cs),
					"player":  eng.State(),
				}
				break
			}
			return hylaplugin.WebViewRPCResult{}, ferr
		}
		data = map[string]any{
			"found":     true,
			"source":    res.Source,
			"savedPath": savedPath,
			"library":   s.libraryPayload(st, cs),
			"player":    eng.State(),
		}

	default:
		return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeMethodNotFound, "unknown method: "+p.Method)
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return hylaplugin.WebViewRPCResult{}, err
	}
	return hylaplugin.WebViewRPCResult{Data: raw}, nil
}

func (s *musicService) handleNotify(ctx context.Context, host *hylaplugin.Host, p hylaplugin.EventNotifyParams) {
	switch p.Topic {
	case "settings.changed":
		s.reloadSettings(ctx)
	case "locale.changed":
		var d struct {
			Locale string `json:"locale"`
		}
		if json.Unmarshal(p.Data, &d) == nil && d.Locale != "" {
			s.setLocale(d.Locale)
			if host != nil {
				_ = host.InvalidateUI(ctx, miniSlotID)
			}
		}
	case "session.status":
		var d struct {
			Previous string `json:"previous"`
			Status   string `json:"status"`
		}
		if json.Unmarshal(p.Data, &d) != nil {
			return
		}
		s.mu.RLock()
		autoPause := s.autoPauseOnAgent
		eng := s.engine
		s.mu.RUnlock()
		if !autoPause || eng == nil {
			return
		}
		if d.Previous == "working" && slices.Contains([]string{"idle", "waiting", "attention"}, d.Status) {
			eng.Pause()
		}
	}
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
