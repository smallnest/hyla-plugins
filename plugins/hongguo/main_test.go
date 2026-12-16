package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/sdk"
	"github.com/beilunyang/openhongguo/sdk/model"
	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

type mockAPI struct {
	resetCount atomic.Int32
	failFirst  atomic.Bool
}

func (m *mockAPI) Discover(ctx context.Context, opts sdk.DiscoverOptions) (*sdk.Page[model.SeriesSummary], error) {
	return &sdk.Page[model.SeriesSummary]{
		Items: []model.SeriesSummary{
			{ID: "s1", Title: "总裁的秘密", CoverURL: "https://example.com/s1.jpg", EpisodeCount: 80},
			{ID: "s2", Title: "逆袭归来", CoverURL: "https://example.com/s2.jpg", EpisodeCount: 50},
		},
		Cursor:  "cur-2",
		HasMore: true,
	}, nil
}

func (m *mockAPI) Search(ctx context.Context, query string, opts sdk.SearchOptions) (*sdk.Page[model.SeriesSummary], error) {
	return &sdk.Page[model.SeriesSummary]{
		Items: []model.SeriesSummary{{ID: "s1", Title: "搜索结果：" + query, EpisodeCount: 12}},
	}, nil
}

func (m *mockAPI) ShortFilter(ctx context.Context, q sdk.ShortFilterQuery) (*model.ShortFilterPage, error) {
	if q.Cursor == "" {
		items := make([]model.SeriesSummary, 0, 25)
		items = append(items,
			model.SeriesSummary{ID: "s1", Title: "短剧 A", CoverURL: "https://example.com/a.jpg", EpisodeCount: 60},
			model.SeriesSummary{ID: "s2", Title: "短剧 B", CoverURL: "https://example.com/b.jpg", EpisodeCount: 40},
		)
		for i := 3; i <= 25; i++ {
			items = append(items, model.SeriesSummary{
				ID:           fmt.Sprintf("s%d", i),
				Title:        fmt.Sprintf("短剧 %d", i),
				CoverURL:     fmt.Sprintf("https://example.com/%d.jpg", i),
				EpisodeCount: 20 + i,
			})
		}
		return &model.ShortFilterPage{
			Items:   items,
			Cursor:  "page-2",
			HasMore: true,
		}, nil
	}
	return &model.ShortFilterPage{
		Items: []model.SeriesSummary{
			{ID: "s26", Title: "短剧 C", CoverURL: "https://example.com/c.jpg", EpisodeCount: 30},
		},
		HasMore: false,
	}, nil
}

func (m *mockAPI) ShortRank(ctx context.Context, q sdk.ShortRankQuery) (*model.ShortRanking, error) {
	return &model.ShortRanking{
		Items: []model.RankItem{{SeriesID: "r1", Title: "榜单第一", Score: "9.8", EpisodeCount: 70}},
	}, nil
}

func (m *mockAPI) GetSeries(ctx context.Context, seriesID string) (*model.Series, error) {
	return &model.Series{
		SeriesSummary: model.SeriesSummary{ID: seriesID, Title: "剧名 " + seriesID, Description: "简介", EpisodeCount: 2},
	}, nil
}

func (m *mockAPI) GetSeriesBatch(ctx context.Context, seriesIDs []string) ([]model.SeriesDetail, error) {
	return nil, nil
}

func (m *mockAPI) ListEpisodes(ctx context.Context, seriesID string, opts sdk.EpisodeOptions) (*sdk.Page[model.Episode], error) {
	return &sdk.Page[model.Episode]{
		Items: []model.Episode{
			{ID: "ep1", Number: 1, Title: "第1集", Playable: true, Duration: 90 * time.Second},
			{ID: "ep2", Number: 2, Title: "第2集", Playable: true, Duration: 85 * time.Second},
		},
	}, nil
}

func (m *mockAPI) ResolvePlayback(ctx context.Context, episodeID string, opts sdk.PlaybackOptions) (*model.Playback, error) {
	if m.failFirst.Swap(false) {
		return nil, sdk.ErrAnonymousLimited
	}
	return &model.Playback{
		EpisodeID:       episodeID,
		DurationSeconds: 90,
		Protected:       true,
		Streams: []model.Stream{
			{URL: "https://cdn.example.com/360.mp4", Definition: "360p", Width: 640, Height: 360, Bitrate: 200},
			{URL: "https://cdn.example.com/1080.mp4", Definition: "1080p", Width: 1920, Height: 1080, Bitrate: 800},
		},
	}, nil
}

func (m *mockAPI) ResetDevice(ctx context.Context) error {
	m.resetCount.Add(1)
	return nil
}

func TestServiceCatalogSearchResolveAndReset(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(dir)
	api := &mockAPI{}
	api.failFirst.Store(true)
	svc.SetAPI(api)
	svc.DeriveKey = func(pb *model.Playback) (model.ContentKey, error) {
		return model.ContentKey{Hex: "00112233445566778899aabbccddeeff", Version: "1"}, nil
	}
	svc.Decrypt = func(ctx context.Context, keyHex, srcURL, backupURL, outPath string) error {
		if err := os.MkdirAll(filepath.Dir(outPath), 0o700); err != nil {
			return err
		}
		return os.WriteFile(outPath, []byte("fake-mp4-data"), 0o600)
	}

	ctx := context.Background()
	page, err := svc.Catalog(ctx, ChannelAll, "", nil, true)
	if err != nil || len(page.Items) != 25 || !page.HasMore {
		t.Fatalf("Catalog = %+v, err=%v", page, err)
	}

	sres, err := svc.Search(ctx, "总裁", "")
	if err != nil || len(sres.Items) != 1 {
		t.Fatalf("Search = %+v, err=%v", sres, err)
	}

	detail, err := svc.Series(ctx, "s1")
	if err != nil || len(detail.Episodes) != 2 || detail.Series.Title == "" {
		t.Fatalf("Series = %+v, err=%v", detail, err)
	}

	var stages []string
	media, err := svc.ResolvePlay(ctx, "ep1", "", func(st string) { stages = append(stages, st) })
	if err != nil {
		t.Fatalf("ResolvePlay error: %v", err)
	}
	if api.resetCount.Load() != 1 {
		t.Fatalf("expected 1 device reset, got %d", api.resetCount.Load())
	}
	if media.Definition != "1080p" || media.LocalPath == "" || len(stages) != 1 || stages[0] != "decrypting" {
		t.Fatalf("unexpected PlayMedia=%+v stages=%v", media, stages)
	}
	if _, err := os.Stat(media.LocalPath); err != nil {
		t.Fatalf("expected decrypted file at %s: %v", media.LocalPath, err)
	}
}

func TestClassifyError(t *testing.T) {
	if code, _, canReset := ClassifyError(sdk.ErrAnonymousLimited); code != "anonymous_limited" || !canReset {
		t.Fatalf("ErrAnonymousLimited -> code=%s canReset=%v", code, canReset)
	}
	if code, _, canReset := ClassifyError(ErrFFmpegMissing); code != "ffmpeg_missing" || canReset {
		t.Fatalf("ErrFFmpegMissing -> code=%s canReset=%v", code, canReset)
	}
}

func TestMigrateLegacyDir(t *testing.T) {
	root := t.TempDir()
	legacyDir := filepath.Join(root, "hongguo")
	if err := os.MkdirAll(legacyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "profile.json"), []byte(`{"device_id_str":"123"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "history.json"), []byte(`[{"seriesId":"s1","title":"A","episodeId":"e1","number":1,"position":12.5,"updatedAt":100}]`), 0o600); err != nil {
		t.Fatal(err)
	}

	dataDir := filepath.Join(root, "plugin-data", pluginID)
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	migrateLegacyDir(dataDir)

	if b, err := os.ReadFile(filepath.Join(dataDir, "profile.json")); err != nil || !strings.Contains(string(b), `"123"`) {
		t.Fatalf("expected migrated profile.json, got err=%v data=%q", err, string(b))
	}
	svc := NewService(dataDir)
	hist := svc.History()
	if len(hist) != 1 || hist[0].SeriesID != "s1" {
		t.Fatalf("expected migrated history, got %+v", hist)
	}
}

func TestMediaServerRangeAndCovers(t *testing.T) {
	tmp := t.TempDir()
	coversDir := filepath.Join(tmp, "covers")
	ms, err := NewMediaServer(coversDir)
	if err != nil {
		t.Fatal(err)
	}
	defer ms.Close()

	// Local MP4 range test.
	mp4Path := filepath.Join(tmp, "sample.mp4")
	content := []byte("0123456789ABCDEF0123456789")
	if err := os.WriteFile(mp4Path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	vURL := ms.RegisterVideoFile(mp4Path)
	req, _ := http.NewRequest(http.MethodGet, vURL, nil)
	req.Header.Set("Range", "bytes=4-9")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent || string(body) != "456789" {
		t.Fatalf("range response = %d %q", resp.StatusCode, string(body))
	}

	// Reject wrong token.
	badResp, err := http.Get(strings.Replace(vURL, "/"+ms.token+"/", "/wrongtoken/", 1))
	if err != nil {
		t.Fatal(err)
	}
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for bad token, got %d", badResp.StatusCode)
	}

	// Cover proxy & disk cache test (valid 1x1 PNG).
	pngBytes := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
		0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49,
		0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}
	var upstreamHits atomic.Int32
	imgSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamHits.Add(1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngBytes)
	}))
	defer imgSrv.Close()

	cURL := ms.RegisterCover(imgSrv.URL + "/poster.png")
	for range 2 {
		cResp, cerr := http.Get(cURL)
		if cerr != nil {
			t.Fatal(cerr)
		}
		got, _ := io.ReadAll(cResp.Body)
		cResp.Body.Close()
		if cResp.StatusCode != http.StatusOK || !bytes.Equal(got, pngBytes) {
			t.Fatalf("unexpected cover fetch: %d len=%d", cResp.StatusCode, len(got))
		}
	}
	if upstreamHits.Load() != 1 {
		t.Fatalf("expected 1 upstream cover fetch (2nd cached), got %d", upstreamHits.Load())
	}
}

func TestPluginHarnessFlowAndAutoPause(t *testing.T) {
	ps := newHongguoPluginService()
	plg := &hylaplugin.Plugin{
		Name:          "Hongguo Drama",
		Version:       "1.0.0",
		Capabilities:  []string{"ui.webview"},
		Subscriptions: []string{"pane.status", "session.state", "locale.changed", "settings.changed"},
		OnInitialize: func(ctx context.Context, host *hylaplugin.Host, p hylaplugin.InitializeParams) error {
			if err := ps.initRuntime(ctx, host, p.DataDir, p.Locale, p.Settings); err != nil {
				return err
			}
			ps.svc.SetAPI(&mockAPI{})
			ps.svc.DeriveKey = func(pb *model.Playback) (model.ContentKey, error) {
				return model.ContentKey{Hex: "00112233445566778899aabbccddeeff", Version: "1"}, nil
			}
			ps.svc.Decrypt = func(ctx context.Context, keyHex, srcURL, backupURL, outPath string) error {
				if err := os.MkdirAll(filepath.Dir(outPath), 0o700); err != nil {
					return err
				}
				return os.WriteFile(outPath, []byte("mp4-bytes"), 0o600)
			}
			return nil
		},
		OnAction:     ps.handleAction,
		OnWebViewRPC: ps.handleWebRPC,
		OnNotify:     ps.handleNotify,
		OnShutdown:   func(context.Context) { ps.shutdown() },
	}

	th := hylaplugin.NewTestHarness(plg)
	defer func() {
		ps.shutdown()
		th.Close()
	}()

	var mu sync.Mutex
	var emittedTopics []string
	// paused is closed when the plugin says the agent paused: the test
	// waits on that moment rather than on a clock, which a runner in CI
	// runs past while the plugin is still busy.
	paused := make(chan struct{})
	th.RegisterHostHandler("webview.emit", func(ctx context.Context, raw json.RawMessage) (any, error) {
		var p hylaplugin.WebViewEmitParams
		if err := json.Unmarshal(raw, &p); err == nil {
			mu.Lock()
			emittedTopics = append(emittedTopics, p.Event)
			mu.Unlock()
			if p.Event == "hongguo.agentPaused" {
				select {
				case <-paused:
				default:
					close(paused)
				}
			}
		}
		return map[string]any{"ok": true}, nil
	})
	th.RegisterHostHandler("host.getState", func(context.Context, json.RawMessage) (any, error) {
		return hylaplugin.HostGetStateResult{
			ActiveSession: "s1",
			FocusedPane:   "p1",
			State: hylaplugin.State{
				Sessions: []hylaplugin.Session{{ID: "s1", Focus: "p1"}},
			},
		}, nil
	})
	var openedPane hylaplugin.UIOpenPaneParams
	th.RegisterHostHandler("ui.openPane", func(ctx context.Context, raw json.RawMessage) (any, error) {
		mu.Lock()
		_ = json.Unmarshal(raw, &openedPane)
		mu.Unlock()
		return map[string]any{"ok": true}, nil
	})

	ctx := context.Background()
	if err := th.Call(ctx, "initialize", hylaplugin.InitializeParams{
		HylaVersion: "3.28.4",
		Host:        "app",
		DataDir:     t.TempDir(),
		Locale:      "zh-CN",
	}, nil); err != nil {
		t.Fatal(err)
	}

	var actRes hylaplugin.ActionInvokeResult
	if err := th.Call(ctx, "action.invoke", hylaplugin.ActionInvokeParams{ActionID: "hyla.hongguo.open"}, &actRes); err != nil || !actRes.OK {
		t.Fatalf("action.invoke: %+v err=%v", actRes, err)
	}
	mu.Lock()
	gotOpen := openedPane
	mu.Unlock()
	if gotOpen.Plugin != pluginID || gotOpen.View != slotID || gotOpen.Title != "红果短剧" {
		t.Fatalf("unexpected opened pane: %+v", gotOpen)
	}

	var bootRes hylaplugin.WebViewRPCResult
	if err := th.Call(ctx, "webview.rpc", hylaplugin.WebViewRPCParams{Method: "hongguo.bootstrap"}, &bootRes); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bootRes.Data), `"locale":"zh-Hans"`) {
		t.Fatalf("unexpected bootstrap payload: %s", string(bootRes.Data))
	}

	var catRes hylaplugin.WebViewRPCResult
	if err := th.Call(ctx, "webview.rpc", hylaplugin.WebViewRPCParams{
		Method: "hongguo.catalog",
		Params: json.RawMessage(`{"channel":"all"}`),
	}, &catRes); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(catRes.Data), `"短剧 A"`) || !strings.Contains(string(catRes.Data), "/cover?id=") {
		t.Fatalf("unexpected catalog payload: %s", string(catRes.Data))
	}

	var playRes hylaplugin.WebViewRPCResult
	if err := th.Call(ctx, "webview.rpc", hylaplugin.WebViewRPCParams{
		Method: "hongguo.resolvePlay",
		Params: json.RawMessage(`{"episodeId":"ep1"}`),
	}, &playRes); err != nil {
		t.Fatal(err)
	}
	var parsedPlay struct {
		PlayURL    string `json:"playUrl"`
		Definition string `json:"definition"`
	}
	if err := json.Unmarshal(playRes.Data, &parsedPlay); err != nil {
		t.Fatal(err)
	}
	if parsedPlay.Definition != "1080p" || !strings.Contains(parsedPlay.PlayURL, "/video?id=") {
		t.Fatalf("unexpected play response: %+v", parsedPlay)
	}
	resp, err := http.Get(parsedPlay.PlayURL)
	if err != nil {
		t.Fatal(err)
	}
	vBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(vBytes) != "mp4-bytes" {
		t.Fatalf("video GET = %d %q", resp.StatusCode, string(vBytes))
	}

	// Agent transition working -> idle emits hongguo.agentPaused. The
	// harness runs notifications in order, so idle finds the pane working.
	_ = th.HostPeer.Notify("event.notify", hylaplugin.EventNotifyParams{
		Topic: "pane.status",
		Data:  json.RawMessage(fmt.Sprintf(`{"sessionId":"s1","paneId":"p1","status":%q,"agent":"claude"}`, hylaplugin.StatusWorking)),
	})
	_ = th.HostPeer.Notify("event.notify", hylaplugin.EventNotifyParams{
		Topic: "pane.status",
		Data:  json.RawMessage(fmt.Sprintf(`{"sessionId":"s1","paneId":"p1","status":%q,"agent":"claude"}`, hylaplugin.StatusIdle)),
	})

	select {
	case <-paused:
	case <-time.After(15 * time.Second):
		mu.Lock()
		got := append([]string(nil), emittedTopics...)
		mu.Unlock()
		t.Fatalf("expected hongguo.agentPaused emission, got %v", got)
	}

	if errors.Is(context.Canceled, nil) {
		t.Fatal("unreachable")
	}
}
