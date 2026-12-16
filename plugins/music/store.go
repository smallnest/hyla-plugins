package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Track describes a local audio file or remote stream URL in the music library.
type Track struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Artist      string `json:"artist"`
	Album       string `json:"album"`
	AlbumArtist string `json:"albumArtist,omitempty"`
	TrackNum    int    `json:"trackNum,omitempty"`
	Year        int    `json:"year,omitempty"`
	DurationMS  int64  `json:"durationMs"`
	Path        string `json:"path,omitempty"`
	URL         string `json:"url,omitempty"`
	Source      string `json:"source"` // "local" | "url"
	CoverKey    string `json:"coverKey,omitempty"`
	CoverURL    string `json:"coverUrl,omitempty"`
	Lyrics      string `json:"lyrics,omitempty"`
	AddedAt     int64  `json:"addedAt"`
	Favorite    bool   `json:"favorite,omitempty"`
}

// Playlist is a user-managed ordered list of track IDs.
type Playlist struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	TrackIDs  []string `json:"trackIds"`
	CreatedAt int64    `json:"createdAt"`
}

// AlbumSummary groups tracks belonging to the same album.
type AlbumSummary struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Artist          string   `json:"artist"`
	Year            int      `json:"year,omitempty"`
	CoverKey        string   `json:"coverKey,omitempty"`
	CoverURL        string   `json:"coverUrl,omitempty"`
	TrackIDs        []string `json:"trackIds"`
	TrackCount      int      `json:"trackCount"`
	TotalDurationMS int64    `json:"totalDurationMs"`
}

type persistedState struct {
	Folders      []string          `json:"folders"`
	Tracks       []Track           `json:"tracks"`
	Playlists    []Playlist        `json:"playlists"`
	Favorites    map[string]bool   `json:"favorites"`
	CustomLyrics map[string]string `json:"customLyrics"`
	Volume       float64           `json:"volume"`
	Shuffle      bool              `json:"shuffle"`
	Repeat       string            `json:"repeat"`
	LastTrackID  string            `json:"lastTrackId,omitempty"`
}

// Store persists music library tracks, playlists, favorites, lyrics overrides, and playback preferences.
type Store struct {
	mu      sync.RWMutex
	dataDir string
	path    string
	state   persistedState
}

// NewStore opens or initializes the music store under dataDir.
func NewStore(dataDir string) (*Store, error) {
	if strings.TrimSpace(dataDir) == "" {
		return nil, errors.New("music store: dataDir is required")
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	st := &Store{
		dataDir: dataDir,
		path:    filepath.Join(dataDir, "state.json"),
		state: persistedState{
			Favorites:    make(map[string]bool),
			CustomLyrics: make(map[string]string),
			Volume:       0.8,
			Repeat:       RepeatAll,
		},
	}
	if b, err := os.ReadFile(st.path); err == nil && len(b) > 0 {
		var loaded persistedState
		if err := json.Unmarshal(b, &loaded); err == nil {
			if loaded.Favorites == nil {
				loaded.Favorites = make(map[string]bool)
			}
			if loaded.CustomLyrics == nil {
				loaded.CustomLyrics = make(map[string]string)
			}
			if loaded.Volume <= 0 || loaded.Volume > 1 {
				loaded.Volume = 0.8
			}
			if loaded.Repeat == "" {
				loaded.Repeat = RepeatAll
			}
			st.state = loaded
		}
	}
	return st, nil
}

func (s *Store) CoversDir() string { return filepath.Join(s.dataDir, "covers") }
func (s *Store) CacheDir() string  { return filepath.Join(s.dataDir, "cache") }

func (s *Store) saveLocked() error {
	b, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func newID(prefix string) string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("%s-%s", prefix, hex.EncodeToString(b[:]))
}

// Snapshot returns copies of folders, tracks (with Favorites/CustomLyrics applied), playlists, and prefs.
func (s *Store) Snapshot(coverURLFn func(key string) string) (folders []string, tracks []Track, playlists []Playlist, vol float64, shuffle bool, repeat, lastTrackID string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	folders = slices.Clone(s.state.Folders)
	tracks = make([]Track, len(s.state.Tracks))
	for i, tr := range s.state.Tracks {
		if lrc, ok := s.state.CustomLyrics[tr.ID]; ok && strings.TrimSpace(lrc) != "" {
			tr.Lyrics = lrc
		}
		tr.Favorite = s.state.Favorites[tr.ID]
		if tr.CoverKey != "" && coverURLFn != nil {
			tr.CoverURL = coverURLFn(tr.CoverKey)
		}
		tracks[i] = tr
	}
	playlists = make([]Playlist, len(s.state.Playlists))
	for i, pl := range s.state.Playlists {
		pl.TrackIDs = slices.Clone(pl.TrackIDs)
		playlists[i] = pl
	}
	return folders, tracks, playlists, s.state.Volume, s.state.Shuffle, s.state.Repeat, s.state.LastTrackID
}

// TrackByID finds a single track with custom lyrics, favorite status, and cover URL applied.
func (s *Store) TrackByID(id string, coverURLFn func(key string) string) (Track, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, tr := range s.state.Tracks {
		if tr.ID == id {
			if lrc, ok := s.state.CustomLyrics[tr.ID]; ok && strings.TrimSpace(lrc) != "" {
				tr.Lyrics = lrc
			}
			tr.Favorite = s.state.Favorites[tr.ID]
			if tr.CoverKey != "" && coverURLFn != nil {
				tr.CoverURL = coverURLFn(tr.CoverKey)
			}
			return tr, true
		}
	}
	return Track{}, false
}

func (s *Store) Folders() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.state.Folders)
}

func (s *Store) AddFolder(dir string) ([]string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return nil, errors.New("folder path is required")
	}
	if strings.HasPrefix(dir, "~/") || dir == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(abs)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("folder does not exist: %s", abs)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.Contains(s.state.Folders, abs) {
		s.state.Folders = append(s.state.Folders, abs)
		if err := s.saveLocked(); err != nil {
			return nil, err
		}
	}
	return slices.Clone(s.state.Folders), nil
}

func (s *Store) RemoveFolder(dir string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Folders = slices.DeleteFunc(s.state.Folders, func(f string) bool { return f == dir })
	s.state.Tracks = slices.DeleteFunc(s.state.Tracks, func(tr Track) bool {
		return tr.Source == "local" && isWithinDir(tr.Path, dir)
	})
	s.pruneTrackRefsLocked()
	if err := s.saveLocked(); err != nil {
		return nil, err
	}
	return slices.Clone(s.state.Folders), nil
}

func isWithinDir(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// ReplaceLocalTracks replaces local library tracks while preserving URL tracks, favorites, playlists, and custom lyrics.
func (s *Store) ReplaceLocalTracks(localTracks []Track) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var next []Track
	for _, tr := range s.state.Tracks {
		if tr.Source != "local" {
			next = append(next, tr)
		}
	}
	next = append(next, localTracks...)
	s.state.Tracks = next
	s.pruneTrackRefsLocked()
	return s.saveLocked()
}

// AddTracks appends tracks (deduplicated by ID), returning added count.
func (s *Store) AddTracks(tracks []Track) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing := make(map[string]int, len(s.state.Tracks))
	for i, tr := range s.state.Tracks {
		existing[tr.ID] = i
	}
	added := 0
	for _, tr := range tracks {
		if idx, ok := existing[tr.ID]; ok {
			s.state.Tracks[idx] = tr
			continue
		}
		existing[tr.ID] = len(s.state.Tracks)
		s.state.Tracks = append(s.state.Tracks, tr)
		added++
	}
	if err := s.saveLocked(); err != nil {
		return 0, err
	}
	return added, nil
}

func (s *Store) RemoveTrack(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Tracks = slices.DeleteFunc(s.state.Tracks, func(tr Track) bool { return tr.ID == id })
	delete(s.state.Favorites, id)
	delete(s.state.CustomLyrics, id)
	s.pruneTrackRefsLocked()
	return s.saveLocked()
}

func (s *Store) pruneTrackRefsLocked() {
	valid := make(map[string]bool, len(s.state.Tracks))
	for _, tr := range s.state.Tracks {
		valid[tr.ID] = true
	}
	for i := range s.state.Playlists {
		s.state.Playlists[i].TrackIDs = slices.DeleteFunc(s.state.Playlists[i].TrackIDs, func(id string) bool {
			return !valid[id]
		})
	}
}

func (s *Store) SetPlaybackPrefs(volume float64, shuffle bool, repeat, lastTrackID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if volume >= 0 && volume <= 1 {
		s.state.Volume = volume
	}
	s.state.Shuffle = shuffle
	if repeat == "off" || repeat == "all" || repeat == "one" {
		s.state.Repeat = repeat
	}
	if lastTrackID != "" {
		s.state.LastTrackID = lastTrackID
	}
	return s.saveLocked()
}

func (s *Store) ToggleFavorite(trackID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := !s.state.Favorites[trackID]
	if next {
		s.state.Favorites[trackID] = true
	} else {
		delete(s.state.Favorites, trackID)
	}
	return next, s.saveLocked()
}

func (s *Store) SaveLyrics(trackID, lrc string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	lrc = strings.TrimPrefix(lrc, "\ufeff")
	if strings.TrimSpace(lrc) == "" {
		delete(s.state.CustomLyrics, trackID)
	} else {
		s.state.CustomLyrics[trackID] = lrc
	}
	return s.saveLocked()
}

// HasCustomLyrics reports whether trackID has a non-empty user/custom lyrics override.
func (s *Store) HasCustomLyrics(trackID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return strings.TrimSpace(s.state.CustomLyrics[trackID]) != ""
}

// SetTrackLyrics updates a track's stored Lyrics (optionally clearing any CustomLyrics override) and persists the store.
func (s *Store) SetTrackLyrics(trackID, lrc string, clearCustom bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	lrc = strings.TrimPrefix(lrc, "\ufeff")
	changed := false
	if clearCustom {
		if _, ok := s.state.CustomLyrics[trackID]; ok {
			delete(s.state.CustomLyrics, trackID)
			changed = true
		}
	}
	for i := range s.state.Tracks {
		if s.state.Tracks[i].ID == trackID {
			if s.state.Tracks[i].Lyrics != lrc {
				s.state.Tracks[i].Lyrics = lrc
				changed = true
			}
			break
		}
	}
	if !changed {
		return false
	}
	_ = s.saveLocked()
	return true
}

// SetTrackCover updates a track's CoverKey when it changed and persists the store.
func (s *Store) SetTrackCover(trackID, coverKey string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.state.Tracks {
		if s.state.Tracks[i].ID == trackID {
			if s.state.Tracks[i].CoverKey == coverKey {
				return false
			}
			s.state.Tracks[i].CoverKey = coverKey
			_ = s.saveLocked()
			return true
		}
	}
	return false
}

func (s *Store) CreatePlaylist(name string, trackIDs []string) (Playlist, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Playlist{}, errors.New("playlist name is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	pl := Playlist{
		ID:        newID("pl"),
		Name:      name,
		TrackIDs:  slices.Clone(trackIDs),
		CreatedAt: time.Now().UnixMilli(),
	}
	s.state.Playlists = append(s.state.Playlists, pl)
	if err := s.saveLocked(); err != nil {
		return Playlist{}, err
	}
	return pl, nil
}

func (s *Store) RenamePlaylist(id, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("playlist name is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.state.Playlists {
		if s.state.Playlists[i].ID == id {
			s.state.Playlists[i].Name = name
			return s.saveLocked()
		}
	}
	return fmt.Errorf("playlist %q not found", id)
}

func (s *Store) DeletePlaylist(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Playlists = slices.DeleteFunc(s.state.Playlists, func(pl Playlist) bool { return pl.ID == id })
	return s.saveLocked()
}

func (s *Store) AddTrackToPlaylist(playlistID, trackID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.state.Playlists {
		if s.state.Playlists[i].ID == playlistID {
			if !slices.Contains(s.state.Playlists[i].TrackIDs, trackID) {
				s.state.Playlists[i].TrackIDs = append(s.state.Playlists[i].TrackIDs, trackID)
				return s.saveLocked()
			}
			return nil
		}
	}
	return fmt.Errorf("playlist %q not found", playlistID)
}

func (s *Store) RemoveTrackFromPlaylist(playlistID, trackID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.state.Playlists {
		if s.state.Playlists[i].ID == playlistID {
			s.state.Playlists[i].TrackIDs = slices.DeleteFunc(s.state.Playlists[i].TrackIDs, func(id string) bool { return id == trackID })
			return s.saveLocked()
		}
	}
	return fmt.Errorf("playlist %q not found", playlistID)
}
