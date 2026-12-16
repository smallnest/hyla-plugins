package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dhowden/tag"
	"github.com/egoist/mygo/audio"
)

var supportedAudioExts = map[string]bool{
	".mp3":  true,
	".flac": true,
	".m4a":  true,
	".aac":  true,
	".ogg":  true,
	".wav":  true,
}

func trackIDForLocal(path string) string {
	sum := sha256.Sum256([]byte("local:" + path))
	return "loc-" + hex.EncodeToString(sum[:8])
}

func trackIDForURL(rawURL string) string {
	sum := sha256.Sum256([]byte("url:" + rawURL))
	return "url-" + hex.EncodeToString(sum[:8])
}

// ScanFolders walks folders recursively, extracting metadata, durations, sidecar LRC lyrics, and cover art.
func ScanFolders(ctx context.Context, folders []string, coversDir string) []Track {
	if coversDir != "" {
		_ = os.MkdirAll(coversDir, 0o755)
	}
	seen := make(map[string]bool)
	var tracks []Track
	now := time.Now().UnixMilli()

	for _, root := range folders {
		if ctx.Err() != nil {
			break
		}
		if strings.TrimSpace(root) == "" {
			continue
		}
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil || d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(d.Name()))
			if !supportedAudioExts[ext] {
				return nil
			}
			abs, err := filepath.Abs(p)
			if err != nil {
				abs = p
			}
			if seen[abs] {
				return nil
			}
			seen[abs] = true
			tr := ReadTrackFile(abs, coversDir, now)
			tracks = append(tracks, tr)
			return nil
		})
	}

	sortTracks(tracks)
	return tracks
}

// ReadTrackFile extracts audio tags, duration, cover art, and sidecar lyrics for one local audio file.
func ReadTrackFile(absPath, coversDir string, addedAt int64) Track {
	base := filepath.Base(absPath)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	tr := Track{
		ID:      trackIDForLocal(absPath),
		Title:   stem,
		Artist:  "Unknown Artist",
		Album:   "Unknown Album",
		Path:    absPath,
		Source:  "local",
		AddedAt: addedAt,
	}

	f, err := os.Open(absPath)
	if err == nil {
		defer f.Close()
		if meta, terr := tag.ReadFrom(f); terr == nil && meta != nil {
			if t := strings.TrimSpace(meta.Title()); t != "" {
				tr.Title = t
			}
			if a := strings.TrimSpace(meta.Artist()); a != "" {
				tr.Artist = a
			}
			if al := strings.TrimSpace(meta.Album()); al != "" {
				tr.Album = al
			}
			if aa := strings.TrimSpace(meta.AlbumArtist()); aa != "" {
				tr.AlbumArtist = aa
			}
			tr.TrackNum, _ = meta.Track()
			tr.Year = meta.Year()
			if lyr := strings.TrimSpace(meta.Lyrics()); lyr != "" {
				tr.Lyrics = lyr
			}
			if pic := meta.Picture(); pic != nil && len(pic.Data) > 0 && coversDir != "" {
				tr.CoverKey = saveCoverBytes(coversDir, pic.Data, pic.Ext, pic.MIMEType)
			}
		}
		if _, serr := f.Seek(0, 0); serr == nil {
			if dec, _, derr := audio.NewDecoder(f); derr == nil && dec != nil {
				if frames := dec.Len(); frames > 0 && dec.SampleRate() > 0 {
					tr.DurationMS = frames * 1000 / int64(dec.SampleRate())
				}
			}
		}
	}

	if tr.Lyrics == "" {
		tr.Lyrics = LoadSidecarLRC(absPath)
	}
	return tr
}

// ExtractCoverFromFile reads embedded cover art from audioPath, saves it to coversDir, and returns the CoverKey.
func ExtractCoverFromFile(audioPath, coversDir string) string {
	if strings.TrimSpace(audioPath) == "" || strings.TrimSpace(coversDir) == "" {
		return ""
	}
	f, err := os.Open(audioPath)
	if err != nil {
		return ""
	}
	defer f.Close()
	meta, err := tag.ReadFrom(f)
	if err != nil || meta == nil {
		return ""
	}
	pic := meta.Picture()
	if pic == nil || len(pic.Data) == 0 {
		return ""
	}
	return saveCoverBytes(coversDir, pic.Data, pic.Ext, pic.MIMEType)
}

func saveCoverBytes(coversDir string, data []byte, ext, mimeType string) string {
	_ = os.MkdirAll(coversDir, 0o755)
	sum := sha256.Sum256(data)
	e := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ext), "."))
	switch e {
	case "png", "webp", "gif", "jpg", "jpeg":
	default:
		switch strings.ToLower(strings.TrimSpace(mimeType)) {
		case "image/png":
			e = "png"
		case "image/webp":
			e = "webp"
		case "image/gif":
			e = "gif"
		case "image/jpeg", "image/jpg":
			e = "jpg"
		default:
			switch http.DetectContentType(data) {
			case "image/png":
				e = "png"
			case "image/webp":
				e = "webp"
			case "image/gif":
				e = "gif"
			default:
				e = "jpg"
			}
		}
	}
	if e == "jpeg" {
		e = "jpg"
	}
	name := hex.EncodeToString(sum[:12]) + "." + e
	dst := filepath.Join(coversDir, name)
	if _, err := os.Stat(dst); err != nil {
		_ = os.WriteFile(dst, data, 0o644)
	}
	return name
}

// BuildURLTrack constructs a Track entry for an HTTP/HTTPS audio URL.
func BuildURLTrack(rawURL, title, artist, album string) Track {
	u, _ := url.Parse(rawURL)
	if strings.TrimSpace(title) == "" {
		if u != nil {
			base := filepath.Base(u.Path)
			if base != "" && base != "/" && base != "." {
				title = strings.TrimSuffix(base, filepath.Ext(base))
			}
		}
		if strings.TrimSpace(title) == "" {
			title = rawURL
		}
	}
	if strings.TrimSpace(artist) == "" {
		artist = "Stream"
	}
	if strings.TrimSpace(album) == "" {
		album = "Web Streams"
	}
	return Track{
		ID:      trackIDForURL(rawURL),
		Title:   strings.TrimSpace(title),
		Artist:  strings.TrimSpace(artist),
		Album:   strings.TrimSpace(album),
		URL:     rawURL,
		Source:  "url",
		AddedAt: time.Now().UnixMilli(),
	}
}

// M3UEntry represents one parsed entry from an .m3u / .m3u8 playlist.
type M3UEntry struct {
	Title      string
	DurationMS int64
	Target     string
}

// ParseM3U parses an M3U playlist body and resolves relative paths against baseDir.
func ParseM3U(raw, baseDir string) []M3UEntry {
	raw = strings.TrimPrefix(raw, "\ufeff")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	var out []M3UEntry
	var pendingTitle string
	var pendingDur int64

	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#EXTINF:") {
			rest := strings.TrimPrefix(line, "#EXTINF:")
			if durStr, title, ok := strings.Cut(rest, ","); ok {
				if sec, err := strconv.ParseFloat(strings.TrimSpace(durStr), 64); err == nil && sec > 0 {
					pendingDur = int64(sec * 1000)
				}
				pendingTitle = strings.TrimSpace(title)
			}
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		target := line
		if !strings.HasPrefix(strings.ToLower(target), "http://") &&
			!strings.HasPrefix(strings.ToLower(target), "https://") &&
			!filepath.IsAbs(target) && baseDir != "" {
			target = filepath.Join(baseDir, target)
		}
		out = append(out, M3UEntry{
			Title:      pendingTitle,
			DurationMS: pendingDur,
			Target:     target,
		})
		pendingTitle = ""
		pendingDur = 0
	}
	return out
}

// BuildAlbums groups tracks into albums sorted alphabetically.
func BuildAlbums(tracks []Track) []AlbumSummary {
	type bucket struct {
		summary AlbumSummary
		tracks  []Track
	}
	byKey := make(map[string]*bucket)
	for _, tr := range tracks {
		alName := strings.TrimSpace(tr.Album)
		if alName == "" {
			alName = "Unknown Album"
		}
		artist := strings.TrimSpace(tr.AlbumArtist)
		if artist == "" {
			artist = strings.TrimSpace(tr.Artist)
		}
		if artist == "" {
			artist = "Unknown Artist"
		}
		key := strings.ToLower(alName + "\x00" + artist)
		b, ok := byKey[key]
		if !ok {
			sum := sha256.Sum256([]byte(key))
			b = &bucket{
				summary: AlbumSummary{
					ID:       "alb-" + hex.EncodeToString(sum[:6]),
					Name:     alName,
					Artist:   artist,
					Year:     tr.Year,
					CoverKey: tr.CoverKey,
					CoverURL: tr.CoverURL,
				},
			}
			byKey[key] = b
		}
		if b.summary.CoverKey == "" && tr.CoverKey != "" {
			b.summary.CoverKey = tr.CoverKey
			b.summary.CoverURL = tr.CoverURL
		}
		if b.summary.Year == 0 && tr.Year > 0 {
			b.summary.Year = tr.Year
		}
		b.summary.TotalDurationMS += tr.DurationMS
		b.tracks = append(b.tracks, tr)
	}

	albums := make([]AlbumSummary, 0, len(byKey))
	for _, b := range byKey {
		sortTracks(b.tracks)
		ids := make([]string, len(b.tracks))
		for i, tr := range b.tracks {
			ids[i] = tr.ID
		}
		b.summary.TrackIDs = ids
		b.summary.TrackCount = len(ids)
		albums = append(albums, b.summary)
	}
	sort.Slice(albums, func(i, j int) bool {
		if albums[i].Name != albums[j].Name {
			return strings.ToLower(albums[i].Name) < strings.ToLower(albums[j].Name)
		}
		return strings.ToLower(albums[i].Artist) < strings.ToLower(albums[j].Artist)
	})
	return albums
}

func sortTracks(tracks []Track) {
	slices.SortFunc(tracks, func(a, b Track) int {
		if c := strings.Compare(strings.ToLower(a.Album), strings.ToLower(b.Album)); c != 0 {
			return c
		}
		if a.TrackNum != b.TrackNum {
			if a.TrackNum == 0 {
				return 1
			}
			if b.TrackNum == 0 {
				return -1
			}
			return a.TrackNum - b.TrackNum
		}
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
}
