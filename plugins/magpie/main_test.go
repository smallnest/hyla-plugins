package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

func TestMagpiePluginRenderAndSettings(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			_, _ = w.Write([]byte(`{"name":"magpie"}`))
		case "/v1/magpie/usage":
			_, _ = w.Write([]byte(`{"calls":12,"input":2500,"cost":0.042}`))
		case "/v1/magpie/quotas":
			_, _ = w.Write([]byte(`{"data":[]}`))
		case "/v1/magpie/usage/requests":
			_, _ = w.Write([]byte(`{"total":0,"rows":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	h := hylaplugin.NewTestHarness(newPlugin(nil))
	defer h.Close()

	h.RegisterHostHandler("host.getState", func(ctx context.Context, params json.RawMessage) (any, error) {
		return hylaplugin.HostGetStateResult{}, nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var initRes hylaplugin.InitializeResult
	if err := h.Call(ctx, "initialize", hylaplugin.InitializeParams{
		PluginID: pluginID,
		Settings: map[string]any{"url": srv.URL},
	}, &initRes); err != nil {
		t.Fatalf("initialize: %v", err)
	}

	var res hylaplugin.UIRenderResult
	if err := h.Call(ctx, "ui.render", hylaplugin.UIRenderParams{SlotID: slotID, Mount: hylaplugin.MountInfoCard}, &res); err != nil {
		t.Fatalf("ui.render hyla.magpie: %v", err)
	}
	if res.Root == nil || res.Root.Type != "infoCard" || res.Title != "Magpie" || res.Badge != formatCost(0.042) {
		t.Fatalf("unexpected render result: %+v", res)
	}
	raw, _ := json.Marshal(res.Root)
	if !strings.Contains(string(raw), "Calls today") || !strings.Contains(string(raw), "$0.0420") {
		t.Fatalf("expected rendered usage rows, got: %s", raw)
	}
}

func TestMagpieOfflineBackoffLocalizedAndSettingsCache(t *testing.T) {
	var (
		mu             sync.Mutex
		getSettingsCnt int
		fetchCalls     int
		invalidateCnt  int
		now            = time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
		fetchErr       = fmt.Errorf("magpie does not run at http://127.0.0.1:3425")
		curUsage       *Usage
	)

	st := newMagpieState(func(base, sess string) (*Usage, error) {
		mu.Lock()
		defer mu.Unlock()
		fetchCalls++
		if curUsage != nil {
			return curUsage, nil
		}
		return nil, fetchErr
	}, func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	})

	h := hylaplugin.NewTestHarness(newPlugin(st))
	defer h.Close()

	h.RegisterHostHandler("plugin.getSettings", func(ctx context.Context, params json.RawMessage) (any, error) {
		mu.Lock()
		getSettingsCnt++
		mu.Unlock()
		return hylaplugin.PluginGetSettingsResult{Settings: map[string]any{"url": "http://127.0.0.1:3999"}}, nil
	})
	h.RegisterHostHandler("host.getState", func(ctx context.Context, params json.RawMessage) (any, error) {
		return hylaplugin.HostGetStateResult{
			ActiveSession: "s1",
			FocusedPane:   "p1",
			State: hylaplugin.State{Sessions: []hylaplugin.Session{{
				ID:    "s1",
				Focus: "p1",
				Panes: []hylaplugin.Pane{{ID: "p1", Agent: "claude"}},
			}}},
		}, nil
	})
	h.RegisterHostHandler("pane.getEnv", func(ctx context.Context, params json.RawMessage) (any, error) {
		return hylaplugin.PaneGetEnvResult{AgentSessionID: "conv-via-getenv"}, nil
	})
	h.RegisterHostHandler("ui.invalidate", func(ctx context.Context, params json.RawMessage) (any, error) {
		mu.Lock()
		invalidateCnt++
		mu.Unlock()
		return struct{}{}, nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var initRes hylaplugin.InitializeResult
	if err := h.Call(ctx, "initialize", hylaplugin.InitializeParams{
		PluginID: pluginID,
		Settings: map[string]any{"url": "http://127.0.0.1:3425"},
	}, &initRes); err != nil {
		t.Fatal(err)
	}

	// First offline render hits fetchFn once, uses localized down text, and does not re-read settings.
	var r1 hylaplugin.UIRenderResult
	if err := h.Call(ctx, "ui.render", hylaplugin.UIRenderParams{SlotID: slotID}, &r1); err != nil {
		t.Fatal(err)
	}
	raw1, _ := json.Marshal(r1.Root)
	if !strings.Contains(string(raw1), enMessages.Down) {
		t.Fatalf("expected offline message %q, got %s", enMessages.Down, raw1)
	}
	if r1.RefreshMS != 60000 {
		t.Fatalf("expected 60000ms refresh when offline, got %d", r1.RefreshMS)
	}

	// 25s later: offline backoff still avoids fetchFn & plugin.getSettings.
	mu.Lock()
	now = now.Add(25 * time.Second)
	mu.Unlock()
	var r2 hylaplugin.UIRenderResult
	if err := h.Call(ctx, "ui.render", hylaplugin.UIRenderParams{SlotID: slotID}, &r2); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	if fetchCalls != 1 || getSettingsCnt != 0 {
		t.Fatalf("expected offline backoff & cached settings (fetchCalls=%d, getSettings=%d)", fetchCalls, getSettingsCnt)
	}
	fetchErr = fmt.Errorf("dial tcp 127.0.0.1:3425: connection refused")
	mu.Unlock()

	// Clicking refresh forces settings refresh and immediate fetch (test connection refused + event locale too).
	var evRes hylaplugin.UIEventResult
	if err := h.Call(ctx, "ui.event", hylaplugin.UIEventParams{
		SlotID: slotID, ComponentID: "refresh", EventType: "click", Locale: "zh-Hans",
	}, &evRes); err != nil {
		t.Fatal(err)
	}
	rawEv, _ := json.Marshal(evRes.Root)
	if !strings.Contains(string(rawEv), zhHansMessages.Down) {
		t.Fatalf("expected localized connection refused text %q, got %s", zhHansMessages.Down, rawEv)
	}
	mu.Lock()
	if fetchCalls != 2 || getSettingsCnt != 1 {
		t.Fatalf("expected forced refresh to call fetch & getSettings (fetchCalls=%d, getSettings=%d)", fetchCalls, getSettingsCnt)
	}
	curUsage = &Usage{Today: Bucket{Calls: 5, Cost: 0.25}, Session: 2, SessionCost: 0.1}
	mu.Unlock()

	// settings.changed notification resets both settings & usage caches and invalidates slot.
	if err := h.HostPeer.Notify("event.notify", hylaplugin.EventNotifyParams{Topic: "settings.changed"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)

	var r3 hylaplugin.UIRenderResult
	if err := h.Call(ctx, "ui.render", hylaplugin.UIRenderParams{SlotID: slotID}, &r3); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	if getSettingsCnt != 2 || fetchCalls != 3 || invalidateCnt < 1 {
		t.Fatalf("expected settings.changed to trigger refresh on render (fetchCalls=%d, getSettings=%d, invalidates=%d)", fetchCalls, getSettingsCnt, invalidateCnt)
	}
	mu.Unlock()
	if r3.RefreshMS != 15000 {
		t.Fatalf("expected 15000ms online refresh, got %d", r3.RefreshMS)
	}

	// action.invoke resets caches and invalidates slot.
	var actRes hylaplugin.ActionInvokeResult
	if err := h.Call(ctx, "action.invoke", hylaplugin.ActionInvokeParams{ActionID: "refresh"}, &actRes); err != nil {
		t.Fatal(err)
	}
	if !actRes.OK {
		t.Fatalf("expected ActionInvokeResult.OK=true, got %+v", actRes)
	}
	mu.Lock()
	invAfterAction := invalidateCnt
	mu.Unlock()
	if invAfterAction < 2 {
		t.Fatalf("expected action.invoke to invalidate slot, invalidateCnt=%d", invAfterAction)
	}
}

func TestWordsFollowTheAppsLanguage(t *testing.T) {
	u := &Usage{Today: Bucket{Calls: 3, Cost: 0.5}, Session: 2, SessionCost: 0.1}
	res := buildRenderResult(u, "", "zh-Hans")
	raw, err := json.Marshal(res.Root)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{zhHansMessages.Title, zhHansMessages.Calls, zhHansMessages.Cost, zhHansMessages.Tokens, zhHansMessages.Session, zhHansMessages.Refresh} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the card lacks %q: %s", want, raw)
		}
	}
	if res.Title != zhHansMessages.Title {
		t.Errorf("the card is titled %q, not %q", res.Title, zhHansMessages.Title)
	}
	if got := buildRenderResult(nil, "", "zh-Hans"); !strings.Contains(got.Root.Children[0].Children[0].Props["text"].(string), zhHansMessages.Down) {
		t.Errorf("an offline card says %q, not %q", got.Root.Children[0].Children[0].Props["text"], zhHansMessages.Down)
	}
	if got := messagesFor("zh-Hans-CN").Calls; got != zhHansMessages.Calls {
		t.Errorf("zh-Hans-CN says %q, not %q", got, zhHansMessages.Calls)
	}
	if got := messagesFor("ja-JP").Calls; got != jaMessages.Calls {
		t.Errorf("ja-JP says %q, not %q", got, jaMessages.Calls)
	}
	if got := messagesFor("de").Down; got != enMessages.Down {
		t.Errorf("fallback locale de says %q, want %q", got, enMessages.Down)
	}
}

func TestResolveAgentSessionIDAndBadge(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			_, _ = w.Write([]byte(`{"name":"magpie"}`))
		case "/v1/magpie/usage":
			_, _ = w.Write([]byte(`{"calls":3,"input":100,"output":50,"cost":1.25}`))
		case "/v1/magpie/quotas":
			_, _ = w.Write([]byte(`{}`))
		case "/v1/magpie/usage/requests":
			_, _ = w.Write([]byte(`{"total":1,"rows":[{"session":"agent-conv-xyz","status":200,"served":"anthropic","ms":120,"cost":0.42}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("MAGPIE_URL", srv.URL)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Direct AgentSessionID on Pane.
	h1 := hylaplugin.NewTestHarness(newPlugin(nil))
	defer h1.Close()
	h1.RegisterHostHandler("host.getState", func(ctx context.Context, params json.RawMessage) (any, error) {
		return hylaplugin.HostGetStateResult{
			State: hylaplugin.State{
				Sessions: []hylaplugin.Session{{
					ID:    "hyla-sess-1",
					Focus: "pane-1",
					Panes: []hylaplugin.Pane{{
						ID:             "pane-1",
						AgentSessionID: "agent-conv-xyz",
					}},
				}},
			},
		}, nil
	})
	var renderRes hylaplugin.UIRenderResult
	if err := h1.Call(ctx, "ui.render", hylaplugin.UIRenderParams{
		SlotID:    slotID,
		SessionID: "hyla-sess-1",
		PaneID:    "pane-1",
	}, &renderRes); err != nil {
		t.Fatal(err)
	}
	if renderRes.Badge != formatCost(1.25) {
		t.Fatalf("Badge=%q, want %q", renderRes.Badge, formatCost(1.25))
	}
	raw, _ := json.Marshal(renderRes.Root)
	if !strings.Contains(string(raw), "This conversation") || !strings.Contains(string(raw), "0.4200") {
		t.Fatalf("expected resolved AgentSessionID conversation usage in rendered tree, got: %s", raw)
	}

	// 2. AgentSession.ID on Pane.
	h2 := hylaplugin.NewTestHarness(newPlugin(nil))
	defer h2.Close()
	h2.RegisterHostHandler("host.getState", func(ctx context.Context, params json.RawMessage) (any, error) {
		return hylaplugin.HostGetStateResult{
			State: hylaplugin.State{
				Sessions: []hylaplugin.Session{{
					ID:    "hyla-sess-1",
					Focus: "pane-1",
					Panes: []hylaplugin.Pane{{
						ID:           "pane-1",
						AgentSession: &hylaplugin.AgentSession{Agent: "claude", ID: "agent-conv-xyz"},
					}},
				}},
			},
		}, nil
	})
	var renderResAgent hylaplugin.UIRenderResult
	if err := h2.Call(ctx, "ui.render", hylaplugin.UIRenderParams{
		SlotID:    slotID,
		SessionID: "hyla-sess-1",
		PaneID:    "pane-1",
	}, &renderResAgent); err != nil {
		t.Fatal(err)
	}
	rawAgent, _ := json.Marshal(renderResAgent.Root)
	if !strings.Contains(string(rawAgent), "This conversation") || !strings.Contains(string(rawAgent), "0.4200") {
		t.Fatalf("expected AgentSession.ID conversation usage in rendered tree, got: %s", rawAgent)
	}

	// 3. Fallback when HostGetStateResult has empty AgentSessionID -> pane.getEnv resolves it.
	h3 := hylaplugin.NewTestHarness(newPlugin(nil))
	defer h3.Close()
	h3.RegisterHostHandler("host.getState", func(ctx context.Context, params json.RawMessage) (any, error) {
		return hylaplugin.HostGetStateResult{
			ActiveSession: "hyla-sess-1",
			FocusedPane:   "pane-1",
			State: hylaplugin.State{
				Sessions: []hylaplugin.Session{{
					ID:    "hyla-sess-1",
					Focus: "pane-1",
					Panes: []hylaplugin.Pane{{ID: "pane-1", Agent: "claude"}},
				}},
			},
		}, nil
	})
	h3.RegisterHostHandler("pane.getEnv", func(ctx context.Context, params json.RawMessage) (any, error) {
		var p hylaplugin.PaneGetEnvParams
		_ = json.Unmarshal(params, &p)
		if p.Pane == "pane-1" {
			return hylaplugin.PaneGetEnvResult{AgentSessionID: "agent-conv-xyz"}, nil
		}
		return hylaplugin.PaneGetEnvResult{}, nil
	})
	var renderRes3 hylaplugin.UIRenderResult
	if err := h3.Call(ctx, "ui.render", hylaplugin.UIRenderParams{SlotID: slotID}, &renderRes3); err != nil {
		t.Fatal(err)
	}
	raw3, _ := json.Marshal(renderRes3.Root)
	if !strings.Contains(string(raw3), "This conversation") || !strings.Contains(string(raw3), "0.4200") {
		t.Fatalf("expected pane.getEnv fallback to resolve session usage, got: %s", raw3)
	}
}
