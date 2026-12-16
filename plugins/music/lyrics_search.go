package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ErrLyricsNotFound indicates no synced LRC lyrics matched the track across providers.
var ErrLyricsNotFound = errors.New("lyrics not found")

// LyricsSearchResult holds downloaded synced LRC lyrics and the provider name.
type LyricsSearchResult struct {
	LRC    string `json:"lrc"`
	Source string `json:"source"`
}

// LyricsFetcher searches public lyrics providers (LRCLIB, NetEase fallback) for synced LRC.
type LyricsFetcher struct {
	httpClient  *http.Client
	lrclibBase  string
	neteaseBase string
}

// NewLyricsFetcher creates a LyricsFetcher with sensible timeouts and default endpoints.
func NewLyricsFetcher(client *http.Client) *LyricsFetcher {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &LyricsFetcher{
		httpClient:  client,
		lrclibBase:  "https://lrclib.net",
		neteaseBase: "https://music.163.com",
	}
}

type trackQuery struct {
	title       string
	cleanTitle  string
	artist      string
	album       string
	durationSec float64
	alt         *trackQuery
}

var (
	leadingTrackNumRe  = regexp.MustCompile(`^(?:\d{1,2}-\d{1,2}\s*[-._)]?\s*|\d{1,3}\s*[-._)]\s*)`)
	trailingBracketRe  = regexp.MustCompile(`\s*[\(\[（【]([^()\[\]（）【】]+)[\)\]）】]\s*$`)
	trailingSquareRe   = regexp.MustCompile(`^(.*?)\s*[\[【]([^\[\]【】]+)[\]】]\s*$`)
	editionKeywordRe   = regexp.MustCompile(`(?i)(?:\b(?:remaster(?:ed)?|live|official\s*(?:video|audio|mv|lyric)?|mv|flac|mp3|aac|alac|wav|hi-?res|320\s*kbps|kbps|feat\.?|ft\.?|explicit|radio\s*edit|deluxe|bonus\s*track|acoustic|mono|stereo|version|ver\.?|mix|edit|instrumental|hq|sq|remix|cover|dj)\b|原唱|翻唱|女版|男版|深情版|烟嗓|现场|伴奏|纯音乐)`)
	multiSpaceRe       = regexp.MustCompile(`\s+`)
	nonWordSplitRe     = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

func hasHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func splitTrailingSquareBracket(s string) (base, inner string, ok bool) {
	m := trailingSquareRe.FindStringSubmatch(strings.TrimSpace(s))
	if len(m) != 3 {
		return "", "", false
	}
	base = strings.TrimSpace(m[1])
	inner = strings.TrimSpace(m[2])
	if base == "" || inner == "" {
		return "", "", false
	}
	return base, inner, true
}

func isPlaceholderArtist(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "unknown artist", "未知歌手", "不明なアーティスト", "stream", "various artists":
		return true
	default:
		return false
	}
}

func isPlaceholderAlbum(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "unknown album", "未知专辑", "不明なアルバム", "web streams":
		return true
	default:
		return false
	}
}

func looksLikeRawURL(s string) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://")
}

func stripTrailingEditionTags(title string) string {
	cur := strings.TrimSpace(title)
	for cur != "" {
		m := trailingBracketRe.FindStringSubmatchIndex(cur)
		if m == nil {
			break
		}
		inner := strings.TrimSpace(cur[m[2]:m[3]])
		if !editionKeywordRe.MatchString(inner) {
			break
		}
		next := strings.TrimSpace(cur[:m[0]])
		if next == "" {
			break
		}
		cur = next
	}
	return cur
}

func normalizeTrackQuery(tr Track) trackQuery {
	rawTitle := strings.TrimSpace(tr.Title)
	if rawTitle == "" || looksLikeRawURL(rawTitle) {
		return trackQuery{}
	}

	artist := strings.TrimSpace(tr.Artist)
	if isPlaceholderArtist(artist) {
		artist = ""
	}
	album := strings.TrimSpace(tr.Album)
	if isPlaceholderAlbum(album) {
		album = ""
	}

	title := leadingTrackNumRe.ReplaceAllString(rawTitle, "")
	title = strings.TrimSpace(title)
	if title == "" {
		title = rawTitle
	}

	var alt *trackQuery
	if artist == "" {
		for _, sep := range []string{" - ", " — ", " – "} {
			if left, right, ok := strings.Cut(title, sep); ok {
				l := strings.TrimSpace(left)
				r := strings.TrimSpace(right)
				if l != "" && r != "" {
					if base, inner, hasSq := splitTrailingSquareBracket(r); hasSq {
						if editionKeywordRe.MatchString(inner) {
							artist = l
							title = base
							alt = &trackQuery{title: l, artist: base}
						} else {
							if album == "" {
								album = inner
							}
							title = l
							artist = base
							alt = &trackQuery{title: base, artist: l}
						}
					} else {
						artist = l
						title = r
						alt = &trackQuery{title: l, artist: r}
					}
					break
				}
			}
		}
	}

	cleanTitle := stripTrailingEditionTags(title)
	if cleanTitle == "" || looksLikeRawURL(cleanTitle) {
		return trackQuery{}
	}

	var durSec float64
	if tr.DurationMS > 0 {
		durSec = float64(tr.DurationMS) / 1000.0
	}
	if alt != nil {
		alt.cleanTitle = stripTrailingEditionTags(alt.title)
		alt.album = album
		alt.durationSec = durSec
	}
	return trackQuery{
		title:       title,
		cleanTitle:  cleanTitle,
		artist:      artist,
		album:       album,
		durationSec: durSec,
		alt:         alt,
	}
}

func normalizeMatchText(s string) string {
	s = strings.TrimSpace(s)
	s = strings.NewReplacer(
		"\u3000", " ",
		"（", "(",
		"）", ")",
		"【", "[",
		"】", "]",
		"’", "'",
		"‘", "'",
		"“", "\"",
		"”", "\"",
	).Replace(s)
	s = strings.ToLower(s)
	s = multiSpaceRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func splitTokens(s string) []string {
	parts := nonWordSplitRe.Split(normalizeMatchText(s), -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func tokenOverlapRatio(a, b string) float64 {
	ta := splitTokens(a)
	tb := splitTokens(b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	setB := make(map[string]bool, len(tb))
	for _, tok := range tb {
		setB[tok] = true
	}
	matched := 0
	seenA := make(map[string]bool, len(ta))
	for _, tok := range ta {
		if seenA[tok] {
			continue
		}
		seenA[tok] = true
		if setB[tok] {
			matched++
		}
	}
	denom := max(len(seenA), len(setB))
	if denom == 0 {
		return 0
	}
	return float64(matched) / float64(denom)
}

func scoreLyricCandidate(q trackQuery, candTitle, candArtist, candAlbum string, candDurSec float64) int {
	best := scoreSingleCandidate(q, candTitle, candArtist, candAlbum, candDurSec)
	if q.alt != nil {
		if altScore := scoreSingleCandidate(*q.alt, candTitle, candArtist, candAlbum, candDurSec); altScore > best {
			best = altScore
		}
	}
	return best
}

func scoreSingleCandidate(q trackQuery, candTitle, candArtist, candAlbum string, candDurSec float64) int {
	nCandTitle := normalizeMatchText(candTitle)
	if nCandTitle == "" {
		return -1
	}
	nCandClean := normalizeMatchText(stripTrailingEditionTags(candTitle))
	nTitle := normalizeMatchText(q.title)
	nClean := normalizeMatchText(q.cleanTitle)
	if nClean == "" {
		nClean = nTitle
	}
	compactCand := strings.ReplaceAll(nCandTitle, " ", "")
	compactTitle := strings.ReplaceAll(nTitle, " ", "")
	compactClean := strings.ReplaceAll(nClean, " ", "")

	titleScore := -1
	switch {
	case nCandTitle == nTitle || nCandTitle == nClean:
		titleScore = 60
	case compactCand != "" && (compactCand == compactTitle || compactCand == compactClean):
		titleScore = 55
	case nCandClean != "" && (nCandClean == nTitle || nCandClean == nClean):
		titleScore = 50
	case len([]rune(nClean)) >= 2 && len([]rune(nCandTitle)) >= 2 && (strings.Contains(nCandTitle, nClean) || strings.Contains(nClean, nCandTitle)):
		titleScore = 30
	case tokenOverlapRatio(nClean, nCandTitle) >= 0.6:
		titleScore = 20
	}
	if titleScore < 0 {
		return -1
	}

	score := titleScore

	nQueryArtist := normalizeMatchText(q.artist)
	nCandArtist := normalizeMatchText(candArtist)
	if nQueryArtist != "" {
		switch {
		case nCandArtist == nQueryArtist:
			score += 35
		case len([]rune(nQueryArtist)) >= 2 && len([]rune(nCandArtist)) >= 2 && (strings.Contains(nCandArtist, nQueryArtist) || strings.Contains(nQueryArtist, nCandArtist)):
			score += 22
		default:
			score -= 25
		}
	}

	if q.durationSec > 0 && candDurSec > 0 {
		diff := math.Abs(q.durationSec - candDurSec)
		switch {
		case diff <= 2:
			score += 25
		case diff <= 5:
			score += 15
		case diff <= 12:
			score += 5
		case diff <= 25:
			score -= 10
		default:
			score -= 35
		}
	}

	nQueryAlbum := normalizeMatchText(q.album)
	nCandAlbum := normalizeMatchText(candAlbum)
	if nQueryAlbum != "" && nCandAlbum != "" {
		if nCandAlbum == nQueryAlbum || (len([]rune(nQueryAlbum)) >= 2 && strings.Contains(nCandAlbum, nQueryAlbum)) {
			score += 10
		}
	}

	minScore := 55
	if nQueryArtist != "" {
		minScore = 50
	}
	if score < minScore {
		return -1
	}
	return score
}

func providerSubContext(ctx context.Context, maxDur time.Duration) (context.Context, context.CancelFunc) {
	if deadline, ok := ctx.Deadline(); ok {
		if time.Until(deadline) <= maxDur {
			return ctx, func() {}
		}
	}
	return context.WithTimeout(ctx, maxDur)
}

// Fetch searches LRCLIB and NetEase Cloud Music for synced LRC lyrics.
// Tracks containing Han characters try NetEase first, while others try LRCLIB first.
func (f *LyricsFetcher) Fetch(ctx context.Context, tr Track) (LyricsSearchResult, error) {
	if f == nil || f.httpClient == nil {
		return LyricsSearchResult{}, ErrLyricsNotFound
	}
	q := normalizeTrackQuery(tr)
	if q.title == "" && q.cleanTitle == "" {
		return LyricsSearchResult{}, ErrLyricsNotFound
	}

	preferNetEase := hasHan(q.title) || hasHan(q.artist)
	if preferNetEase {
		firstCtx, cancel := providerSubContext(ctx, 7*time.Second)
		res, ok := f.fetchNetEase(firstCtx, q)
		cancel()
		if ok {
			return res, nil
		}
		if ctx.Err() != nil {
			return LyricsSearchResult{}, ctx.Err()
		}
		if res, ok := f.fetchLRCLIB(ctx, q); ok {
			return res, nil
		}
		if ctx.Err() != nil {
			return LyricsSearchResult{}, ctx.Err()
		}
		return LyricsSearchResult{}, ErrLyricsNotFound
	}

	firstCtx, cancel := providerSubContext(ctx, 7*time.Second)
	res, ok := f.fetchLRCLIB(firstCtx, q)
	cancel()
	if ok {
		return res, nil
	}
	if ctx.Err() != nil {
		return LyricsSearchResult{}, ctx.Err()
	}

	if res, ok := f.fetchNetEase(ctx, q); ok {
		return res, nil
	}
	if ctx.Err() != nil {
		return LyricsSearchResult{}, ctx.Err()
	}

	return LyricsSearchResult{}, ErrLyricsNotFound
}

type lrclibEntry struct {
	TrackName    string  `json:"trackName"`
	ArtistName   string  `json:"artistName"`
	AlbumName    string  `json:"albumName"`
	Duration     float64 `json:"duration"`
	Instrumental bool    `json:"instrumental"`
	SyncedLyrics string  `json:"syncedLyrics"`
}

func (f *LyricsFetcher) fetchLRCLIB(ctx context.Context, q trackQuery) (LyricsSearchResult, bool) {
	base := strings.TrimRight(f.lrclibBase, "/")
	if base == "" {
		return LyricsSearchResult{}, false
	}

	tryGet := func(title, artist string) (LyricsSearchResult, int, bool) {
		if artist == "" || title == "" {
			return LyricsSearchResult{}, 0, false
		}
		params := url.Values{}
		params.Set("track_name", title)
		params.Set("artist_name", artist)
		if q.album != "" {
			params.Set("album_name", q.album)
		}
		if q.durationSec > 0 {
			params.Set("duration", strconv.Itoa(int(math.Round(q.durationSec))))
		}
		entry, status, ok := f.getLRCLIBSingle(ctx, base+"/api/get?"+params.Encode())
		if ok && !entry.Instrumental && len(ParseLRC(entry.SyncedLyrics)) > 0 {
			if q.durationSec <= 0 || entry.Duration <= 0 || math.Abs(q.durationSec-entry.Duration) <= 25 {
				return LyricsSearchResult{LRC: entry.SyncedLyrics, Source: "lrclib"}, status, true
			}
		}
		return LyricsSearchResult{}, status, false
	}

	if res, status, ok := tryGet(q.title, q.artist); ok {
		return res, true
	} else if status == http.StatusNotFound && ctx.Err() == nil && q.alt != nil {
		if res, _, ok := tryGet(q.alt.title, q.alt.artist); ok {
			return res, true
		}
	}
	if ctx.Err() != nil {
		return LyricsSearchResult{}, false
	}

	searchTitles := []string{q.title}
	if q.cleanTitle != "" && q.cleanTitle != q.title {
		searchTitles = append(searchTitles, q.cleanTitle)
	}

	for _, title := range searchTitles {
		if title == "" {
			continue
		}
		pq := url.Values{}
		if q.artist != "" {
			pq.Set("q", title+" "+q.artist)
		} else {
			pq.Set("q", title)
		}
		entries, ok := f.getLRCLIBSearch(ctx, base+"/api/search?"+pq.Encode())
		if !ok {
			if ctx.Err() != nil {
				return LyricsSearchResult{}, false
			}
			continue
		}
		if best, found := pickBestLRCLIBEntry(q, entries); found {
			return LyricsSearchResult{LRC: best.SyncedLyrics, Source: "lrclib"}, true
		}
	}
	return LyricsSearchResult{}, false
}

func pickBestLRCLIBEntry(q trackQuery, entries []lrclibEntry) (lrclibEntry, bool) {
	bestScore := -1
	var best lrclibEntry
	for _, ent := range entries {
		if ent.Instrumental || len(ParseLRC(ent.SyncedLyrics)) == 0 {
			continue
		}
		sc := scoreLyricCandidate(q, ent.TrackName, ent.ArtistName, ent.AlbumName, ent.Duration)
		if sc > bestScore {
			bestScore = sc
			best = ent
		}
	}
	return best, bestScore >= 0
}

func (f *LyricsFetcher) doJSONGet(ctx context.Context, rawURL string, headers map[string]string, dst any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := f.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, err
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return resp.StatusCode, err
	}
	return resp.StatusCode, nil
}

func (f *LyricsFetcher) getLRCLIBSingle(ctx context.Context, rawURL string) (lrclibEntry, int, bool) {
	var ent lrclibEntry
	headers := map[string]string{
		"User-Agent": "hyla-music/1.0 (https://github.com/smallnest/hyla-plugins)",
	}
	status, err := f.doJSONGet(ctx, rawURL, headers, &ent)
	return ent, status, err == nil
}

func (f *LyricsFetcher) getLRCLIBSearch(ctx context.Context, rawURL string) ([]lrclibEntry, bool) {
	var list []lrclibEntry
	headers := map[string]string{
		"User-Agent": "hyla-music/1.0 (https://github.com/smallnest/hyla-plugins)",
	}
	_, err := f.doJSONGet(ctx, rawURL, headers, &list)
	return list, err == nil
}

type neteaseSearchResponse struct {
	Result struct {
		Songs []neteaseSong `json:"songs"`
	} `json:"result"`
}

type neteaseSong struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Duration int64  `json:"duration"`
	Artists  []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Album struct {
		Name string `json:"name"`
	} `json:"album"`
}

type neteaseLyricResponse struct {
	Code int `json:"code"`
	LRC  struct {
		Lyric string `json:"lyric"`
	} `json:"lrc"`
	TLyric struct {
		Lyric string `json:"lyric"`
	} `json:"tlyric"`
}

func (f *LyricsFetcher) fetchNetEase(ctx context.Context, q trackQuery) (LyricsSearchResult, bool) {
	base := strings.TrimRight(f.neteaseBase, "/")
	if base == "" {
		return LyricsSearchResult{}, false
	}

	title := q.cleanTitle
	if title == "" {
		title = q.title
	}
	searchText := title
	if q.artist != "" {
		searchText = title + " " + q.artist
	}

	params := url.Values{}
	params.Set("s", searchText)
	params.Set("type", "1")
	params.Set("limit", "5")

	headers := map[string]string{
		"User-Agent": "Mozilla/5.0",
		"Referer":    "https://music.163.com/",
	}

	var searchResp neteaseSearchResponse
	if _, err := f.doJSONGet(ctx, base+"/api/search/get/web?"+params.Encode(), headers, &searchResp); err != nil {
		return LyricsSearchResult{}, false
	}

	type scoredSong struct {
		id    int64
		score int
	}
	var candidates []scoredSong
	for _, s := range searchResp.Result.Songs {
		var artists []string
		for _, a := range s.Artists {
			if name := strings.TrimSpace(a.Name); name != "" {
				artists = append(artists, name)
			}
		}
		artistJoined := strings.Join(artists, ", ")
		sc := scoreLyricCandidate(q, s.Name, artistJoined, s.Album.Name, float64(s.Duration)/1000.0)
		if sc >= 0 {
			candidates = append(candidates, scoredSong{id: s.ID, score: sc})
		}
	}
	if len(candidates) == 0 {
		return LyricsSearchResult{}, false
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	limit := min(len(candidates), 3)
	for _, cand := range candidates[:limit] {
		if ctx.Err() != nil {
			return LyricsSearchResult{}, false
		}
		lp := url.Values{}
		lp.Set("id", strconv.FormatInt(cand.id, 10))
		lp.Set("lv", "1")
		lp.Set("tv", "1")

		var lyrResp neteaseLyricResponse
		if _, err := f.doJSONGet(ctx, base+"/api/song/lyric?"+lp.Encode(), headers, &lyrResp); err != nil {
			continue
		}
		if len(ParseLRC(lyrResp.LRC.Lyric)) == 0 {
			continue
		}
		merged := mergeBilingualLRC(lyrResp.LRC.Lyric, lyrResp.TLyric.Lyric)
		return LyricsSearchResult{LRC: merged, Source: "netease"}, true
	}
	return LyricsSearchResult{}, false
}

// mergeBilingualLRC aligns translation lines within ±50ms to original LRC lines so ParseLRC merges them.
func mergeBilingualLRC(origLRC, transLRC string) string {
	origLines := ParseLRC(origLRC)
	if len(origLines) == 0 {
		return origLRC
	}
	transLines := ParseLRC(transLRC)
	if len(transLines) == 0 {
		return origLRC
	}

	matched := make([]string, len(origLines))
	usedTrans := make([]bool, len(transLines))
	anyMatched := false

	for i, orig := range origLines {
		bestIdx := -1
		bestDiff := int64(51)
		for j, tr := range transLines {
			if usedTrans[j] {
				continue
			}
			diff := orig.AtMS - tr.AtMS
			if diff < 0 {
				diff = -diff
			}
			if diff <= 50 && diff < bestDiff {
				bestDiff = diff
				bestIdx = j
			}
		}
		if bestIdx >= 0 {
			usedTrans[bestIdx] = true
			if transLines[bestIdx].Text != "" && transLines[bestIdx].Text != orig.Text {
				matched[i] = transLines[bestIdx].Text
				anyMatched = true
			}
		}
	}

	if !anyMatched {
		return origLRC
	}

	var b strings.Builder
	for i, orig := range origLines {
		ts := formatLRCTimestamp(orig.AtMS)
		b.WriteString(ts)
		b.WriteString(orig.Text)
		b.WriteByte('\n')
		trText := matched[i]
		if trText == "" {
			trText = orig.Translation
		}
		if trText != "" {
			b.WriteString(ts)
			b.WriteString(trText)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func formatLRCTimestamp(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	mins := ms / 60_000
	rem := ms % 60_000
	secs := rem / 1_000
	millis := rem % 1_000
	return fmt.Sprintf("[%02d:%02d.%03d]", mins, secs, millis)
}
