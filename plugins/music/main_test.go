package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

// writeSyntheticWAV writes a minimal valid PCM 16-bit mono WAV file for tests.
func writeSyntheticWAV(t *testing.T, path string, sampleRate int, durationMS int, freqHz float64) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	numSamples := (sampleRate * durationMS) / 1000
	if numSamples < 1 {
		numSamples = sampleRate / 10
	}
	dataSize := numSamples * 2
	buf := make([]byte, 44+dataSize)

	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataSize))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)         // PCM chunk size
	binary.LittleEndian.PutUint16(buf[20:22], 1)          // PCM format
	binary.LittleEndian.PutUint16(buf[22:24], 1)          // 1 channel
	binary.LittleEndian.PutUint32(buf[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(sampleRate*2))
	binary.LittleEndian.PutUint16(buf[32:34], 2)          // block align
	binary.LittleEndian.PutUint16(buf[34:36], 16)         // bits per sample
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataSize))

	for i := 0; i < numSamples; i++ {
		val := int16(8000 * math.Sin(2*math.Pi*freqHz*float64(i)/float64(sampleRate)))
		binary.LittleEndian.PutUint16(buf[44+i*2:46+i*2], uint16(val))
	}
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseLRCAndActiveIndex(t *testing.T) {
	raw := `
[ti:Night Drive]
[ar:Hyla Band]
[offset:0]
[00:01.50]First line
[00:01.50]第一行翻译
[00:05.00][00:12.25]Chorus refrain
[00:08.100]Middle verse
`
	lines := ParseLRC(raw)
	if len(lines) != 4 {
		t.Fatalf("expected 4 parsed lyric lines, got %d: %+v", len(lines), lines)
	}
	if lines[0].AtMS != 1500 || lines[0].Text != "First line" || lines[0].Translation != "第一行翻译" {
		t.Fatalf("unexpected first line bilingual merge: %+v", lines[0])
	}
	if lines[1].AtMS != 5000 || lines[1].Text != "Chorus refrain" {
		t.Fatalf("unexpected expanded multi-tag line: %+v", lines[1])
	}
	if lines[2].AtMS != 8100 || lines[2].Text != "Middle verse" {
		t.Fatalf("unexpected 3-digit fractional line: %+v", lines[2])
	}
	if lines[3].AtMS != 12250 || lines[3].Text != "Chorus refrain" {
		t.Fatalf("unexpected sorted tail line: %+v", lines[3])
	}

	if got := ActiveLineIndex(lines, 1000); got != -1 {
		t.Fatalf("before first timestamp: got %d, want -1", got)
	}
	if got := ActiveLineIndex(lines, 5000); got != 1 {
		t.Fatalf("exact match 5000ms: got %d, want 1", got)
	}
	if got := ActiveLineIndex(lines, 9500); got != 2 {
		t.Fatalf("between 8100 and 12250: got %d, want 2", got)
	}
	if got := ActiveLineIndex(lines, 99999); got != 3 {
		t.Fatalf("after last timestamp: got %d, want 3", got)
	}
}

func TestScanFoldersSidecarLRCAndAlbums(t *testing.T) {
	root := t.TempDir()
	albumDir := filepath.Join(root, "City Lights", "Midnight")
	song1 := filepath.Join(albumDir, "01 Intro.wav")
	song2 := filepath.Join(albumDir, "02 Horizon.wav")
	writeSyntheticWAV(t, song1, 22050, 1200, 440)
	writeSyntheticWAV(t, song2, 22050, 1500, 523.25)

	lrc1 := "[00:00.20]Hello Hyla\n[00:00.80]Keep coding\n"
	if err := os.WriteFile(strings.TrimSuffix(song1, ".wav")+".lrc", []byte(lrc1), 0o644); err != nil {
		t.Fatal(err)
	}

	tracks := ScanFolders(context.Background(), []string{root}, filepath.Join(t.TempDir(), "covers"))
	if len(tracks) != 2 {
		t.Fatalf("expected 2 tracks from scan, got %d", len(tracks))
	}
	if tracks[0].Title != "01 Intro" {
		t.Fatalf("expected filename fallback title '01 Intro', got %q", tracks[0].Title)
	}
	if tracks[0].DurationMS < 1000 || tracks[0].DurationMS > 1400 {
		t.Fatalf("expected ~1200ms wav duration, got %dms", tracks[0].DurationMS)
	}
	if tracks[0].Album != "Unknown Album" || tracks[0].Artist != "Unknown Artist" {
		t.Fatalf("expected untagged fallback album='Unknown Album' artist='Unknown Artist', got album=%q artist=%q", tracks[0].Album, tracks[0].Artist)
	}
	if !strings.Contains(tracks[0].Lyrics, "Hello Hyla") {
		t.Fatalf("expected sidecar LRC loaded, got %q", tracks[0].Lyrics)
	}

	albums := BuildAlbums(tracks)
	if len(albums) != 1 || albums[0].TrackCount != 2 || albums[0].Name != "Unknown Album" {
		t.Fatalf("unexpected album grouping: %+v", albums)
	}

	tracks[0].Album = "Alpha"
	tracks[1].Album = "Beta"
	multi := BuildAlbums(tracks)
	if len(multi) != 2 {
		t.Fatalf("expected 2 distinct albums, got %+v", multi)
	}
}

func TestStorePlaylistsFavoritesAndLyrics(t *testing.T) {
	dir := t.TempDir()
	st, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	tr1 := Track{ID: "t1", Title: "Song A", Artist: "Art", Album: "Alb", DurationMS: 12000, Source: "local", AddedAt: 1}
	tr2 := Track{ID: "t2", Title: "Song B", Artist: "Art", Album: "Alb", DurationMS: 18000, Source: "local", AddedAt: 2}
	if _, err := st.AddTracks([]Track{tr1, tr2}); err != nil {
		t.Fatal(err)
	}

	pl, err := st.CreatePlaylist("Focus Mix", []string{"t1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "t2"); err != nil {
		t.Fatal(err)
	}
	if err := st.RenamePlaylist(pl.ID, "Deep Focus"); err != nil {
		t.Fatal(err)
	}
	if err := st.RemoveTrackFromPlaylist(pl.ID, "t1"); err != nil {
		t.Fatal(err)
	}
	fav, err := st.ToggleFavorite("t2")
	if err != nil || !fav {
		t.Fatalf("expected favorite true, got %v err=%v", fav, err)
	}
	if err := st.SaveLyrics("t2", "[00:01.00]Custom Line"); err != nil {
		t.Fatal(err)
	}

	// Re-open store from disk to verify atomic persistence.
	st2, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, tracks, pls, _, _, _, _ := st2.Snapshot(nil)
	if len(tracks) != 2 {
		t.Fatalf("expected 2 tracks persisted, got %d", len(tracks))
	}
	got2, ok := st2.TrackByID("t2", nil)
	if !ok || !got2.Favorite || got2.Lyrics != "[00:01.00]Custom Line" {
		t.Fatalf("persisted track mismatch: ok=%v track=%+v", ok, got2)
	}
	if len(pls) != 1 || pls[0].Name != "Deep Focus" || len(pls[0].TrackIDs) != 1 || pls[0].TrackIDs[0] != "t2" {
		t.Fatalf("persisted playlist mismatch: %+v", pls)
	}

	if err := st2.DeletePlaylist(pl.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, plsAfter, _, _, _, _ := st2.Snapshot(nil); len(plsAfter) != 0 {
		t.Fatalf("expected playlist deleted, got %+v", plsAfter)
	}
}

func TestAudioEnginePlaybackQueueShuffleRepeat(t *testing.T) {
	dir := t.TempDir()
	wav1 := filepath.Join(dir, "one.wav")
	wav2 := filepath.Join(dir, "two.wav")
	writeSyntheticWAV(t, wav1, 22050, 1500, 330)
	writeSyntheticWAV(t, wav2, 22050, 1500, 440)

	t1 := ReadTrackFile(wav1, filepath.Join(dir, "covers"), 1)
	t1.Lyrics = "[00:00.00]Line Zero\n[00:00.60]Line Next\n"
	t2 := ReadTrackFile(wav2, filepath.Join(dir, "covers"), 2)

	eng := NewAudioEngine(filepath.Join(dir, "cache"), 0.5, false, RepeatOff, nil, nil)
	defer eng.Close()

	eng.PlayQueue([]Track{t1, t2}, t1.ID)

	// Give async load+decode a short window.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st := eng.State()
		if !st.Loading {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	st := eng.State()
	if st.Track == nil || st.Track.ID != t1.ID {
		t.Fatalf("expected active track t1, got %+v", st.Track)
	}
	if st.Error == "" {
		// Real audio output device present: verify play/pause/seek/next/prev transitions.
		eng.SeekMS(650)
		time.Sleep(30 * time.Millisecond)
		stSeek := eng.State()
		if stSeek.ActiveLyricText != "Line Next" {
			t.Fatalf("expected lyric line after seek to 650ms, got %q (idx=%d)", stSeek.ActiveLyricText, stSeek.ActiveLyricIndex)
		}

		eng.TogglePlay()
		if eng.State().Playing {
			t.Fatal("expected paused after TogglePlay")
		}
		eng.TogglePlay()
		if !eng.State().Playing {
			t.Fatal("expected playing after second TogglePlay")
		}
	}

	eng.CycleRepeat()
	if eng.State().Repeat != RepeatAll {
		t.Fatalf("expected RepeatAll, got %q", eng.State().Repeat)
	}
	eng.CycleRepeat()
	if eng.State().Repeat != RepeatOne {
		t.Fatalf("expected RepeatOne, got %q", eng.State().Repeat)
	}

	eng.SetVolume(0.25)
	if eng.State().Volume != 0.25 {
		t.Fatalf("expected volume 0.25, got %v", eng.State().Volume)
	}
	eng.ToggleMute()
	if !eng.State().Muted {
		t.Fatal("expected muted")
	}

	eng.ToggleShuffle()
	if !eng.State().Shuffle {
		t.Fatal("expected shuffle enabled")
	}

	eng.Next()
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !eng.State().Loading {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if eng.State().Track == nil {
		t.Fatal("expected track loaded after Next")
	}

	eng.Stop()
	stStopped := eng.State()
	if stStopped.Track != nil || stStopped.Playing {
		t.Fatalf("expected idle state after Stop, got %+v", stStopped)
	}
}

func TestMiniPlayerUIRenderEventsAndWebRPC(t *testing.T) {
	dataDir := t.TempDir()
	wav1 := filepath.Join(dataDir, "music", "track1.wav")
	writeSyntheticWAV(t, wav1, 22050, 1200, 440)
	if err := os.WriteFile(strings.TrimSuffix(wav1, ".wav")+".lrc", []byte("[00:00.00]Synced Lyric Line\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := newMusicService()
	defer svc.shutdown()
	if err := svc.initRuntime(context.Background(), nil, dataDir, "en", nil); err != nil {
		t.Fatal(err)
	}

	// 1. When nothing is playing, miniplayer returns Root == nil so sidebar.footer takes 0px.
	idleUI, err := svc.handleUIRender(context.Background(), nil, hylaplugin.UIRenderParams{
		SlotID: miniSlotID,
		Locale: "zh-Hans",
	})
	if err != nil {
		t.Fatal(err)
	}
	if idleUI.Root != nil {
		t.Fatalf("expected nil Root when idle, got %+v", idleUI.Root)
	}

	// 2. Import track via M3U RPC and play via WebRPC.
	m3uRaw, _ := json.Marshal(map[string]any{
		"content":      "#EXTM3U\n#EXTINF:1,Test Song\n" + wav1 + "\n",
		"playlistName": "Test List",
	})
	if _, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "library.importM3U",
		Params: m3uRaw,
	}); err != nil {
		t.Fatal(err)
	}

	stateRes, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "state.get",
		Locale: "zh-Hans",
	})
	if err != nil {
		t.Fatal(err)
	}
	snapBytes, _ := json.Marshal(stateRes.Data)
	var snap struct {
		Locale  string `json:"locale"`
		Library struct {
			Tracks    []Track    `json:"tracks"`
			Playlists []Playlist `json:"playlists"`
		} `json:"library"`
	}
	if err := json.Unmarshal(snapBytes, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Locale != "zh-Hans" || len(snap.Library.Tracks) != 1 || len(snap.Library.Playlists) != 1 {
		t.Fatalf("unexpected state.get payload: %s", string(snapBytes))
	}

	trID := snap.Library.Tracks[0].ID
	playRaw, _ := json.Marshal(map[string]any{"trackId": trID})
	if _, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "player.playTrack",
		Params: playRaw,
	}); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !svc.engine.State().Loading {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	// 3. miniplayer renders compact bar with title, synced lyric, and playback buttons.
	activeUI, err := svc.handleUIRender(context.Background(), nil, hylaplugin.UIRenderParams{
		SlotID: miniSlotID,
		Locale: "en",
	})
	if err != nil {
		t.Fatal(err)
	}
	if activeUI.Root == nil {
		t.Fatal("expected non-nil miniplayer Root when a track is loaded")
	}
	uiJSON, _ := json.Marshal(activeUI.Root)
	if !strings.Contains(string(uiJSON), "Test Song") || !strings.Contains(string(uiJSON), "Synced Lyric Line") {
		t.Fatalf("expected title and active lyric in miniplayer UI tree, got %s", string(uiJSON))
	}

	// 4. Stopping via miniplayer stop event clears playback and collapses miniplayer back to nil.
	evRes, err := svc.handleUIEvent(context.Background(), nil, hylaplugin.UIEventParams{
		SlotID:      miniSlotID,
		ComponentID: "stop",
	})
	if err != nil || !evRes.Handled || !evRes.Invalidate {
		t.Fatalf("unexpected stop UIEvent result: %+v err=%v", evRes, err)
	}
	if evRes.Root != nil {
		t.Fatalf("expected nil Root after stop UIEvent, got %+v", evRes.Root)
	}

	// 5. Exercise favorite.toggle & lyrics.save & playlist.create RPCs.
	favRaw, _ := json.Marshal(map[string]any{"trackId": trID})
	if _, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "favorite.toggle",
		Params: favRaw,
	}); err != nil {
		t.Fatal(err)
	}
	lyrRaw, _ := json.Marshal(map[string]any{"trackId": trID, "lyrics": "[00:02.00]Updated"})
	if _, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "lyrics.save",
		Params: lyrRaw,
	}); err != nil {
		t.Fatal(err)
	}
	if got, ok := svc.store.TrackByID(trID, nil); !ok || !got.Favorite || got.Lyrics != "[00:02.00]Updated" {
		t.Fatalf("expected favorite+lyrics saved via RPC, got ok=%v track=%+v", ok, got)
	}
}

func buildSyntheticID3v2WithPNG(pngData []byte) []byte {
	var payload bytes.Buffer
	payload.WriteByte(0x00) // ISO-8859-1 encoding
	payload.WriteString("image/png")
	payload.WriteByte(0x00)
	payload.WriteByte(0x03) // Front cover
	payload.WriteByte(0x00) // Empty description
	payload.Write(pngData)

	var frame bytes.Buffer
	frame.WriteString("APIC")
	_ = binary.Write(&frame, binary.BigEndian, uint32(payload.Len()))
	frame.Write([]byte{0x00, 0x00}) // flags
	frame.Write(payload.Bytes())

	sz := frame.Len()
	var out bytes.Buffer
	out.WriteString("ID3")
	out.Write([]byte{0x03, 0x00, 0x00}) // v2.3.0, flags=0
	out.Write([]byte{
		byte(sz>>21) & 0x7f,
		byte(sz>>14) & 0x7f,
		byte(sz>>7) & 0x7f,
		byte(sz) & 0x7f,
	})
	out.Write(frame.Bytes())
	return out.Bytes()
}

func TestExtractCoverFromID3v2AndStoreUpdate(t *testing.T) {
	dir := t.TempDir()
	coversDir := filepath.Join(dir, "covers")
	mp3Path := filepath.Join(dir, "cover-song.mp3")

	pngData := []byte{
		0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n',
		0x00, 0x00, 0x00, 0x0d, 'I', 'H', 'D', 'R',
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53, 0xde,
	}
	if err := os.WriteFile(mp3Path, buildSyntheticID3v2WithPNG(pngData), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. ReadTrackFile and ExtractCoverFromFile both extract the embedded PNG.
	tr := ReadTrackFile(mp3Path, coversDir, 1)
	if !strings.HasSuffix(tr.CoverKey, ".png") {
		t.Fatalf("expected .png CoverKey from ReadTrackFile, got %q", tr.CoverKey)
	}
	extracted := ExtractCoverFromFile(mp3Path, coversDir)
	if extracted != tr.CoverKey {
		t.Fatalf("expected ExtractCoverFromFile %q == ReadTrackFile %q", extracted, tr.CoverKey)
	}
	savedBytes, err := os.ReadFile(filepath.Join(coversDir, extracted))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(savedBytes, pngData) {
		t.Fatalf("saved cover bytes mismatch: got %x, want %x", savedBytes, pngData)
	}

	// 2. saveCoverBytes detects PNG via content sniffing when ext and mimeType are empty.
	sniffDir := filepath.Join(dir, "sniff-covers")
	sniffKey := saveCoverBytes(sniffDir, pngData, "", "")
	if !strings.HasSuffix(sniffKey, ".png") {
		t.Fatalf("expected .png from content sniffing, got %q", sniffKey)
	}

	// 3. Store.SetTrackCover persists CoverKey and detects no-op updates.
	st, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	trNoCover := Track{ID: "t-cover", Title: "Cover Song", Artist: "Art", Album: "Alb", Path: mp3Path, Source: "local", AddedAt: 1}
	if _, err := st.AddTracks([]Track{trNoCover}); err != nil {
		t.Fatal(err)
	}
	if !st.SetTrackCover("t-cover", extracted) {
		t.Fatal("expected SetTrackCover to return true when cover changed")
	}
	if st.SetTrackCover("t-cover", extracted) {
		t.Fatal("expected SetTrackCover to return false when cover unchanged")
	}

	cs, err := StartCoverServer(coversDir)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	got, ok := st.TrackByID("t-cover", cs.URLFor)
	if !ok || got.CoverKey != extracted || got.CoverURL == "" {
		t.Fatalf("expected persisted CoverKey and CoverURL, got ok=%v track=%+v", ok, got)
	}

	resp, err := http.Get(got.CoverURL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200 from CoverServer, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "image/png" {
		t.Fatalf("expected Content-Type image/png, got %q", ct)
	}
}

func waitEngineLoaded(t *testing.T, eng *AudioEngine) PlayerState {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st := eng.State()
		if !st.Loading {
			return st
		}
		time.Sleep(15 * time.Millisecond)
	}
	return eng.State()
}

func currentEngineGen(eng *AudioEngine) uint64 {
	eng.mu.Lock()
	defer eng.mu.Unlock()
	return eng.gen
}

func TestAudioEngineRepeatModesAndDefault(t *testing.T) {
	dir := t.TempDir()
	st, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, _, _, defaultRepeat, _ := st.Snapshot(nil)
	if defaultRepeat != RepeatAll {
		t.Fatalf("expected NewStore default repeat %q, got %q", RepeatAll, defaultRepeat)
	}

	wav1 := filepath.Join(dir, "one.wav")
	wav2 := filepath.Join(dir, "two.wav")
	writeSyntheticWAV(t, wav1, 22050, 1500, 330)
	writeSyntheticWAV(t, wav2, 22050, 1500, 440)
	t1 := ReadTrackFile(wav1, filepath.Join(dir, "covers"), 1)
	t2 := ReadTrackFile(wav2, filepath.Join(dir, "covers"), 2)

	eng := NewAudioEngine(filepath.Join(dir, "cache"), 0.5, false, "", nil, nil)
	defer eng.Close()
	if eng.State().Repeat != RepeatAll {
		t.Fatalf("expected empty repeat to default to %q, got %q", RepeatAll, eng.State().Repeat)
	}

	// RepeatAll at last track wraps back to first track.
	eng.PlayQueue([]Track{t1, t2}, t2.ID)
	waitEngineLoaded(t, eng)
	eng.handleEnded(currentEngineGen(eng))
	stAfterAll := waitEngineLoaded(t, eng)
	if stAfterAll.Track == nil || stAfterAll.Track.ID != t1.ID {
		t.Fatalf("expected RepeatAll to wrap to t1 (%s), got %+v", t1.ID, stAfterAll.Track)
	}
	if !stAfterAll.Playing {
		t.Fatalf("expected RepeatAll wrapped track to be playing, got state=%+v", stAfterAll)
	}

	// RepeatOff at last track stops playback.
	eng.PlayQueue([]Track{t1, t2}, t2.ID)
	waitEngineLoaded(t, eng)
	eng.CycleRepeat() // all -> one
	eng.CycleRepeat() // one -> off
	if eng.State().Repeat != RepeatOff {
		t.Fatalf("expected RepeatOff, got %q", eng.State().Repeat)
	}
	eng.handleEnded(currentEngineGen(eng))
	stAfterOff := eng.State()
	if stAfterOff.Playing {
		t.Fatalf("expected RepeatOff at end of queue to stop playing, got %+v", stAfterOff)
	}

	// RepeatOne replays current track when audio output is available.
	if stAfterAll.Error == "" {
		eng.PlayQueue([]Track{t1, t2}, t2.ID)
		waitEngineLoaded(t, eng)
		eng.CycleRepeat() // off -> all
		eng.CycleRepeat() // all -> one
		if eng.State().Repeat != RepeatOne {
			t.Fatalf("expected RepeatOne, got %q", eng.State().Repeat)
		}
		eng.handleEnded(currentEngineGen(eng))
		stAfterOne := eng.State()
		if stAfterOne.Track == nil || stAfterOne.Track.ID != t2.ID || !stAfterOne.Playing {
			t.Fatalf("expected RepeatOne to keep playing t2, got %+v", stAfterOne)
		}
	}
}

func TestNormalizeTrackQuery(t *testing.T) {
	q1 := normalizeTrackQuery(Track{
		Title:      "Bohemian Rhapsody",
		Artist:     "Queen",
		Album:      "A Night at the Opera",
		DurationMS: 354000,
	})
	if q1.title != "Bohemian Rhapsody" || q1.cleanTitle != "Bohemian Rhapsody" || q1.artist != "Queen" || q1.album != "A Night at the Opera" || q1.durationSec != 354 {
		t.Fatalf("unexpected tagged query: %+v", q1)
	}

	q2 := normalizeTrackQuery(Track{
		Title:  "01 - Jay Chou - 晴天",
		Artist: "Unknown Artist",
		Album:  "Unknown Album",
	})
	if q2.artist != "Jay Chou" || q2.title != "晴天" || q2.album != "" {
		t.Fatalf("unexpected '01 - Artist - Title' split with placeholder artist: %+v", q2)
	}

	q3 := normalizeTrackQuery(Track{
		Title:  "02. Yesterday (Remastered 2011) [FLAC]",
		Artist: "The Beatles",
	})
	if q3.title != "Yesterday (Remastered 2011) [FLAC]" || q3.cleanTitle != "Yesterday" || q3.artist != "The Beatles" {
		t.Fatalf("unexpected stripped edition query: %+v", q3)
	}

	q4 := normalizeTrackQuery(Track{
		Title:  "https://example.com/live/stream.mp3",
		Artist: "Stream",
		Album:  "Web Streams",
	})
	if q4.title != "" || q4.cleanTitle != "" {
		t.Fatalf("expected raw URL title to produce empty query, got %+v", q4)
	}
}

func TestSaveAndLoadSidecarLRC(t *testing.T) {
	dir := t.TempDir()
	audioPath := filepath.Join(dir, "01 Song.mp3")
	if err := os.WriteFile(audioPath, []byte("dummy"), 0o644); err != nil {
		t.Fatal(err)
	}

	raw := "\ufeff[00:01.00]Line One\r\n[00:05.00]Line Two"
	savedPath, err := SaveSidecarLRC(audioPath, raw)
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.Join(dir, "01 Song.lrc")
	if savedPath != wantPath {
		t.Fatalf("savedPath = %q, want %q", savedPath, wantPath)
	}

	loaded := LoadSidecarLRC(audioPath)
	if loaded != "[00:01.00]Line One\n[00:05.00]Line Two\n" {
		t.Fatalf("unexpected loaded sidecar LRC: %q", loaded)
	}
	if lines := ParseLRC(loaded); len(lines) != 2 || lines[0].Text != "Line One" || lines[1].Text != "Line Two" {
		t.Fatalf("unexpected parsed sidecar LRC: %+v", lines)
	}
}

func TestLyricsFetcherLRCLIBAndNetEaseFallback(t *testing.T) {
	t.Run("exact LRCLIB match", func(t *testing.T) {
		lrcSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/get" {
				_ = json.NewEncoder(w).Encode(lrclibEntry{
					TrackName:    "Yellow",
					ArtistName:   "Coldplay",
					AlbumName:    "Parachutes",
					Duration:     266,
					SyncedLyrics: "[00:35.00]Look at the stars",
				})
				return
			}
			http.NotFound(w, r)
		}))
		defer lrcSrv.Close()

		f := NewLyricsFetcher(lrcSrv.Client())
		f.lrclibBase = lrcSrv.URL
		f.neteaseBase = ""

		res, err := f.Fetch(context.Background(), Track{
			Title:      "Yellow",
			Artist:     "Coldplay",
			Album:      "Parachutes",
			DurationMS: 266000,
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Source != "lrclib" || !strings.Contains(res.LRC, "Look at the stars") {
			t.Fatalf("unexpected exact LRCLIB result: %+v", res)
		}
	})

	t.Run("LRCLIB 404 falls back to search and skips instrumental/wrong duration", func(t *testing.T) {
		lrcSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/api/get":
				http.NotFound(w, r)
			case "/api/search":
				_ = json.NewEncoder(w).Encode([]lrclibEntry{
					{
						TrackName:    "Clocks",
						ArtistName:   "Coldplay",
						Duration:     307,
						Instrumental: true,
						SyncedLyrics: "[00:01.00]Instrumental tag",
					},
					{
						TrackName:    "Clocks",
						ArtistName:   "Coldplay",
						Duration:     120, // wrong duration
						SyncedLyrics: "[00:01.00]Wrong cut",
					},
					{
						TrackName:    "Clocks",
						ArtistName:   "Coldplay",
						Duration:     307,
						SyncedLyrics: "[00:25.00]The lights go out",
					},
				})
			default:
				http.NotFound(w, r)
			}
		}))
		defer lrcSrv.Close()

		f := NewLyricsFetcher(lrcSrv.Client())
		f.lrclibBase = lrcSrv.URL
		f.neteaseBase = ""

		res, err := f.Fetch(context.Background(), Track{
			Title:      "Clocks (Remastered)",
			Artist:     "Coldplay",
			DurationMS: 307000,
		})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(res.LRC, "The lights go out") {
			t.Fatalf("expected best search match, got %+v", res)
		}
	})

	t.Run("LRCLIB error falls back to NetEase with bilingual translation merge", func(t *testing.T) {
		lrcSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "upstream error", http.StatusInternalServerError)
		}))
		defer lrcSrv.Close()

		neSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/api/search/get/web":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"result": map[string]any{
						"songs": []map[string]any{
							{
								"id":       186016,
								"name":     "晴天",
								"duration": 269000,
								"artists":  []map[string]any{{"name": "周杰伦"}},
								"album":    map[string]any{"name": "叶惠美"},
							},
						},
					},
				})
			case "/api/song/lyric":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"code": 200,
					"lrc": map[string]any{
						"lyric": "[00:29.36]故事的小黄花\n[00:32.77]从出生那年就飘着\n",
					},
					"tlyric": map[string]any{
						"lyric": "[00:29.38]Little yellow flower in the story\n[00:32.77]Floating since the year of birth\n",
					},
				})
			default:
				http.NotFound(w, r)
			}
		}))
		defer neSrv.Close()

		f := NewLyricsFetcher(neSrv.Client())
		f.lrclibBase = lrcSrv.URL
		f.neteaseBase = neSrv.URL

		res, err := f.Fetch(context.Background(), Track{
			Title:      "晴天",
			Artist:     "周杰伦",
			DurationMS: 269000,
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Source != "netease" {
			t.Fatalf("expected source netease, got %q", res.Source)
		}
		lines := ParseLRC(res.LRC)
		if len(lines) != 2 || lines[0].Text != "故事的小黄花" || lines[0].Translation != "Little yellow flower in the story" {
			t.Fatalf("expected bilingual parsed lines, got %+v", lines)
		}
	})

	t.Run("unrelated results return ErrLyricsNotFound", func(t *testing.T) {
		lrcSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/search" {
				_ = json.NewEncoder(w).Encode([]lrclibEntry{
					{
						TrackName:    "Completely Different Song",
						ArtistName:   "Someone Else",
						Duration:     180,
						SyncedLyrics: "[00:01.00]Unrelated",
					},
				})
				return
			}
			http.NotFound(w, r)
		}))
		defer lrcSrv.Close()

		neSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"songs": []any{}}})
		}))
		defer neSrv.Close()

		f := NewLyricsFetcher(lrcSrv.Client())
		f.lrclibBase = lrcSrv.URL
		f.neteaseBase = neSrv.URL

		_, err := f.Fetch(context.Background(), Track{
			Title:      "Target Song",
			Artist:     "Target Artist",
			DurationMS: 240000,
		})
		if !errors.Is(err, ErrLyricsNotFound) {
			t.Fatalf("expected ErrLyricsNotFound, got %v", err)
		}
	})
}

func TestAutoFetchLyricsOnPlayAndManualFetch(t *testing.T) {
	dataDir := t.TempDir()
	musicDir := filepath.Join(dataDir, "music")
	wavNoLRC := filepath.Join(musicDir, "Artist One - Missing Lyrics.wav")
	wavWithLRC := filepath.Join(musicDir, "Artist One - Has Lyrics.wav")
	wavMissed := filepath.Join(musicDir, "Artist One - Missed Song.wav")
	writeSyntheticWAV(t, wavNoLRC, 22050, 1200, 440)
	writeSyntheticWAV(t, wavWithLRC, 22050, 1200, 523)
	writeSyntheticWAV(t, wavMissed, 22050, 1200, 660)
	if err := os.WriteFile(SidecarLRCPath(wavWithLRC), []byte("[00:00.00]Existing Lyric\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var reqCount atomic.Int32
	var serveMissed atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqCount.Add(1)
		q := r.URL.Query()
		title := q.Get("track_name")
		if title == "" {
			title = q.Get("q")
		}
		if strings.Contains(title, "Missing Lyrics") {
			_ = json.NewEncoder(w).Encode(lrclibEntry{
				TrackName:    "Missing Lyrics",
				ArtistName:   "Artist One",
				Duration:     1,
				SyncedLyrics: "[00:00.00]Downloaded Line One\n[00:00.80]Downloaded Line Two\n",
			})
			return
		}
		if strings.Contains(title, "Missed Song") && serveMissed.Load() {
			_ = json.NewEncoder(w).Encode(lrclibEntry{
				TrackName:    "Missed Song",
				ArtistName:   "Artist One",
				Duration:     1,
				SyncedLyrics: "[00:00.00]Manual Retry Line\n",
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	svc := newMusicService()
	defer svc.shutdown()
	svc.lyricsFetcher = NewLyricsFetcher(srv.Client())
	svc.lyricsFetcher.lrclibBase = srv.URL
	svc.lyricsFetcher.neteaseBase = ""

	if err := svc.initRuntime(context.Background(), nil, dataDir, "en", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.store.AddFolder(musicDir); err != nil {
		t.Fatal(err)
	}
	svc.scanLibrarySync()

	_, tracks, _, _, _, _, _ := svc.store.Snapshot(nil)
	byPath := make(map[string]Track, len(tracks))
	for _, tr := range tracks {
		byPath[tr.Path] = tr
	}
	trMissing := byPath[wavNoLRC]
	trExisting := byPath[wavWithLRC]
	trMissed := byPath[wavMissed]

	// 1. Playing track without lyrics auto-downloads, writes sidecar .lrc, updates engine & miniplayer.
	playParams, _ := json.Marshal(map[string]any{"trackId": trMissing.ID})
	if _, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "player.playTrack",
		Params: playParams,
	}); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if len(svc.engine.State().Lyrics) > 0 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if got := svc.engine.State().Lyrics; len(got) != 2 || got[0].Text != "Downloaded Line One" {
		t.Fatalf("expected downloaded lyrics in engine state, got %+v", got)
	}
	if disk := LoadSidecarLRC(wavNoLRC); !strings.Contains(disk, "Downloaded Line One") {
		t.Fatalf("expected sibling .lrc written on disk, got %q", disk)
	}
	if stored, ok := svc.store.TrackByID(trMissing.ID, nil); !ok || !strings.Contains(stored.Lyrics, "Downloaded Line One") {
		t.Fatalf("expected lyrics persisted in store, got ok=%v track=%+v", ok, stored)
	}
	ui, err := svc.handleUIRender(context.Background(), nil, hylaplugin.UIRenderParams{SlotID: miniSlotID, Locale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	uiJSON, _ := json.Marshal(ui.Root)
	if !strings.Contains(string(uiJSON), "Downloaded Line One") {
		t.Fatalf("expected active downloaded lyric in miniplayer UI, got %s", string(uiJSON))
	}

	// 2. Playing track that already has lyrics makes 0 HTTP requests.
	beforeExisting := reqCount.Load()
	playExisting, _ := json.Marshal(map[string]any{"trackId": trExisting.ID})
	if _, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "player.playTrack",
		Params: playExisting,
	}); err != nil {
		t.Fatal(err)
	}
	waitEngineLoaded(t, svc.engine)
	time.Sleep(80 * time.Millisecond)
	if after := reqCount.Load(); after != beforeExisting {
		t.Fatalf("expected 0 HTTP requests for track with existing lyrics, got %d new requests", after-beforeExisting)
	}

	// 3. Playing with auto_fetch_lyrics=false makes 0 HTTP requests.
	svc.mu.Lock()
	svc.applySettingsLocked(map[string]any{"auto_fetch_lyrics": false})
	svc.mu.Unlock()

	beforeDisabled := reqCount.Load()
	playMissed, _ := json.Marshal(map[string]any{"trackId": trMissed.ID})
	if _, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "player.playTrack",
		Params: playMissed,
	}); err != nil {
		t.Fatal(err)
	}
	waitEngineLoaded(t, svc.engine)
	time.Sleep(80 * time.Millisecond)
	if after := reqCount.Load(); after != beforeDisabled {
		t.Fatalf("expected 0 HTTP requests when auto_fetch_lyrics=false, got %d new requests", after-beforeDisabled)
	}

	// 4. Enable auto_fetch_lyrics=true: miss is cached on first failure; manual lyrics.fetch bypasses cache.
	svc.mu.Lock()
	svc.applySettingsLocked(map[string]any{"auto_fetch_lyrics": true})
	svc.mu.Unlock()

	if _, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "player.playTrack",
		Params: playMissed,
	}); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		svc.lyricsMu.Lock()
		missed := svc.lyricsMissed[trMissed.ID]
		inFlight := svc.lyricsInFlight[trMissed.ID]
		svc.lyricsMu.Unlock()
		if missed && !inFlight {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	svc.lyricsMu.Lock()
	wasMissed := svc.lyricsMissed[trMissed.ID]
	svc.lyricsMu.Unlock()
	if !wasMissed {
		t.Fatal("expected failed auto-fetch to be recorded in lyricsMissed")
	}

	beforeReplayMissed := reqCount.Load()
	if _, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "player.playTrack",
		Params: playMissed,
	}); err != nil {
		t.Fatal(err)
	}
	waitEngineLoaded(t, svc.engine)
	time.Sleep(80 * time.Millisecond)
	if after := reqCount.Load(); after != beforeReplayMissed {
		t.Fatalf("expected missed cache to suppress repeat auto-fetch, got %d requests", after-beforeReplayMissed)
	}

	serveMissed.Store(true)
	fetchParams, _ := json.Marshal(map[string]any{"trackId": trMissed.ID})
	fetchRes, err := svc.handleWebRPC(context.Background(), nil, hylaplugin.WebViewRPCParams{
		Method: "lyrics.fetch",
		Params: fetchParams,
	})
	if err != nil {
		t.Fatal(err)
	}
	rawFetch, _ := json.Marshal(fetchRes.Data)
	var fetchOut struct {
		Found  bool   `json:"found"`
		Source string `json:"source"`
	}
	if err := json.Unmarshal(rawFetch, &fetchOut); err != nil {
		t.Fatal(err)
	}
	if !fetchOut.Found || fetchOut.Source != "lrclib" {
		t.Fatalf("expected manual lyrics.fetch to bypass miss cache and succeed, got %s", string(rawFetch))
	}
	if disk := LoadSidecarLRC(wavMissed); !strings.Contains(disk, "Manual Retry Line") {
		t.Fatalf("expected manual fetch to write sidecar .lrc, got %q", disk)
	}
}
