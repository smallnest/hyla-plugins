package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const maxRecentGames = 40

// RecentGame tracks a recently played Bee.games entry with its play timestamp.
type RecentGame struct {
	Game
	LastPlayed int64 `json:"lastPlayed"`
}

// GameSettings holds user preferences synchronized from Hyla plugin settings.
type GameSettings struct {
	AutoPause bool `json:"autoPause"`
}

// StoreState is the persisted state saved to state.json.
type StoreState struct {
	Favorites []Game       `json:"favorites"`
	Recent    []RecentGame `json:"recent"`
	Settings  GameSettings `json:"settings"`
}

// Store persists webgames favorites, recent history, and settings atomically.
type Store struct {
	mu      sync.Mutex
	baseDir string
	state   StoreState
}

// NewStore opens or initializes state.json under baseDir.
func NewStore(baseDir string) (*Store, error) {
	if strings.TrimSpace(baseDir) == "" {
		return nil, errors.New("baseDir is required")
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, err
	}
	st := &Store{
		baseDir: baseDir,
		state: StoreState{
			Favorites: []Game{},
			Recent:    []RecentGame{},
			Settings: GameSettings{
				AutoPause: true,
			},
		},
	}
	if b, err := os.ReadFile(st.path()); err == nil && len(b) > 0 {
		var loaded struct {
			Favorites []Game       `json:"favorites"`
			Recent    []RecentGame `json:"recent"`
			Settings  *struct {
				AutoPause *bool `json:"autoPause"`
			} `json:"settings"`
		}
		if json.Unmarshal(b, &loaded) == nil {
			st.state.Favorites = sanitizeFavorites(loaded.Favorites)
			st.state.Recent = sanitizeRecent(loaded.Recent)
			if loaded.Settings != nil && loaded.Settings.AutoPause != nil {
				st.state.Settings.AutoPause = *loaded.Settings.AutoPause
			}
		}
	}
	return st, nil
}

func sanitizeGame(g Game) (Game, bool) {
	g.ID = strings.TrimSpace(g.ID)
	g.Name = strings.TrimSpace(g.Name)
	g.URL = validateHTTPSURL(g.URL)
	if g.ID == "" || g.Name == "" || g.URL == "" {
		return Game{}, false
	}
	if strings.TrimSpace(g.Slug) == "" {
		g.Slug = g.ID
	}
	g.Image = validateHTTPSURL(g.Image)
	if g.Orientation != "portrait" && g.Orientation != "landscape" {
		g.Orientation = "responsive"
	}
	if len(g.Category) == 0 {
		g.Category = []string{"Other"}
	} else {
		g.Category = parseCategories(g.Category)
	}
	return g, true
}

func sanitizeFavorites(list []Game) []Game {
	out := make([]Game, 0, len(list))
	seen := make(map[string]bool, len(list))
	for _, item := range list {
		if g, ok := sanitizeGame(item); ok && !seen[g.ID] {
			seen[g.ID] = true
			out = append(out, g)
		}
	}
	return out
}

func sanitizeRecent(list []RecentGame) []RecentGame {
	out := make([]RecentGame, 0, min(len(list), maxRecentGames))
	seen := make(map[string]bool, len(list))
	for _, item := range list {
		if g, ok := sanitizeGame(item.Game); ok && !seen[g.ID] {
			seen[g.ID] = true
			out = append(out, RecentGame{Game: g, LastPlayed: item.LastPlayed})
			if len(out) >= maxRecentGames {
				break
			}
		}
	}
	return out
}

func (s *Store) path() string { return filepath.Join(s.baseDir, "state.json") }

// Snapshot returns a deep copy of the current state.
func (s *Store) Snapshot() StoreState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotLocked()
}

func (s *Store) snapshotLocked() StoreState {
	favs := make([]Game, len(s.state.Favorites))
	for i, g := range s.state.Favorites {
		g.Category = slices.Clone(g.Category)
		favs[i] = g
	}
	rec := make([]RecentGame, len(s.state.Recent))
	for i, r := range s.state.Recent {
		r.Category = slices.Clone(r.Category)
		rec[i] = r
	}
	return StoreState{
		Favorites: favs,
		Recent:    rec,
		Settings:  s.state.Settings,
	}
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path())
}

// ToggleFavorite adds or removes a game in Favorites.
func (s *Store) ToggleFavorite(raw Game) (StoreState, error) {
	g, ok := sanitizeGame(raw)
	if !ok {
		return StoreState{}, errors.New("valid game with id, name, and https url is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := slices.IndexFunc(s.state.Favorites, func(item Game) bool { return item.ID == g.ID })
	if idx >= 0 {
		s.state.Favorites = slices.Delete(s.state.Favorites, idx, idx+1)
	} else {
		s.state.Favorites = append([]Game{g}, s.state.Favorites...)
	}
	if err := s.saveLocked(); err != nil {
		return StoreState{}, err
	}
	return s.snapshotLocked(), nil
}

// RecordRecent moves or inserts a game at the front of Recent, capped at maxRecentGames.
func (s *Store) RecordRecent(raw Game, now time.Time) (StoreState, error) {
	g, ok := sanitizeGame(raw)
	if !ok {
		return StoreState{}, errors.New("valid game with id, name, and https url is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	filtered := slices.DeleteFunc(slices.Clone(s.state.Recent), func(item RecentGame) bool {
		return item.ID == g.ID
	})
	entry := RecentGame{Game: g, LastPlayed: now.UnixMilli()}
	next := append([]RecentGame{entry}, filtered...)
	if len(next) > maxRecentGames {
		next = next[:maxRecentGames]
	}
	s.state.Recent = next
	if err := s.saveLocked(); err != nil {
		return StoreState{}, err
	}
	return s.snapshotLocked(), nil
}

// RemoveRecent removes one game from Recent by id.
func (s *Store) RemoveRecent(id string) (StoreState, error) {
	id = strings.TrimSpace(id)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Recent = slices.DeleteFunc(s.state.Recent, func(item RecentGame) bool {
		return item.ID == id
	})
	if err := s.saveLocked(); err != nil {
		return StoreState{}, err
	}
	return s.snapshotLocked(), nil
}

// ClearRecent empties the Recent list.
func (s *Store) ClearRecent() (StoreState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Recent = []RecentGame{}
	if err := s.saveLocked(); err != nil {
		return StoreState{}, err
	}
	return s.snapshotLocked(), nil
}

// UpdateSettings updates plugin settings and persists them.
func (s *Store) UpdateSettings(cfg GameSettings) (StoreState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Settings = cfg
	if err := s.saveLocked(); err != nil {
		return StoreState{}, err
	}
	return s.snapshotLocked(), nil
}
