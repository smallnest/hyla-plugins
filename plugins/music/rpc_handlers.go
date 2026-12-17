package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/smallnest/hyla-plugins/internal/pluginkit"
	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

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
