package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestStoreFavoritesAndRecent(t *testing.T) {
	dir := t.TempDir()
	st, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	g1 := Game{
		ID:       "g1",
		Slug:     "zero21",
		Name:     "Zero21 Solitaire",
		URL:      "https://img.bee.games/games/zero21/index.html",
		Image:    "https://img.bee.games/games/zero21/cover.jpg",
		Category: []string{"Cards", "Casual"},
	}
	snap, err := st.ToggleFavorite(g1)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Favorites) != 1 || snap.Favorites[0].ID != "g1" {
		t.Fatalf("unexpected favorites after add: %+v", snap.Favorites)
	}

	// Reject non-HTTPS URLs.
	if _, err := st.ToggleFavorite(Game{ID: "bad", Name: "Bad", URL: "http://example.com"}); err == nil {
		t.Fatal("expected error for non-HTTPS game URL")
	}

	// Re-open from disk to verify persistence.
	st2, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := st2.Snapshot().Favorites; len(got) != 1 || got[0].ID != "g1" {
		t.Fatalf("persisted favorites mismatch: %+v", got)
	}

	// Toggle again removes it.
	snap, err = st2.ToggleFavorite(g1)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Favorites) != 0 {
		t.Fatalf("expected favorite removed, got %+v", snap.Favorites)
	}

	// Record 45 recent games and verify cap at 40 + most-recent-first + dedup.
	base := time.UnixMilli(1700000000000)
	for i := 0; i < 45; i++ {
		id := fmt.Sprintf("g-%02d", i)
		_, err = st2.RecordRecent(Game{
			ID:       id,
			Name:     "Game " + id,
			URL:      "https://img.bee.games/games/" + id + "/index.html",
			Category: []string{"Puzzle"},
		}, base.Add(time.Duration(i)*time.Second))
		if err != nil {
			t.Fatal(err)
		}
	}
	// Re-playing g-10 moves it to front without duplicating.
	snap, err = st2.RecordRecent(Game{
		ID:       "g-10",
		Name:     "Game g-10",
		URL:      "https://img.bee.games/games/g-10/index.html",
		Category: []string{"Puzzle"},
	}, base.Add(100*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Recent) != maxRecentGames {
		t.Fatalf("recent len = %d, want %d", len(snap.Recent), maxRecentGames)
	}
	if snap.Recent[0].ID != "g-10" {
		t.Fatalf("recent[0] = %q, want g-10", snap.Recent[0].ID)
	}

	snap, err = st2.RemoveRecent("g-10")
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Recent) != maxRecentGames-1 {
		t.Fatalf("recent len after remove = %d", len(snap.Recent))
	}

	snap, err = st2.ClearRecent()
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Recent) != 0 {
		t.Fatalf("recent not cleared: %+v", snap.Recent)
	}
}

func TestStoreMigratesLegacyStateFile(t *testing.T) {
	dir := t.TempDir()
	legacy := `{"highScores":{"2048":2048},"gamesPlayed":5,"bookmarks":[{"id":"bm-1","name":"Foo","url":"https://foo.example"}],"settings":{"autoPause":false,"defaultGame":"snake"}}`
	if err := os.WriteFile(filepath.Join(dir, "state.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	snap := st.Snapshot()
	if snap.Settings.AutoPause {
		t.Fatal("expected AutoPause=false preserved from legacy state")
	}
	if len(snap.Favorites) != 0 || len(snap.Recent) != 0 {
		t.Fatalf("expected empty favorites/recent, got %+v", snap)
	}
}

func TestCatalogClientHomeSearchCacheAndOfflineSeed(t *testing.T) {
	var homeCalls atomic.Int32
	var lastGamesQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/home":
			homeCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200,
				"data": map[string]any{
					"total_games": 313,
					"featured": []any{
						map[string]any{
							"id":               1,
							"document_id":      "zero21",
							"name":             "Zero21 Solitaire",
							"url":              "https://img.bee.games/games/zero21/index.html",
							"cover_image":      "https://img.bee.games/games/zero21/cover.jpg",
							"category_v2":      "Cards, Casual",
							"play_orientation": "portrait",
							"slogan":           "Card puzzle",
						},
						map[string]any{
							"id":   2,
							"name": "Bad HTTP Game",
							"url":  "http://insecure.example/game.html",
						},
					},
					"trending": []any{
						map[string]any{
							"id":          1, // duplicate id must be deduped
							"name":        "Zero21 Duplicate",
							"url":         "https://img.bee.games/games/zero21/index.html",
							"category_v2": "Cards",
						},
						map[string]any{
							"id":          3,
							"name":        "Moto X3M",
							"url":         "https://img.bee.games/games/moto/index.html",
							"category_v2": "Racing",
						},
					},
				},
			})
		case "/api/games":
			lastGamesQuery = r.URL.RawQuery
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200,
				"data": map[string]any{
					"total":       42,
					"has_more":    true,
					"next_cursor": "cur-2",
					"items": []any{
						map[string]any{
							"id":          3,
							"name":        "Moto X3M",
							"url":         "https://img.bee.games/games/moto/index.html",
							"category_v2": "Racing",
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	now := time.Unix(1700000000, 0)
	cat := NewCatalogClient()
	cat.baseURL = srv.URL
	cat.now = func() time.Time { return now }

	res := cat.Home(context.Background(), "zh-Hans", false)
	if res.Offline {
		t.Fatalf("expected online home result, got offline error=%q", res.Error)
	}
	if len(res.Games) != 2 || res.Total != 313 {
		t.Fatalf("unexpected home games=%d total=%d", len(res.Games), res.Total)
	}
	if res.Games[0].Orientation != "portrait" || len(res.Games[0].Category) != 2 {
		t.Fatalf("unexpected normalized game[0]: %+v", res.Games[0])
	}

	// Second call within TTL hits cache.
	_ = cat.Home(context.Background(), "zh-Hans", false)
	if homeCalls.Load() != 1 {
		t.Fatalf("expected 1 upstream call (cached), got %d", homeCalls.Load())
	}

	// Force bypasses cache.
	_ = cat.Home(context.Background(), "zh-Hans", true)
	if homeCalls.Load() != 2 {
		t.Fatalf("expected 2 upstream calls with force=true, got %d", homeCalls.Load())
	}

	// Search & category query forwarding.
	gRes, err := cat.Games(context.Background(), GamesQuery{
		Locale:     "zh-Hans",
		Search:     "moto",
		Categories: "Racing",
		PageSize:   99,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !gRes.HasMore || gRes.Cursor != "cur-2" || len(gRes.Games) != 1 {
		t.Fatalf("unexpected GamesResult: %+v", gRes)
	}
	if lastGamesQuery == "" || lastGamesQuery == "invalid" {
		t.Fatalf("unexpected games query: %q", lastGamesQuery)
	}

	// Offline fallback uses embedded seed.json when upstream fails.
	srv.Close()
	now = now.Add(10 * time.Minute)
	offlineRes := cat.Home(context.Background(), "zh-Hans", false)
	if !offlineRes.Offline || len(offlineRes.Games) == 0 {
		t.Fatalf("expected offline seed fallback with games, got offline=%v len=%d", offlineRes.Offline, len(offlineRes.Games))
	}
}

func TestAutoPauseTransition(t *testing.T) {
	svc := newWebGamesService()
	if _, err := svc.ensureStore(); err != nil {
		t.Fatal(err)
	}

	if svc.shouldAutoPause("p1", "working") {
		t.Fatal("should not pause when transitioning to working")
	}
	if !svc.shouldAutoPause("p1", "idle") {
		t.Fatal("expected autoPause on working -> idle transition")
	}
	if svc.shouldAutoPause("p1", "idle") {
		t.Fatal("should not re-trigger autoPause while staying idle")
	}

	_, _ = svc.store.UpdateSettings(GameSettings{AutoPause: false})
	_ = svc.shouldAutoPause("p1", "working")
	if svc.shouldAutoPause("p1", "idle") {
		t.Fatal("should not autoPause when disabled in settings")
	}
}
