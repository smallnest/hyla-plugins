package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

const (
	pluginID = "hyla.hongguo"
	slotID   = "hongguo"
)

type pluginSettings struct {
	AutoPauseOnAgent    bool    `json:"autoPauseOnAgent"`
	PreferredDefinition string  `json:"preferredDefinition"`
	DefaultRate         float64 `json:"defaultRate"`
}

type hongguoPluginService struct {
	mu           sync.RWMutex
	host         *hylaplugin.Host
	svc          *Service
	media        *MediaServer
	locale       string
	settings     pluginSettings
	workingPanes map[string]bool
	hasFFmpeg    bool
}

func newHongguoPluginService() *hongguoPluginService {
	return &hongguoPluginService{
		locale: "en",
		settings: pluginSettings{
			AutoPauseOnAgent:    true,
			PreferredDefinition: "auto",
			DefaultRate:         1.0,
		},
		workingPanes: make(map[string]bool),
	}
}

func (s *hongguoPluginService) initRuntime(ctx context.Context, host *hylaplugin.Host, dataDir, locale string, rawSettings map[string]any) error {
	if strings.TrimSpace(locale) != "" {
		s.locale = normalizeLocale(locale)
	}
	if strings.TrimSpace(dataDir) == "" {
		dir, err := os.MkdirTemp("", "hyla-hongguo-data-*")
		if err != nil {
			return err
		}
		dataDir = dir
	}
	migrateLegacyDir(dataDir)

	svc := NewService(dataDir)
	ms, err := NewMediaServer(filepath.Join(dataDir, "covers"))
	if err != nil {
		return err
	}
	_, ffErr := FindFFmpeg()

	s.mu.Lock()
	if s.media != nil {
		s.media.Close()
	}
	s.host = host
	s.svc = svc
	s.media = ms
	s.hasFFmpeg = ffErr == nil
	s.mu.Unlock()

	if len(rawSettings) > 0 {
		s.applySettingsMap(rawSettings)
	}
	return nil
}

func (s *hongguoPluginService) ensureRuntime() (*Service, *MediaServer, error) {
	s.mu.RLock()
	svc := s.svc
	ms := s.media
	h := s.host
	loc := s.locale
	s.mu.RUnlock()
	if svc != nil && ms != nil {
		return svc, ms, nil
	}
	if err := s.initRuntime(context.Background(), h, "", loc, nil); err != nil {
		return nil, nil, err
	}
	s.mu.RLock()
	svc = s.svc
	ms = s.media
	s.mu.RUnlock()
	return svc, ms, nil
}

func (s *hongguoPluginService) shutdown() {
	s.mu.Lock()
	ms := s.media
	s.media = nil
	s.mu.Unlock()
	if ms != nil {
		ms.Close()
	}
}

func (s *hongguoPluginService) applySettingsMap(raw map[string]any) {
	svc, _, err := s.ensureRuntime()
	if err != nil {
		return
	}
	s.mu.Lock()
	cfg := s.settings
	if v, ok := raw["auto_pause_on_agent"].(bool); ok {
		cfg.AutoPauseOnAgent = v
		prefs := svc.Prefs()
		if prefs.AutoPause != v {
			prefs.AutoPause = v
			svc.SavePrefs(prefs)
		}
	}
	if v, ok := raw["preferred_definition"].(string); ok && strings.TrimSpace(v) != "" {
		cfg.PreferredDefinition = strings.TrimSpace(v)
	}
	if v, ok := raw["default_rate"]; ok {
		switch tv := v.(type) {
		case string:
			if r, perr := strconv.ParseFloat(strings.TrimSpace(tv), 64); perr == nil && r > 0 {
				cfg.DefaultRate = r
			}
		case float64:
			if tv > 0 {
				cfg.DefaultRate = tv
			}
		}
	}
	s.settings = cfg
	s.mu.Unlock()
}

func (s *hongguoPluginService) handleAction(ctx context.Context, host *hylaplugin.Host, p hylaplugin.ActionInvokeParams) (hylaplugin.ActionInvokeResult, error) {
	stRes, err := host.GetState(ctx)
	if err != nil {
		return hylaplugin.ActionInvokeResult{}, err
	}
	var sessID, splitID string
	if sess := findSession(stRes, p.SessionID, p.PaneID); sess != nil {
		sessID = sess.ID
		splitID = p.PaneID
		if splitID == "" {
			splitID = sess.Focus
		}
		if splitID == "" {
			splitID = stRes.FocusedPane
		}
	}
	s.mu.RLock()
	loc := s.locale
	s.mu.RUnlock()
	if err := host.OpenPane(ctx, hylaplugin.UIOpenPaneParams{
		Session:       sessID,
		Split:         splitID,
		Plugin:        pluginID,
		View:          slotID,
		Title:         localizedTitle(loc),
		Direction:     "right",
		FocusExisting: true,
	}); err != nil {
		return hylaplugin.ActionInvokeResult{}, err
	}
	return hylaplugin.ActionInvokeResult{OK: true}, nil
}

func (s *hongguoPluginService) rewriteDramas(ms *MediaServer, items []Drama) []Drama {
	out := make([]Drama, len(items))
	for i, d := range items {
		out[i] = d
		if d.CoverURL != "" {
			if proxied := ms.RegisterCover(d.CoverURL); proxied != "" {
				out[i].CoverURL = proxied
			}
		}
	}
	return out
}

func (s *hongguoPluginService) rewriteHistory(ms *MediaServer, items []HistoryEntry) []HistoryEntry {
	out := make([]HistoryEntry, len(items))
	for i, h := range items {
		out[i] = h
		if h.CoverURL != "" {
			if proxied := ms.RegisterCover(h.CoverURL); proxied != "" {
				out[i].CoverURL = proxied
			}
		}
	}
	return out
}

type rpcErrPayload struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	CanReset bool   `json:"canReset"`
}

func makeErrPayload(err error) *rpcErrPayload {
	code, msg, canReset := ClassifyError(err)
	return &rpcErrPayload{Code: code, Message: msg, CanReset: canReset}
}

func (s *hongguoPluginService) handleWebRPC(ctx context.Context, host *hylaplugin.Host, p hylaplugin.WebViewRPCParams) (hylaplugin.WebViewRPCResult, error) {
	if host != nil {
		s.mu.Lock()
		if s.host == nil {
			s.host = host
		}
		s.mu.Unlock()
	}
	svc, ms, err := s.ensureRuntime()
	if err != nil {
		return hylaplugin.WebViewRPCResult{}, err
	}

	s.mu.RLock()
	loc := s.locale
	cfg := s.settings
	hasFF := s.hasFFmpeg
	s.mu.RUnlock()
	if strings.TrimSpace(p.Locale) != "" {
		loc = normalizeLocale(p.Locale)
		s.mu.Lock()
		s.locale = loc
		s.mu.Unlock()
	}

	var payload any
	switch p.Method {
	case "hongguo.bootstrap":
		payload = map[string]any{
			"locale":    loc,
			"prefs":     svc.Prefs(),
			"settings":  cfg,
			"history":   s.rewriteHistory(ms, svc.History()),
			"hasFfmpeg": hasFF,
		}

	case "hongguo.catalog":
		var req struct {
			Channel string   `json:"channel"`
			Cursor  string   `json:"cursor"`
			Seen    []string `json:"seen"`
			Force   bool     `json:"force"`
		}
		if len(p.Params) > 0 {
			_ = json.Unmarshal(p.Params, &req)
		}
		seenMap := make(map[string]struct{}, len(req.Seen))
		for _, id := range req.Seen {
			if id != "" {
				seenMap[id] = struct{}{}
			}
		}
		page, cerr := svc.Catalog(ctx, req.Channel, req.Cursor, seenMap, req.Force)
		if cerr != nil {
			payload = map[string]any{"error": makeErrPayload(cerr)}
			break
		}
		payload = map[string]any{
			"items":   s.rewriteDramas(ms, page.Items),
			"cursor":  page.Cursor,
			"hasMore": page.HasMore,
		}

	case "hongguo.search":
		var req struct {
			Query  string `json:"query"`
			Cursor string `json:"cursor"`
		}
		if err := json.Unmarshal(p.Params, &req); err != nil {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeInvalidParams, err.Error())
		}
		res, serr := svc.Search(ctx, req.Query, req.Cursor)
		if serr != nil {
			payload = map[string]any{"error": makeErrPayload(serr)}
			break
		}
		payload = map[string]any{
			"items":   s.rewriteDramas(ms, res.Items),
			"cursor":  res.Cursor,
			"hasMore": res.HasMore,
		}

	case "hongguo.series":
		var req struct {
			SeriesID string `json:"seriesId"`
		}
		if err := json.Unmarshal(p.Params, &req); err != nil || strings.TrimSpace(req.SeriesID) == "" {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeInvalidParams, "seriesId is required")
		}
		detail, serr := svc.Series(ctx, req.SeriesID)
		if serr != nil {
			payload = map[string]any{"error": makeErrPayload(serr)}
			break
		}
		if detail.Series.CoverURL != "" {
			if proxied := ms.RegisterCover(detail.Series.CoverURL); proxied != "" {
				detail.Series.CoverURL = proxied
			}
		}
		saved, _ := svc.HistoryOf(req.SeriesID)
		payload = map[string]any{
			"series":   detail.Series,
			"episodes": detail.Episodes,
			"saved":    saved,
		}

	case "hongguo.resolvePlay":
		var req struct {
			EpisodeID    string `json:"episodeId"`
			PreferredDef string `json:"preferredDef"`
		}
		if err := json.Unmarshal(p.Params, &req); err != nil || strings.TrimSpace(req.EpisodeID) == "" {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeInvalidParams, "episodeId is required")
		}
		prefDef := req.PreferredDef
		if prefDef == "" {
			prefDef = cfg.PreferredDefinition
		}
		mediaRes, perr := svc.ResolvePlay(ctx, req.EpisodeID, prefDef, func(stage string) {
			if host != nil {
				sctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				_ = host.WebViewEmit(sctx, slotID, "hongguo.playStage", map[string]any{
					"episodeId": req.EpisodeID,
					"stage":     stage,
				})
				cancel()
			}
		})
		if perr != nil {
			payload = map[string]any{"error": makeErrPayload(perr)}
			break
		}
		var playURL string
		if mediaRes.LocalPath != "" {
			playURL = ms.RegisterVideoFile(mediaRes.LocalPath)
		} else if mediaRes.StreamURL != "" {
			playURL = ms.RegisterVideoURL(mediaRes.StreamURL)
		}
		payload = map[string]any{
			"episodeId":   mediaRes.EpisodeID,
			"playUrl":     playURL,
			"definition":  mediaRes.Definition,
			"definitions": mediaRes.Definitions,
			"durationSec": mediaRes.DurationSec,
			"protected":   mediaRes.Protected,
		}

	case "hongguo.prefetch":
		var req struct {
			EpisodeID    string `json:"episodeId"`
			PreferredDef string `json:"preferredDef"`
		}
		if json.Unmarshal(p.Params, &req) == nil && strings.TrimSpace(req.EpisodeID) != "" {
			def := req.PreferredDef
			if def == "" {
				def = cfg.PreferredDefinition
			}
			go func(epID, pDef string) {
				pctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
				defer cancel()
				svc.Prefetch(pctx, epID, pDef)
			}(req.EpisodeID, def)
		}
		payload = map[string]any{"ok": true}

	case "hongguo.saveProgress":
		var entry HistoryEntry
		if err := json.Unmarshal(p.Params, &entry); err != nil {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeInvalidParams, err.Error())
		}
		// Never persist ephemeral loopback cover URLs.
		if strings.Contains(entry.CoverURL, "127.0.0.1:") {
			if prev, ok := svc.HistoryOf(entry.SeriesID); ok {
				entry.CoverURL = prev.CoverURL
			} else {
				entry.CoverURL = ""
			}
		}
		svc.SaveProgress(entry)
		payload = map[string]any{
			"history": s.rewriteHistory(ms, svc.History()),
		}

	case "hongguo.removeHistory":
		var req struct {
			SeriesID string `json:"seriesId"`
		}
		if err := json.Unmarshal(p.Params, &req); err != nil {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeInvalidParams, err.Error())
		}
		svc.RemoveHistory(req.SeriesID)
		payload = map[string]any{
			"history": s.rewriteHistory(ms, svc.History()),
		}

	case "hongguo.clearHistory":
		svc.ClearHistory()
		payload = map[string]any{
			"history": []HistoryEntry{},
		}

	case "hongguo.savePrefs":
		var req Prefs
		if err := json.Unmarshal(p.Params, &req); err != nil {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeInvalidParams, err.Error())
		}
		svc.SavePrefs(req)
		payload = map[string]any{
			"prefs": svc.Prefs(),
		}

	case "hongguo.resetDevice":
		if rerr := svc.ResetDevice(ctx); rerr != nil {
			payload = map[string]any{"error": makeErrPayload(rerr)}
			break
		}
		payload = map[string]any{"ok": true}

	case "hongguo.pictureInPicture":
		if host == nil {
			return hylaplugin.WebViewRPCResult{}, fmt.Errorf("picture in picture needs the window")
		}
		targetSlot := p.SlotID
		if targetSlot == "" {
			targetSlot = slotID
		}
		if err := host.WebViewPictureInPicture(ctx, targetSlot); err != nil {
			return hylaplugin.WebViewRPCResult{}, err
		}
		payload = map[string]any{"ok": true}

	default:
		return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeMethodNotFound, "unknown method: "+p.Method)
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return hylaplugin.WebViewRPCResult{}, err
	}
	return hylaplugin.WebViewRPCResult{Data: raw}, nil
}

func (s *hongguoPluginService) handleNotify(ctx context.Context, host *hylaplugin.Host, ev hylaplugin.EventNotifyParams) {
	switch ev.Topic {
	case "locale.changed":
		var data struct {
			Locale string `json:"locale"`
		}
		if json.Unmarshal(ev.Data, &data) == nil && strings.TrimSpace(data.Locale) != "" {
			loc := normalizeLocale(data.Locale)
			s.mu.Lock()
			s.locale = loc
			h := s.host
			s.mu.Unlock()
			if h != nil {
				_ = h.WebViewEmit(ctx, slotID, "hongguo.localeChanged", map[string]any{"locale": loc})
			}
		}

	case "settings.changed":
		var raw map[string]any
		if json.Unmarshal(ev.Data, &raw) == nil && len(raw) > 0 {
			s.applySettingsMap(raw)
		} else if host != nil {
			if cfg, err := host.GetSettings(ctx, false); err == nil && cfg != nil {
				s.applySettingsMap(cfg.Settings)
			}
		}
		s.mu.RLock()
		cfg := s.settings
		svc := s.svc
		h := s.host
		s.mu.RUnlock()
		if h != nil && svc != nil {
			_ = h.WebViewEmit(ctx, slotID, "hongguo.settingsChanged", map[string]any{
				"prefs":    svc.Prefs(),
				"settings": cfg,
			})
		}

	case "pane.status":
		var data struct {
			SessionID string `json:"sessionId"`
			PaneID    string `json:"paneId"`
			Status    string `json:"status"`
			Agent     string `json:"agent"`
		}
		if json.Unmarshal(ev.Data, &data) != nil || data.PaneID == "" {
			return
		}
		if s.shouldAutoPause(data.PaneID, data.Status) {
			s.emitAgentPaused(data.SessionID, data.PaneID, data.Agent, data.Status)
		}
	}
}

func (s *hongguoPluginService) shouldAutoPause(paneID, status string) bool {
	isWorking := status == string(hylaplugin.StatusWorking)
	s.mu.Lock()
	wasWorking := s.workingPanes[paneID]
	if isWorking {
		s.workingPanes[paneID] = true
	} else {
		delete(s.workingPanes, paneID)
	}
	svc := s.svc
	s.mu.Unlock()

	autoPause := true
	if svc != nil {
		autoPause = svc.Prefs().AutoPause
	}
	return autoPause && wasWorking && !isWorking
}

func (s *hongguoPluginService) emitAgentPaused(sessionID, paneID, agent, status string) {
	s.mu.RLock()
	h := s.host
	s.mu.RUnlock()
	if h == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = h.WebViewEmit(ctx, slotID, "hongguo.agentPaused", map[string]any{
		"sessionId": sessionID,
		"paneId":    paneID,
		"agent":     agent,
		"status":    status,
	})
}

func findSession(res *hylaplugin.HostGetStateResult, sessionID, paneID string) *hylaplugin.Session {
	if res == nil || len(res.State.Sessions) == 0 {
		return nil
	}
	sessions := res.State.Sessions
	if sessionID != "" {
		for i := range sessions {
			if sessions[i].ID == sessionID {
				return &sessions[i]
			}
		}
	}
	if paneID != "" {
		for i := range sessions {
			for j := range sessions[i].Panes {
				if sessions[i].Panes[j].ID == paneID {
					return &sessions[i]
				}
			}
		}
	}
	if res.ActiveSession != "" {
		for i := range sessions {
			if sessions[i].ID == res.ActiveSession {
				return &sessions[i]
			}
		}
	}
	return &sessions[0]
}

func normalizeLocale(loc string) string {
	l := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(loc, "_", "-")))
	switch {
	case l == "zh-hans" || l == "zh-cn" || l == "zh-sg" || l == "zh" || strings.HasPrefix(l, "zh-hans"):
		return "zh-Hans"
	case l == "ja" || strings.HasPrefix(l, "ja-"):
		return "ja"
	default:
		return "en"
	}
}

func localizedTitle(loc string) string {
	switch normalizeLocale(loc) {
	case "zh-Hans":
		return "红果短剧"
	case "ja":
		return "紅果ショートドラマ"
	default:
		return "Hongguo Drama"
	}
}

func newPlugin() *hylaplugin.Plugin {
	svc := newHongguoPluginService()
	return &hylaplugin.Plugin{
		Name:          "Hongguo Drama",
		Version:       "1.0.0",
		Capabilities:  []string{"ui.webview"},
		Subscriptions: []string{"pane.status", "session.state", "locale.changed", "settings.changed"},
		OnInitialize: func(ctx context.Context, host *hylaplugin.Host, p hylaplugin.InitializeParams) error {
			return svc.initRuntime(ctx, host, p.DataDir, p.Locale, p.Settings)
		},
		OnAction:     svc.handleAction,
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
