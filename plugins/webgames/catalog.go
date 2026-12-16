package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/smallnest/hyla-plugins/internal/pluginkit"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed seed.json
var seedJSON []byte

const (
	defaultAPIBase  = "https://api.bee.games"
	catalogCacheTTL = 5 * time.Minute
	maxPageSize     = 36
	homeTimeout     = 16 * time.Second
	searchTimeout   = 9 * time.Second
)

// Game represents a normalized Bee.games catalog entry.
type Game struct {
	ID          string   `json:"id"`
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Image       string   `json:"image,omitempty"`
	Category    []string `json:"category"`
	Orientation string   `json:"orientation"`
	Description string   `json:"description,omitempty"`
}

// HomeResult holds the normalized home catalog response or offline seed fallback.
type HomeResult struct {
	Games     []Game `json:"games"`
	UpdatedAt int64  `json:"updatedAt"`
	Total     int    `json:"total"`
	Offline   bool   `json:"offline"`
	Error     string `json:"error,omitempty"`
}

// GamesQuery filters and paginates the Bee.games /api/games endpoint.
type GamesQuery struct {
	Locale     string `json:"locale"`
	Page       int    `json:"page"`
	Cursor     string `json:"cursor"`
	PageSize   int    `json:"pageSize"`
	Search     string `json:"search"`
	Categories string `json:"categories"`
}

// GamesResult holds a paginated game list response.
type GamesResult struct {
	Games   []Game `json:"games"`
	HasMore bool   `json:"hasMore"`
	Cursor  string `json:"cursor"`
	Total   int    `json:"total"`
}

type cachedHome struct {
	res       HomeResult
	fetchedAt time.Time
}

// CatalogClient proxies and caches the Bee.games catalog with an embedded seed fallback.
type CatalogClient struct {
	baseURL string
	http    *http.Client
	now     func() time.Time

	mu    sync.Mutex
	cache map[string]cachedHome
}

// NewCatalogClient creates a CatalogClient backed by api.bee.games.
func NewCatalogClient() *CatalogClient {
	return &CatalogClient{
		baseURL: defaultAPIBase,
		http:    &http.Client{Timeout: 20 * time.Second},
		now:     time.Now,
		cache:   make(map[string]cachedHome),
	}
}

func mapBeeLocale(locale string) string {
	switch pluginkit.NormalizeLocale(locale) {
	case "zh-Hans":
		return "zh-CN"
	case "ja":
		return "ja-JP"
	default:
		return "en-US"
	}
}

func validateHTTPSURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Host == "" {
		return ""
	}
	return u.String()
}

func anyString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case json.Number:
		return t.String()
	default:
		return ""
	}
}

func firstNonEmptyString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s := strings.TrimSpace(anyString(m[k])); s != "" {
			return s
		}
	}
	return ""
}

func parseCategories(raw any) []string {
	var parts []string
	switch t := raw.(type) {
	case string:
		parts = append(parts, strings.Split(t, ",")...)
	case []any:
		for _, item := range t {
			if s, ok := item.(string); ok {
				parts = append(parts, strings.Split(s, ",")...)
			}
		}
	case []string:
		for _, item := range t {
			parts = append(parts, strings.Split(item, ",")...)
		}
	}
	seen := make(map[string]bool, len(parts))
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		out = append(out, "Other")
	}
	return out
}

// NormalizeGame converts an untrusted upstream game map into a validated Game.
func NormalizeGame(raw map[string]any) (Game, bool) {
	if raw == nil {
		return Game{}, false
	}
	playURL := validateHTTPSURL(firstNonEmptyString(raw, "url", "playUrl"))
	id := firstNonEmptyString(raw, "id", "slug")
	name, _ := raw["name"].(string)
	name = strings.TrimSpace(name)
	if id == "" || playURL == "" || name == "" {
		return Game{}, false
	}
	slug := firstNonEmptyString(raw, "document_id", "slug")
	if slug == "" {
		slug = id
	}
	var catRaw any = "Other"
	for _, key := range []string{"category_v2", "category", "genre"} {
		if v, ok := raw[key]; ok && v != nil {
			catRaw = v
			break
		}
	}
	ori := firstNonEmptyString(raw, "play_orientation", "orientation")
	if ori != "portrait" && ori != "landscape" {
		ori = "responsive"
	}
	img := validateHTTPSURL(firstNonEmptyString(raw, "cover_image", "coverImage", "web_logo1", "logo", "image"))
	desc := firstNonEmptyString(raw, "slogan", "description")
	return Game{
		ID:          id,
		Slug:        slug,
		Name:        name,
		URL:         playURL,
		Image:       img,
		Category:    parseCategories(catRaw),
		Orientation: ori,
		Description: desc,
	}, true
}

func uniqueGames(games []Game) []Game {
	seen := make(map[string]bool, len(games))
	out := make([]Game, 0, len(games))
	for _, g := range games {
		if g.ID == "" || validateHTTPSURL(g.URL) == "" || strings.TrimSpace(g.Name) == "" {
			continue
		}
		if !seen[g.ID] {
			seen[g.ID] = true
			out = append(out, g)
		}
	}
	return out
}

// Seed returns the embedded offline catalog snapshot.
func (c *CatalogClient) Seed() HomeResult {
	var snap struct {
		Games     []Game `json:"games"`
		UpdatedAt int64  `json:"updatedAt"`
		Total     int    `json:"total"`
	}
	_ = json.Unmarshal(seedJSON, &snap)
	games := uniqueGames(snap.Games)
	total := snap.Total
	if total <= 0 {
		total = len(games)
	}
	return HomeResult{
		Games:     games,
		UpdatedAt: snap.UpdatedAt,
		Total:     total,
		Offline:   true,
	}
}

func (c *CatalogClient) fetchUpstream(ctx context.Context, reqPath string, timeout time.Duration) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	base := strings.TrimRight(c.baseURL, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+reqPath, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Hyla-WebGames/2.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var env struct {
		Code int            `json:"code"`
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, err
	}
	if env.Code != 200 || env.Data == nil {
		return nil, errors.New("invalid upstream catalog response")
	}
	return env.Data, nil
}

// Home returns normalized featured/trending games from api.bee.games, caching for 5m and falling back to Seed on error.
func (c *CatalogClient) Home(ctx context.Context, locale string, force bool) HomeResult {
	beeLoc := mapBeeLocale(locale)
	if !force {
		c.mu.Lock()
		cached, ok := c.cache[beeLoc]
		c.mu.Unlock()
		if ok && c.now().Sub(cached.fetchedAt) < catalogCacheTTL {
			return cached.res
		}
	}

	reqPath := "/api/home?" + url.Values{"locale": {beeLoc}}.Encode()
	data, err := c.fetchUpstream(ctx, reqPath, homeTimeout)
	if err != nil {
		seed := c.Seed()
		seed.Error = err.Error()
		return seed
	}

	var rawGames []Game
	for _, sec := range []string{"featured", "trending", "new_releases", "top_charts"} {
		arr, _ := data[sec].([]any)
		for _, item := range arr {
			if m, ok := item.(map[string]any); ok {
				if g, ok := NormalizeGame(m); ok {
					rawGames = append(rawGames, g)
				}
			}
		}
	}
	games := uniqueGames(rawGames)
	if len(games) == 0 {
		seed := c.Seed()
		seed.Error = "upstream catalog is empty"
		return seed
	}
	total := len(games)
	if v, ok := data["total_games"].(float64); ok && int(v) > 0 {
		total = int(v)
	}
	res := HomeResult{
		Games:     games,
		UpdatedAt: c.now().UnixMilli(),
		Total:     total,
		Offline:   false,
	}
	c.mu.Lock()
	c.cache[beeLoc] = cachedHome{res: res, fetchedAt: c.now()}
	c.mu.Unlock()
	return res
}

// Games queries api.bee.games /api/games for search, category, and pagination.
func (c *CatalogClient) Games(ctx context.Context, q GamesQuery) (GamesResult, error) {
	pageSize := q.PageSize
	if pageSize <= 0 {
		pageSize = maxPageSize
	} else if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	params := url.Values{}
	params.Set("page_size", strconv.Itoa(pageSize))
	params.Set("sort", "popular")
	params.Set("locale", mapBeeLocale(q.Locale))
	if cur := strings.TrimSpace(q.Cursor); cur != "" {
		if len(cur) > 128 {
			cur = cur[:128]
		}
		params.Set("cursor", cur)
	} else {
		page := q.Page
		if page < 1 {
			page = 1
		}
		params.Set("page", strconv.Itoa(page))
	}
	timeout := homeTimeout
	if s := strings.TrimSpace(q.Search); s != "" {
		if len(s) > 128 {
			s = s[:128]
		}
		params.Set("search", s)
		timeout = searchTimeout
	}
	if cat := strings.TrimSpace(q.Categories); cat != "" {
		if len(cat) > 64 {
			cat = cat[:64]
		}
		params.Set("categories", cat)
	}

	data, err := c.fetchUpstream(ctx, "/api/games?"+params.Encode(), timeout)
	if err != nil {
		return GamesResult{}, err
	}
	var list []Game
	if items, ok := data["items"].([]any); ok {
		for _, item := range items {
			if m, ok := item.(map[string]any); ok {
				if g, ok := NormalizeGame(m); ok {
					list = append(list, g)
				}
			}
		}
	}
	hasMore, _ := data["has_more"].(bool)
	cursor, _ := data["next_cursor"].(string)
	var total int
	if v, ok := data["total"].(float64); ok {
		total = int(v)
	}
	return GamesResult{
		Games:   uniqueGames(list),
		HasMore: hasMore,
		Cursor:  cursor,
		Total:   total,
	}, nil
}
