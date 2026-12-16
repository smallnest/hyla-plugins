// External Hyla plugin displaying Magpie coding agent gateway usage, cost,
// tokens, and plan limits in the Info panel.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

// pluginVersion must equal the version in hyla-plugin.toml. The build script
// overrides it with -ldflags -X main.pluginVersion=<manifest version>.
var pluginVersion = "1.0.0"

const (
	pluginID              = "hyla.magpie"
	slotID                = "magpie"
	magpieOnlineCacheTTL  = 10 * time.Second
	magpieOfflineCacheTTL = 60 * time.Second
	magpieSettingsTTL     = 60 * time.Second
)

type magpieState struct {
	mu         sync.Mutex
	url        string
	locale     string
	urlChecked time.Time
	lastRead   time.Time
	lastSess   string
	usage      *Usage
	lastErr    string
	fetchFn    func(base, sess string) (*Usage, error)
	nowFn      func() time.Time
}

func newMagpieState(fetchFn func(base, sess string) (*Usage, error), nowFn func() time.Time) *magpieState {
	if fetchFn == nil {
		fetchFn = fetchMagpie
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	return &magpieState{
		fetchFn: fetchFn,
		nowFn:   nowFn,
	}
}

func (st *magpieState) languageOf(render string) string {
	if render != "" {
		return render
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.locale
}

func (st *magpieState) now() time.Time {
	if st.nowFn != nil {
		return st.nowFn()
	}
	return time.Now()
}

func (st *magpieState) refreshURL(ctx context.Context, host *hylaplugin.Host, force bool) {
	if host == nil {
		return
	}
	st.mu.Lock()
	due := force || st.urlChecked.IsZero() || st.now().Sub(st.urlChecked) >= magpieSettingsTTL
	st.mu.Unlock()
	if !due {
		return
	}
	cfg, err := host.GetSettings(ctx, false)
	st.mu.Lock()
	st.urlChecked = st.now()
	if err == nil && cfg != nil {
		if u, ok := cfg.Settings["url"].(string); ok {
			st.url = strings.TrimRight(strings.TrimSpace(u), "/")
		} else {
			st.url = ""
		}
	}
	st.mu.Unlock()
}

func (st *magpieState) fetch(sessionID string, force bool) (*Usage, string) {
	st.mu.Lock()
	now := st.now()
	base := st.url
	if base == "" {
		base = defaultMagpieURL()
	}
	if !force && !st.lastRead.IsZero() {
		age := now.Sub(st.lastRead)
		if st.usage == nil && st.lastErr != "" && age < magpieOfflineCacheTTL {
			u, errStr := st.usage, st.lastErr
			st.mu.Unlock()
			return u, errStr
		}
		if st.usage != nil && st.lastSess == sessionID && age < magpieOnlineCacheTTL {
			u, errStr := st.usage, st.lastErr
			st.mu.Unlock()
			return u, errStr
		}
	}
	fn := st.fetchFn
	st.mu.Unlock()

	u, err := fn(base, sessionID)
	st.mu.Lock()
	st.lastRead = st.now()
	st.lastSess = sessionID
	if err != nil {
		st.lastErr = err.Error()
		st.usage = nil
	} else {
		st.lastErr = ""
		st.usage = u
	}
	usage, errStr := st.usage, st.lastErr
	st.mu.Unlock()
	return usage, errStr
}

func newPlugin(st *magpieState) *hylaplugin.Plugin {
	if st == nil {
		st = newMagpieState(nil, nil)
	}
	return &hylaplugin.Plugin{
		Name:          "Magpie",
		Version:       pluginVersion,
		Capabilities:  []string{"ui.declarative"},
		Subscriptions: []string{"theme.changed", "settings.changed"},
		OnInitialize: func(ctx context.Context, host *hylaplugin.Host, p hylaplugin.InitializeParams) error {
			st.mu.Lock()
			st.locale = p.Locale
			if u, ok := p.Settings["url"].(string); ok {
				st.url = strings.TrimRight(strings.TrimSpace(u), "/")
			} else {
				st.url = ""
			}
			st.urlChecked = st.now()
			st.mu.Unlock()
			return nil
		},
		OnUIRender: func(ctx context.Context, host *hylaplugin.Host, p hylaplugin.UIRenderParams) (hylaplugin.UIRenderResult, error) {
			st.refreshURL(ctx, host, false)
			agentSessID := resolveAgentSessionID(ctx, host, p.SessionID, p.PaneID)
			u, errStr := st.fetch(agentSessID, false)
			return buildRenderResult(u, errStr, st.languageOf(p.Locale)), nil
		},
		OnUIEvent: func(ctx context.Context, host *hylaplugin.Host, p hylaplugin.UIEventParams) (hylaplugin.UIEventResult, error) {
			if p.ComponentID == "refresh" || p.EventType == "click" {
				st.refreshURL(ctx, host, true)
				agentSessID := resolveAgentSessionID(ctx, host, p.SessionID, p.PaneID)
				u, errStr := st.fetch(agentSessID, true)
				res := buildRenderResult(u, errStr, st.languageOf(p.Locale))
				return hylaplugin.UIEventResult{
					Handled:    true,
					Invalidate: true,
					Root:       res.Root,
				}, nil
			}
			return hylaplugin.UIEventResult{}, nil
		},
		OnAction: func(ctx context.Context, host *hylaplugin.Host, p hylaplugin.ActionInvokeParams) (hylaplugin.ActionInvokeResult, error) {
			st.mu.Lock()
			st.lastRead = time.Time{}
			st.urlChecked = time.Time{}
			st.mu.Unlock()
			if host != nil {
				_ = host.InvalidateUI(ctx, slotID)
			}
			return hylaplugin.ActionInvokeResult{OK: true}, nil
		},
		OnNotify: func(ctx context.Context, host *hylaplugin.Host, p hylaplugin.EventNotifyParams) {
			if p.Topic == "settings.changed" {
				st.mu.Lock()
				st.urlChecked = time.Time{}
				st.lastRead = time.Time{}
				st.mu.Unlock()
				if host != nil {
					_ = host.InvalidateUI(ctx, slotID)
				}
			}
		},
	}
}

func isOfflineError(errStr string) bool {
	return errStr == "" ||
		strings.Contains(errStr, "connection refused") ||
		strings.Contains(errStr, "magpie does not run at ")
}

func buildRenderResult(u *Usage, errStr, locale string) hylaplugin.UIRenderResult {
	words := messagesFor(locale)
	var children []*hylaplugin.UINode
	refreshMS := 15000
	if u == nil {
		refreshMS = 60000
		msg := words.Down
		if !isOfflineError(errStr) {
			msg = errStr
		}
		children = append(children, &hylaplugin.UINode{
			Type:  "text",
			Key:   "offline",
			Props: map[string]any{"text": msg, "tone": "muted", "wrap": true},
		})
	} else {
		children = append(children,
			kvRow("calls", words.Calls, fmt.Sprintf("%d", u.Today.Calls)),
			kvRow("cost", words.Cost, fmt.Sprintf("$%.4f", u.Today.Cost)),
			kvRow("tokens", words.Tokens, formatTokens(u.Today.Count())),
		)
		if u.Session > 0 {
			children = append(children, kvRow("session", words.Session, fmt.Sprintf("%d ($%.4f)", u.Session, u.SessionCost)))
		}
		if u.Latest.Status > 0 {
			children = append(children, kvRow("latest", words.Latest, fmt.Sprintf("%d · %dms", u.Latest.Status, u.Latest.Ms)))
		}
		for i, w := range u.Windows {
			if i >= 4 {
				break
			}
			children = append(children, &hylaplugin.UINode{
				Type:  "column",
				Key:   fmt.Sprintf("win-%d", i),
				Style: &hylaplugin.UIStyle{Gap: 3},
				Children: []*hylaplugin.UINode{
					kvRow(fmt.Sprintf("wlbl-%d", i), fmt.Sprintf("%s · %s", w.Provider, w.Name), fmt.Sprintf("%.0f%%", w.Left)),
					{
						Type:  "progress",
						Key:   fmt.Sprintf("wbar-%d", i),
						Props: map[string]any{"value": w.Left / 100.0},
					},
				},
			})
		}
	}
	children = append(children, &hylaplugin.UINode{
		Type:  "row",
		Key:   "actions",
		Style: &hylaplugin.UIStyle{Justify: "end"},
		Children: []*hylaplugin.UINode{
			{
				ID:      "refresh",
				Type:    "button",
				Key:     "refresh-btn",
				Props:   map[string]any{"label": words.Refresh, "variant": "ghost"},
				OnClick: "refresh",
			},
		},
	})

	badge := ""
	if u != nil {
		badge = formatCost(u.Today.Cost)
	}
	return hylaplugin.UIRenderResult{
		Title:     words.Title,
		Badge:     badge,
		RefreshMS: refreshMS,
		Root: &hylaplugin.UINode{
			Type:  "infoCard",
			Key:   "magpie-card",
			Props: map[string]any{"title": words.Title},
			Style: &hylaplugin.UIStyle{Gap: 6},
			Children: []*hylaplugin.UINode{
				{
					Type:     "column",
					Key:      "body",
					Style:    &hylaplugin.UIStyle{Gap: 5},
					Children: children,
				},
			},
		},
	}
}

func kvRow(key, label, value string) *hylaplugin.UINode {
	return &hylaplugin.UINode{
		Type:  "row",
		Key:   key,
		Style: &hylaplugin.UIStyle{Justify: "between", Align: "center", Gap: 8},
		Children: []*hylaplugin.UINode{
			{Type: "text", Key: key + "-k", Props: map[string]any{"text": label, "tone": "muted"}, Style: &hylaplugin.UIStyle{FontSize: 12}},
			{Type: "text", Key: key + "-v", Props: map[string]any{"text": value}, Style: &hylaplugin.UIStyle{FontSize: 12, Tabular: true}},
		},
	}
}

func formatTokens(n int) string {
	if n >= 1_000_000 {
		return fmt.Sprintf("%.2fM", float64(n)/1_000_000)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.1fk", float64(n)/1_000)
	}
	return fmt.Sprintf("%d", n)
}

func resolveAgentSessionID(ctx context.Context, host *hylaplugin.Host, sessionID, paneID string) string {
	if host == nil {
		return ""
	}
	st, err := host.GetState(ctx)
	if err != nil || st == nil {
		return ""
	}
	if sessionID == "" {
		sessionID = st.ActiveSession
	}
	if paneID == "" {
		paneID = st.FocusedPane
	}
	if paneID == "" && sessionID == "" {
		return ""
	}
	var matchedPaneID string
	for _, s := range st.State.Sessions {
		for _, pn := range s.Panes {
			if paneID != "" && pn.ID != paneID {
				continue
			}
			if paneID == "" && (s.ID != sessionID || (s.Focus != "" && pn.ID != s.Focus)) {
				continue
			}
			if pn.AgentSessionID != "" {
				return pn.AgentSessionID
			}
			if pn.AgentSession != nil && pn.AgentSession.ID != "" {
				return pn.AgentSession.ID
			}
			matchedPaneID = pn.ID
			break
		}
	}
	if matchedPaneID == "" {
		matchedPaneID = paneID
	}
	if matchedPaneID != "" {
		if env, err := host.GetEnv(ctx, matchedPaneID); err == nil && env != nil && env.AgentSessionID != "" {
			return env.AgentSessionID
		}
	}
	return ""
}

func main() {
	if err := hylaplugin.Run(newPlugin(nil)); err != nil {
		log.SetOutput(os.Stderr)
		log.Fatalf("%s: %v", pluginID, err)
	}
}
