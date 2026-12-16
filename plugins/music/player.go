package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/aac"
	_ "github.com/egoist/mygo/audio/flac"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/mp4"
	_ "github.com/egoist/mygo/audio/vorbis"
)

const (
	RepeatOff = "off"
	RepeatAll = "all"
	RepeatOne = "one"
)

// PlayerState is a snapshot of active playback, queue, and synced lyrics.
type PlayerState struct {
	Track            *Track      `json:"track,omitempty"`
	Playing          bool        `json:"playing"`
	Loading          bool        `json:"loading"`
	Error            string      `json:"error,omitempty"`
	PositionMS       int64       `json:"positionMs"`
	DurationMS       int64       `json:"durationMs"`
	Volume           float64     `json:"volume"`
	Muted            bool        `json:"muted"`
	Shuffle          bool        `json:"shuffle"`
	Repeat           string      `json:"repeat"`
	Queue            []Track     `json:"queue"`
	QueueIndex       int         `json:"queueIndex"`
	Lyrics           []LyricLine `json:"lyrics"`
	LyricsSearching  bool        `json:"lyricsSearching,omitempty"`
	ActiveLyricIndex int         `json:"activeLyricIndex"`
	ActiveLyricText  string      `json:"activeLyricText,omitempty"`
	ActiveLyricTrans string      `json:"activeLyricTrans,omitempty"`
}

// AudioEngine drives background playback via mygo/audio independent of pane visibility.
type AudioEngine struct {
	mu       sync.Mutex
	cacheDir string
	httpCli  *http.Client

	queue   []Track
	order   []int // shuffled/sequential indices into queue
	at      int   // current index in order, -1 when empty
	shuffle bool
	repeat  string
	volume  float64
	muted   bool

	track           *Track
	player          *audio.Player
	endOff          func()
	lyrics          []LyricLine
	lyricsSearching bool
	activeLyr       int
	loading         bool
	playing         bool
	errMsg          string
	gen             uint64
	lastSec         int64
	closed          bool

	onState      func(state PlayerState)
	onTick       func(state PlayerState, lyricChanged, secChanged bool)
	coversDir    string
	coverURLFn   func(string) string
	onTrackCover func(trackID, coverKey string)
	onTrackPlay  func(tr Track)
	quitCh       chan struct{}
}

// SetCoverResolver configures fallback embedded cover extraction when tracks load.
func (e *AudioEngine) SetCoverResolver(coversDir string, coverURLFn func(string) string, onTrackCover func(trackID, coverKey string)) {
	e.mu.Lock()
	e.coversDir = coversDir
	e.coverURLFn = coverURLFn
	e.onTrackCover = onTrackCover
	e.mu.Unlock()
}

// SetOnTrackPlay registers a callback invoked asynchronously when a track begins loading/playing.
func (e *AudioEngine) SetOnTrackPlay(fn func(Track)) {
	e.mu.Lock()
	e.onTrackPlay = fn
	e.mu.Unlock()
}

// SetLyricsSearching updates the lyricsSearching indicator for the currently active track.
func (e *AudioEngine) SetLyricsSearching(trackID string, searching bool) {
	e.mu.Lock()
	if e.closed || e.track == nil || e.track.ID != trackID || e.lyricsSearching == searching {
		e.mu.Unlock()
		return
	}
	e.lyricsSearching = searching
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func NewAudioEngine(cacheDir string, volume float64, shuffle bool, repeat string, onState func(PlayerState), onTick func(PlayerState, bool, bool)) *AudioEngine {
	audio.SetLatency(audio.LatencyPlayback)
	if volume < 0 || volume > 1 {
		volume = 0.8
	}
	if repeat != RepeatOff && repeat != RepeatAll && repeat != RepeatOne {
		repeat = RepeatAll
	}
	if cacheDir != "" {
		_ = os.MkdirAll(cacheDir, 0o755)
	}
	e := &AudioEngine{
		cacheDir: cacheDir,
		httpCli:  &http.Client{Timeout: 60 * time.Second},
		at:       -1,
		shuffle:  shuffle,
		repeat:   repeat,
		volume:   volume,
		activeLyr: -1,
		lastSec:  -1,
		onState:  onState,
		onTick:   onTick,
		quitCh:   make(chan struct{}),
	}
	go e.monitorLoop()
	return e
}

func (e *AudioEngine) Close() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.closed = true
	e.gen++
	close(e.quitCh)
	e.closePlayerLocked()
	e.mu.Unlock()
}

func (e *AudioEngine) closePlayerLocked() {
	if e.endOff != nil {
		e.endOff()
		e.endOff = nil
	}
	if e.player != nil {
		e.player.Close()
		e.player = nil
	}
}

func (e *AudioEngine) effectiveVolumeLocked() float64 {
	if e.muted {
		return 0
	}
	return e.volume
}

func (e *AudioEngine) rebuildOrderLocked(keepTrackID string) {
	n := len(e.queue)
	if n == 0 {
		e.order = nil
		e.at = -1
		return
	}
	e.order = make([]int, n)
	for i := range n {
		e.order[i] = i
	}
	if e.shuffle && n > 1 {
		rand.Shuffle(n, func(i, j int) { e.order[i], e.order[j] = e.order[j], e.order[i] })
	}
	if keepTrackID != "" {
		for oi, qi := range e.order {
			if e.queue[qi].ID == keepTrackID {
				if e.shuffle && oi != 0 {
					e.order[0], e.order[oi] = e.order[oi], e.order[0]
					e.at = 0
				} else {
					e.at = oi
				}
				return
			}
		}
	}
	e.at = 0
}

// PlayQueue replaces the playback queue with tracks and starts playing startTrackID (or index 0).
func (e *AudioEngine) PlayQueue(tracks []Track, startTrackID string) {
	if len(tracks) == 0 {
		return
	}
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.queue = slices.Clone(tracks)
	e.rebuildOrderLocked(startTrackID)
	e.startCurrentLocked()
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

// AddToQueue appends a track to the queue; if nothing is loaded, starts playing it.
func (e *AudioEngine) AddToQueue(tr Track) {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	for _, q := range e.queue {
		if q.ID == tr.ID {
			st := e.snapshotLocked()
			e.mu.Unlock()
			e.emitState(st)
			return
		}
	}
	idx := len(e.queue)
	e.queue = append(e.queue, tr)
	e.order = append(e.order, idx)
	if e.at < 0 {
		e.at = 0
		e.startCurrentLocked()
	}
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) RemoveFromQueue(trackID string) {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	curID := ""
	if e.track != nil {
		curID = e.track.ID
	}
	e.queue = slices.DeleteFunc(e.queue, func(tr Track) bool { return tr.ID == trackID })
	if len(e.queue) == 0 {
		e.stopLocked()
		st := e.snapshotLocked()
		e.mu.Unlock()
		e.emitState(st)
		return
	}
	if curID == trackID {
		e.rebuildOrderLocked("")
		e.startCurrentLocked()
	} else {
		e.rebuildOrderLocked(curID)
	}
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) ClearQueue() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.stopLocked()
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) Stop() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.stopLocked()
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) stopLocked() {
	e.gen++
	e.closePlayerLocked()
	e.queue = nil
	e.order = nil
	e.at = -1
	e.track = nil
	e.lyrics = nil
	e.lyricsSearching = false
	e.activeLyr = -1
	e.lastSec = -1
	e.loading = false
	e.playing = false
	e.errMsg = ""
}

func (e *AudioEngine) TogglePlay() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	if e.track == nil && len(e.queue) > 0 {
		if e.at < 0 {
			e.at = 0
		}
		e.startCurrentLocked()
		st := e.snapshotLocked()
		e.mu.Unlock()
		e.emitState(st)
		return
	}
	if e.player != nil {
		if e.playing {
			e.player.Pause()
			e.playing = false
		} else {
			e.player.Play()
			e.playing = true
		}
	} else if e.track != nil && !e.loading {
		e.startCurrentLocked()
	}
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) Pause() {
	e.mu.Lock()
	if e.closed || !e.playing {
		e.mu.Unlock()
		return
	}
	if e.player != nil {
		e.player.Pause()
	}
	e.playing = false
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) Next() {
	e.mu.Lock()
	if e.closed || len(e.order) == 0 {
		e.mu.Unlock()
		return
	}
	e.at = (e.at + 1) % len(e.order)
	e.startCurrentLocked()
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) Prev() {
	e.mu.Lock()
	if e.closed || len(e.order) == 0 {
		e.mu.Unlock()
		return
	}
	if e.player != nil && e.player.Position() > 3*time.Second {
		e.player.Seek(0)
		e.updateActiveLyricLocked(0)
		st := e.snapshotLocked()
		e.mu.Unlock()
		e.emitState(st)
		return
	}
	e.at = (e.at - 1 + len(e.order)) % len(e.order)
	e.startCurrentLocked()
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) SeekMS(posMS int64) {
	e.mu.Lock()
	if e.closed || e.player == nil {
		e.mu.Unlock()
		return
	}
	if posMS < 0 {
		posMS = 0
	}
	if dur := e.player.Duration(); dur > 0 && time.Duration(posMS)*time.Millisecond > dur {
		posMS = dur.Milliseconds()
	}
	e.player.Seek(time.Duration(posMS) * time.Millisecond)
	e.updateActiveLyricLocked(posMS)
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) SetVolume(vol float64) {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.volume = min(max(vol, 0), 1)
	if e.volume > 0 {
		e.muted = false
	}
	if e.player != nil {
		e.player.SetVolume(e.effectiveVolumeLocked())
	}
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) ToggleMute() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.muted = !e.muted
	if e.player != nil {
		e.player.SetVolume(e.effectiveVolumeLocked())
	}
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) ToggleShuffle() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.shuffle = !e.shuffle
	curID := ""
	if e.track != nil {
		curID = e.track.ID
	}
	e.rebuildOrderLocked(curID)
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) CycleRepeat() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	switch e.repeat {
	case RepeatOff:
		e.repeat = RepeatAll
	case RepeatAll:
		e.repeat = RepeatOne
	default:
		e.repeat = RepeatOff
	}
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

// UpdateTrackMetadata refreshes lyrics/favorite/cover fields on matching active & queued tracks.
func (e *AudioEngine) UpdateTrackMetadata(tr Track) {
	e.mu.Lock()
	for i := range e.queue {
		if e.queue[i].ID == tr.ID {
			e.queue[i] = tr
		}
	}
	if e.track != nil && e.track.ID == tr.ID {
		cp := tr
		e.track = &cp
		e.lyrics = ParseLRC(cp.Lyrics)
		if len(e.lyrics) > 0 {
			e.lyricsSearching = false
		}
		var posMS int64
		if e.player != nil {
			posMS = e.player.Position().Milliseconds()
		}
		e.updateActiveLyricLocked(posMS)
	}
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) State() PlayerState {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.snapshotLocked()
}

func (e *AudioEngine) startCurrentLocked() {
	e.gen++
	gen := e.gen
	e.closePlayerLocked()
	e.errMsg = ""
	e.lastSec = -1
	e.activeLyr = -1
	e.lyricsSearching = false
	if e.at < 0 || e.at >= len(e.order) {
		e.track = nil
		e.lyrics = nil
		e.loading = false
		e.playing = false
		return
	}
	tr := e.queue[e.order[e.at]]
	cp := tr
	e.track = &cp
	e.lyrics = ParseLRC(cp.Lyrics)
	e.updateActiveLyricLocked(0)
	e.loading = true
	e.playing = true

	go e.loadAndPlay(gen, cp)
}

func (e *AudioEngine) loadAndPlay(gen uint64, tr Track) {
	path, err := e.resolveAudioPath(tr)
	if err != nil {
		e.failLoad(gen, err)
		return
	}

	e.mu.Lock()
	coversDir := e.coversDir
	coverURLFn := e.coverURLFn
	onTrackCover := e.onTrackCover
	onTrackPlay := e.onTrackPlay
	e.mu.Unlock()

	var (
		needExtract bool
		extracted   string
		resolvedURL string
	)
	if coversDir != "" {
		if tr.CoverKey == "" {
			needExtract = true
		} else if _, serr := os.Stat(filepath.Join(coversDir, filepath.Base(tr.CoverKey))); serr != nil {
			needExtract = true
		}
		if needExtract {
			extracted = ExtractCoverFromFile(path, coversDir)
			if extracted != "" && coverURLFn != nil {
				resolvedURL = coverURLFn(extracted)
			}
		}
	}

	f, err := os.Open(path)
	if err != nil {
		e.failLoad(gen, err)
		return
	}
	ap, err := audio.OpenStream(f)
	if err != nil {
		_ = f.Close()
		e.failLoad(gen, err)
		e.mu.Lock()
		stillCurrent := !e.closed && e.gen == gen
		e.mu.Unlock()
		if stillCurrent && onTrackPlay != nil {
			onTrackPlay(tr)
		}
		return
	}

	e.mu.Lock()
	if e.closed || e.gen != gen {
		e.mu.Unlock()
		ap.Close()
		return
	}
	e.closePlayerLocked()
	ap.SetVolume(e.effectiveVolumeLocked())
	e.endOff = ap.OnEnd(func() {
		e.handleEnded(gen)
	})
	e.player = ap
	e.loading = false
	if needExtract {
		if e.track != nil && e.track.ID == tr.ID {
			e.track.CoverKey = extracted
			e.track.CoverURL = resolvedURL
		}
		for i := range e.queue {
			if e.queue[i].ID == tr.ID {
				e.queue[i].CoverKey = extracted
				e.queue[i].CoverURL = resolvedURL
			}
		}
	}
	trForLyrics := tr
	if dur := ap.Duration(); dur > 0 {
		if e.track != nil && e.track.DurationMS == 0 {
			e.track.DurationMS = dur.Milliseconds()
		}
		if trForLyrics.DurationMS == 0 {
			trForLyrics.DurationMS = dur.Milliseconds()
		}
	}
	e.updateActiveLyricLocked(0)
	if e.playing {
		ap.Play()
	}
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
	if needExtract && onTrackCover != nil && extracted != tr.CoverKey {
		onTrackCover(tr.ID, extracted)
	}
	if onTrackPlay != nil {
		onTrackPlay(trForLyrics)
	}
}

func (e *AudioEngine) failLoad(gen uint64, err error) {
	e.mu.Lock()
	if e.closed || e.gen != gen {
		e.mu.Unlock()
		return
	}
	e.loading = false
	e.playing = false
	e.errMsg = err.Error()
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) resolveAudioPath(tr Track) (string, error) {
	if tr.Source != "url" && tr.Path != "" {
		return tr.Path, nil
	}
	if tr.URL == "" {
		return "", errors.New("track has no file path or URL")
	}
	u, err := url.Parse(tr.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("unsupported audio URL: %s", tr.URL)
	}
	ext := strings.ToLower(filepath.Ext(u.Path))
	if !supportedAudioExts[ext] {
		ext = ".mp3"
	}
	sum := sha256.Sum256([]byte(tr.URL))
	cachePath := filepath.Join(e.cacheDir, hex.EncodeToString(sum[:12])+ext)
	if st, err := os.Stat(cachePath); err == nil && st.Size() > 0 {
		return cachePath, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tr.URL, nil)
	if err != nil {
		return "", err
	}
	resp, err := e.httpCli.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("download audio: HTTP %d", resp.StatusCode)
	}
	tmp := cachePath + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, io.LimitReader(resp.Body, 128<<20)); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return "", err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, cachePath); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return cachePath, nil
}

func (e *AudioEngine) handleEnded(gen uint64) {
	e.mu.Lock()
	if e.closed || e.gen != gen {
		e.mu.Unlock()
		return
	}
	switch {
	case e.repeat == RepeatOne && e.player != nil:
		e.player.Seek(0)
		e.player.Play()
		e.playing = true
		e.updateActiveLyricLocked(0)
	case len(e.order) > 0 && e.at+1 < len(e.order):
		e.at++
		e.startCurrentLocked()
	case e.repeat == RepeatAll && len(e.order) > 0:
		e.at = 0
		e.startCurrentLocked()
	default:
		e.playing = false
	}
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
}

func (e *AudioEngine) monitorLoop() {
	tk := time.NewTicker(250 * time.Millisecond)
	defer tk.Stop()
	for {
		select {
		case <-e.quitCh:
			return
		case <-tk.C:
			e.mu.Lock()
			if e.closed || e.player == nil || !e.playing {
				e.mu.Unlock()
				continue
			}
			posMS := e.player.Position().Milliseconds()
			sec := posMS / 1000
			secChanged := sec != e.lastSec
			if secChanged {
				e.lastSec = sec
			}
			prevLyr := e.activeLyr
			e.updateActiveLyricLocked(posMS)
			lyricChanged := e.activeLyr != prevLyr
			st := e.snapshotLocked()
			fn := e.onTick
			e.mu.Unlock()
			if fn != nil {
				fn(st, lyricChanged, secChanged)
			}
		}
	}
}

func (e *AudioEngine) updateActiveLyricLocked(posMS int64) {
	e.activeLyr = ActiveLineIndex(e.lyrics, posMS)
}

func (e *AudioEngine) snapshotLocked() PlayerState {
	var posMS, durMS int64
	if e.player != nil {
		posMS = e.player.Position().Milliseconds()
		if d := e.player.Duration(); d > 0 {
			durMS = d.Milliseconds()
		}
	}
	var trCopy *Track
	if e.track != nil {
		cp := *e.track
		if durMS == 0 {
			durMS = cp.DurationMS
		} else if cp.DurationMS == 0 {
			cp.DurationMS = durMS
		}
		trCopy = &cp
	}
	queueIdx := -1
	if e.at >= 0 && e.at < len(e.order) {
		queueIdx = e.order[e.at]
	}
	var lyrText, lyrTrans string
	if e.activeLyr >= 0 && e.activeLyr < len(e.lyrics) {
		lyrText = e.lyrics[e.activeLyr].Text
		lyrTrans = e.lyrics[e.activeLyr].Translation
	}
	return PlayerState{
		Track:            trCopy,
		Playing:          e.playing,
		Loading:          e.loading,
		Error:            e.errMsg,
		PositionMS:       posMS,
		DurationMS:       durMS,
		Volume:           e.volume,
		Muted:            e.muted,
		Shuffle:          e.shuffle,
		Repeat:           e.repeat,
		Queue:            slices.Clone(e.queue),
		QueueIndex:       queueIdx,
		Lyrics:           slices.Clone(e.lyrics),
		LyricsSearching:  e.lyricsSearching,
		ActiveLyricIndex: e.activeLyr,
		ActiveLyricText:  lyrText,
		ActiveLyricTrans: lyrTrans,
	}
}

func (e *AudioEngine) emitState(st PlayerState) {
	if e.onState != nil {
		e.onState(st)
	}
}
