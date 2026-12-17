package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/smallnest/hyla-plugins/internal/pluginkit"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

// pluginVersion must equal the version in hyla-plugin.toml. The build script
// overrides it with -ldflags -X main.pluginVersion=<manifest version>.
var pluginVersion = "1.0.0"

const (
	pluginID = "hyla.podcast"
	slotID   = "podcast"
)

type JobStatus struct {
	ID       string              `json:"id"`
	Kind     string              `json:"kind"` // "download" | "translate" | "transcribe" | "guide" | "refresh"
	TargetID string              `json:"targetId,omitempty"`
	State    string              `json:"state"` // "running" | "done" | "error"
	Progress int                 `json:"progress"`
	Message  string              `json:"message,omitempty"`
	Error    string              `json:"error,omitempty"`
	Segments []TranscriptSegment `json:"segments,omitempty"`
	Guide    *AIGuide            `json:"guide,omitempty"`
	Episode  *Episode            `json:"episode,omitempty"`
	Storage  *StorageInfo        `json:"storage,omitempty"`
}

type podcastService struct {
	mu           sync.RWMutex
	host         *hylaplugin.Host
	store        *Store
	media        *MediaServer
	locale       string
	cfg          AIConfig
	workingPanes map[string]bool
	jobs         map[string]JobStatus
	jobSeq       int
	bgCtx        context.Context
	bgCancel     context.CancelFunc
	bgWG         sync.WaitGroup

	// Overridable base URLs for unit tests.
	itunesBaseURL     string
	googleTransBase   string
	dictionaryAPIBase string
}

func newPodcastService() *podcastService {
	bgCtx, bgCancel := context.WithCancel(context.Background())
	return &podcastService{
		locale:       "en",
		cfg:          buildAIConfig(nil, nil, nil),
		workingPanes: map[string]bool{},
		jobs:         map[string]JobStatus{},
		bgCtx:        bgCtx,
		bgCancel:     bgCancel,
	}
}

func (s *podcastService) shutdown() {
	s.bgCancel()
	s.bgWG.Wait()
	s.mu.Lock()
	ms := s.media
	s.media = nil
	s.mu.Unlock()
	if ms != nil {
		ms.Close()
	}
}

func (s *podcastService) initRuntime(ctx context.Context, host *hylaplugin.Host, dataDir, locale string, settings map[string]any) error {
	if strings.TrimSpace(locale) != "" {
		s.setLocale(locale)
	}
	if strings.TrimSpace(dataDir) == "" {
		var err error
		dataDir, err = os.MkdirTemp("", "hyla-podcast-data-*")
		if err != nil {
			return err
		}
	}
	store, err := NewStore(dataDir)
	if err != nil {
		return err
	}
	ms, err := NewMediaServer(store, func() string {
		return s.getConfig().HTTPProxy
	})
	if err != nil {
		return err
	}

	s.mu.Lock()
	oldMedia := s.media
	s.host = host
	s.store = store
	s.media = ms
	s.cfg = buildAIConfig(settings, nil, nil)
	s.mu.Unlock()
	if oldMedia != nil {
		oldMedia.Close()
	}

	// Best-effort initial settings & secrets fetch; do not fail initialize if secrets permission is ungranted.
	s.bgWG.Add(1)
	go func() {
		defer s.bgWG.Done()
		rctx, cancel := context.WithTimeout(s.bgCtx, 5*time.Second)
		defer cancel()
		s.reloadSettings(rctx)
	}()
	return nil
}

func (s *podcastService) ensureStore() (*Store, *MediaServer, error) {
	s.mu.RLock()
	st, ms := s.store, s.media
	s.mu.RUnlock()
	if st != nil {
		return st, ms, nil
	}
	if err := s.initRuntime(context.Background(), s.host, "", s.locale, nil); err != nil {
		return nil, nil, err
	}
	s.mu.RLock()
	st, ms = s.store, s.media
	s.mu.RUnlock()
	return st, ms, nil
}

func (s *podcastService) setLocale(loc string) string {
	norm := pluginkit.NormalizeLocale(loc)
	s.mu.Lock()
	s.locale = norm
	s.mu.Unlock()
	return norm
}

func (s *podcastService) resolveLocale(reqLoc string) string {
	if strings.TrimSpace(reqLoc) != "" {
		return s.setLocale(reqLoc)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.locale == "" {
		return "en"
	}
	return s.locale
}

func (s *podcastService) getConfig() AIConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

func (s *podcastService) reloadSettings(ctx context.Context) {
	s.mu.RLock()
	h := s.host
	s.mu.RUnlock()
	if h == nil {
		return
	}
	res, err := h.GetSettings(ctx, true)
	if err != nil {
		res, err = h.GetSettings(ctx, false)
	}
	if err != nil || res == nil {
		return
	}
	cfg := buildAIConfig(res.Settings, res.Secrets, res.SecretsSet)
	s.mu.Lock()
	s.cfg = cfg
	s.mu.Unlock()
}

func (s *podcastService) httpClient(timeout time.Duration) *http.Client {
	return httpClient(s.getConfig().HTTPProxy, timeout)
}

func (s *podcastService) emitEvent(event string, data any) {
	s.mu.RLock()
	h := s.host
	s.mu.RUnlock()
	if h == nil {
		return
	}
	ctx, cancel := context.WithTimeout(s.bgCtx, 3*time.Second)
	defer cancel()
	_ = h.WebViewEmit(ctx, slotID, event, data)
}

func (s *podcastService) startJob(kind, targetID, msg string) JobStatus {
	s.mu.Lock()
	s.jobSeq++
	id := fmt.Sprintf("job-%d", s.jobSeq)
	job := JobStatus{
		ID:       id,
		Kind:     kind,
		TargetID: targetID,
		State:    "running",
		Progress: 0,
		Message:  msg,
	}
	s.jobs[id] = job
	s.mu.Unlock()
	s.emitEvent("podcast.job", job)
	return job
}

func (s *podcastService) updateJob(job JobStatus) {
	s.mu.Lock()
	if job.State == "done" || job.State == "error" {
		delete(s.jobs, job.ID)
	} else {
		s.jobs[job.ID] = job
	}
	s.mu.Unlock()
	s.emitEvent("podcast.job", job)
}

func (s *podcastService) activeJobsList() []JobStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]JobStatus, 0, len(s.jobs))
	for _, j := range s.jobs {
		out = append(out, j)
	}
	return out
}

func (s *podcastService) enrichFeed(ms *MediaServer, f Feed) Feed {
	if ms != nil && f.ArtworkURL != "" {
		f.CoverURL = ms.RegisterCover(f.ArtworkURL)
	}
	return f
}

func (s *podcastService) enrichEpisode(ms *MediaServer, ep Episode) Episode {
	if ms != nil {
		ep.PlayURL = ms.PlayURL(ep.ID)
		if ep.ImageURL != "" {
			ep.CoverURL = ms.RegisterCover(ep.ImageURL)
		}
	}
	return ep
}

func (s *podcastService) enrichDiscover(ms *MediaServer, list []DiscoverItem) []DiscoverItem {
	out := make([]DiscoverItem, len(list))
	copy(out, list)
	for i := range out {
		if ms != nil && out[i].ArtworkURL != "" {
			out[i].CoverURL = ms.RegisterCover(out[i].ArtworkURL)
		}
	}
	return out
}

func (s *podcastService) runRefreshAllJob(job JobStatus, st *Store) {
	feeds, _, _, _, _ := st.Snapshot()
	if len(feeds) == 0 {
		job.State = "done"
		job.Progress = 100
		s.updateJob(job)
		return
	}
	ctx, cancel := context.WithTimeout(s.bgCtx, 3*time.Minute)
	defer cancel()

	for i, f := range feeds {
		if ctx.Err() != nil {
			job.State = "error"
			job.Error = ctx.Err().Error()
			s.updateJob(job)
			return
		}
		job.Message = f.Title
		job.Progress = (i * 100) / len(feeds)
		s.updateJob(job)
		if _, _, err := s.refreshSingleFeed(ctx, st, f); err != nil {
			log.Printf("refresh feed %s: %v", f.Title, err)
		}
	}
	job.State = "done"
	job.Progress = 100
	job.Message = ""
	s.updateJob(job)
}

func (s *podcastService) runDownloadJob(job JobStatus, st *Store, ms *MediaServer, ep Episode) {
	ctx, cancel := context.WithTimeout(s.bgCtx, 30*time.Minute)
	defer cancel()

	fileName, size, err := s.downloadAudioTo(ctx, st.downloadsDir(), ep, func(pct int) {
		job.Progress = pct
		s.updateJob(job)
	})
	if err != nil {
		job.State = "error"
		job.Error = err.Error()
		s.updateJob(job)
		return
	}

	updated, serr := st.SetDownload(ep.ID, fileName, size)
	if serr != nil {
		job.State = "error"
		job.Error = serr.Error()
		s.updateJob(job)
		return
	}
	enriched := s.enrichEpisode(ms, updated)
	storage := st.StorageUsage()
	job.State = "done"
	job.Progress = 100
	job.Episode = &enriched
	job.Storage = &storage
	s.updateJob(job)
}

func (s *podcastService) downloadAudioTo(ctx context.Context, dir string, ep Episode, onPct func(int)) (string, int64, error) {
	u, err := validateHTTPURL(ep.AudioURL)
	if err != nil {
		return "", 0, err
	}
	ext := strings.ToLower(path.Ext(u.Path))
	if ext == "" || len(ext) > 6 {
		ext = ".mp3"
	}
	finalName := ep.ID + ext
	finalPath := filepath.Join(dir, finalName)

	req, err := newHTTPRequest(ctx, http.MethodGet, ep.AudioURL, nil)
	if err != nil {
		return "", 0, err
	}
	resp, err := s.httpClient(0).Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", 0, fmt.Errorf("download HTTP %s", resp.Status)
	}

	tmp, err := os.CreateTemp(dir, ".dl-*")
	if err != nil {
		return "", 0, err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	total := resp.ContentLength
	var written int64
	buf := make([]byte, 32<<10)
	lastEmit := time.Now()
	lastPct := -1

	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := tmp.Write(buf[:n]); werr != nil {
				return "", 0, werr
			}
			written += int64(n)
			if total > 0 && onPct != nil {
				pct := int((written * 100) / total)
				if pct > 99 {
					pct = 99
				}
				if pct != lastPct && time.Since(lastEmit) >= 250*time.Millisecond {
					lastPct = pct
					lastEmit = time.Now()
					onPct(pct)
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return "", 0, rerr
		}
	}
	if err := tmp.Close(); err != nil {
		return "", 0, err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return "", 0, err
	}
	cleanup = false
	return finalName, written, nil
}

func (s *podcastService) runTranslateJob(job JobStatus, st *Store, epID, targetLang string, force bool) {
	ctx, cancel := context.WithTimeout(s.bgCtx, 10*time.Minute)
	defer cancel()

	det, err := st.LoadDetail(epID)
	if err != nil {
		job.State = "error"
		job.Error = err.Error()
		s.updateJob(job)
		return
	}
	if len(det.Segments) == 0 {
		job.State = "error"
		job.Error = "no transcript segments to translate"
		s.updateJob(job)
		return
	}

	cfg := s.getConfig()
	batchCount := 0
	lastPersist := time.Now()
	translated, err := TranslateSegmentsProgressive(ctx, s.httpClient(60*time.Second), cfg, s.googleTransBase, det.Segments, targetLang, force, func(done, total int, partial []TranscriptSegment) {
		batchCount++
		if total > 0 {
			job.Progress = (done * 100) / total
			job.Message = fmt.Sprintf("Translating %d/%d…", done, total)
		}
		if partial != nil && (batchCount == 1 || done == total || batchCount%3 == 0 || time.Since(lastPersist) >= 2*time.Second) {
			if _, serr := st.UpdateEpisodeDetail(epID, func(_ *Episode, d *EpisodeDetail) {
				d.Segments = partial
			}); serr == nil {
				job.Segments = partial
				lastPersist = time.Now()
			}
		} else {
			job.Segments = nil
		}
		s.updateJob(job)
	})
	if err != nil {
		job.Segments = nil
		job.State = "error"
		job.Error = err.Error()
		s.updateJob(job)
		return
	}

	updated, uerr := st.UpdateEpisodeDetail(epID, func(_ *Episode, d *EpisodeDetail) {
		d.Segments = translated
	})
	if uerr != nil {
		job.Segments = nil
		job.State = "error"
		job.Error = uerr.Error()
		s.updateJob(job)
		return
	}
	job.State = "done"
	job.Progress = 100
	job.Message = ""
	job.Segments = updated.Segments
	s.updateJob(job)
}

func (s *podcastService) runTranscribeJob(job JobStatus, st *Store, ep Episode) {
	ctx, cancel := context.WithTimeout(s.bgCtx, 25*time.Minute)
	defer cancel()

	audioPath := ""
	if ep.DownloadedFile != "" {
		cand := st.DownloadPath(ep.DownloadedFile)
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			audioPath = cand
		}
	}
	if audioPath == "" {
		tmpDir, err := os.MkdirTemp("", "hyla-podcast-tr-*")
		if err != nil {
			job.State = "error"
			job.Error = err.Error()
			s.updateJob(job)
			return
		}
		defer os.RemoveAll(tmpDir)
		job.Message = "Downloading audio for transcription…"
		s.updateJob(job)
		fn, _, err := s.downloadAudioTo(ctx, tmpDir, ep, func(pct int) {
			job.Progress = pct / 4
			s.updateJob(job)
		})
		if err != nil {
			job.State = "error"
			job.Error = err.Error()
			s.updateJob(job)
			return
		}
		audioPath = filepath.Join(tmpDir, fn)
	}

	segs, err := TranscribeWithCloudASR(ctx, s.httpClient(5*time.Minute), s.getConfig(), audioPath, func(pct int, msg string) {
		job.Progress = pct
		job.Message = msg
		s.updateJob(job)
	})
	if err != nil {
		job.State = "error"
		job.Error = err.Error()
		s.updateJob(job)
		return
	}

	updated, uerr := st.UpdateEpisodeDetail(ep.ID, func(_ *Episode, d *EpisodeDetail) {
		d.Segments = segs
		d.TranscriptSource = "cloud_asr"
	})
	if uerr != nil {
		job.State = "error"
		job.Error = uerr.Error()
		s.updateJob(job)
		return
	}
	job.State = "done"
	job.Progress = 100
	job.Segments = updated.Segments
	s.updateJob(job)
}

func (s *podcastService) runGuideJob(job JobStatus, st *Store, ep Episode, locale string) {
	ctx, cancel := context.WithTimeout(s.bgCtx, 2*time.Minute)
	defer cancel()

	det, err := st.LoadDetail(ep.ID)
	if err != nil {
		job.State = "error"
		job.Error = err.Error()
		s.updateJob(job)
		return
	}
	guide, err := GenerateGuide(ctx, s.httpClient(90*time.Second), s.getConfig(), ep, det.Segments, locale)
	if err != nil {
		job.State = "error"
		job.Error = err.Error()
		s.updateJob(job)
		return
	}
	updated, uerr := st.UpdateEpisodeDetail(ep.ID, func(_ *Episode, d *EpisodeDetail) {
		d.Guide = guide
	})
	if uerr != nil {
		job.State = "error"
		job.Error = uerr.Error()
		s.updateJob(job)
		return
	}
	job.State = "done"
	job.Progress = 100
	job.Guide = updated.Guide
	s.updateJob(job)
}

func (s *podcastService) handleNotify(ctx context.Context, host *hylaplugin.Host, ev hylaplugin.EventNotifyParams) {
	switch ev.Topic {
	case "locale.changed":
		var data struct {
			Locale string `json:"locale"`
		}
		if json.Unmarshal(ev.Data, &data) == nil && strings.TrimSpace(data.Locale) != "" {
			s.setLocale(data.Locale)
		}
	case "settings.changed":
		s.reloadSettings(ctx)
		s.emitEvent("podcast.settingsChanged", map[string]any{"settings": s.getConfig()})
	case "pane.status":
		var data struct {
			SessionID string `json:"sessionId"`
			PaneID    string `json:"paneId"`
			Status    string `json:"status"`
			Agent     string `json:"agent"`
		}
		if json.Unmarshal(ev.Data, &data) != nil || data.PaneID == "" {
			return
		}
		isWorking := data.Status == string(hylaplugin.StatusWorking)
		s.mu.Lock()
		wasWorking := s.workingPanes[data.PaneID]
		if isWorking {
			s.workingPanes[data.PaneID] = true
		} else {
			delete(s.workingPanes, data.PaneID)
		}
		autoPause := s.cfg.AutoPauseOnAgent
		s.mu.Unlock()

		if autoPause && wasWorking && !isWorking {
			s.emitEvent("podcast.autoPause", map[string]any{
				"sessionId": data.SessionID,
				"paneId":    data.PaneID,
				"agent":     data.Agent,
				"status":    data.Status,
			})
		}
	}
}

func exportVocabCSV(vocab []VocabEntry) string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"Word", "Phonetic", "Meaning", "Sentence", "Translation", "Episode", "Timestamp", "Reviews"})
	for _, v := range vocab {
		_ = w.Write([]string{
			v.Word,
			v.Phonetic,
			v.Meaning,
			v.Sentence,
			v.Translation,
			v.EpisodeTitle,
			formatClockMMSS(v.TimestampSec),
			fmt.Sprintf("%d", v.ReviewCount),
		})
	}
	w.Flush()
	return b.String()
}

func localizedPodcastTitle(locale string) string {
	switch pluginkit.NormalizeLocale(locale) {
	case "zh-Hans":
		return "播客"
	case "ja":
		return "ポッドキャスト"
	default:
		return "Podcast"
	}
}

func newPlugin() *hylaplugin.Plugin {
	svc := newPodcastService()
	return &hylaplugin.Plugin{
		Name:          "Podcast",
		Version:       pluginVersion,
		Capabilities:  []string{"ui.webview"},
		Subscriptions: []string{"pane.status", "session.state", "locale.changed", "settings.changed"},
		OnInitialize: func(ctx context.Context, host *hylaplugin.Host, p hylaplugin.InitializeParams) error {
			return svc.initRuntime(ctx, host, p.DataDir, p.Locale, p.Settings)
		},
		OnAction:     svc.handleAction,
		OnWebViewRPC: svc.handleWebRPC,
		OnNotify:     svc.handleNotify,
		OnShutdown: func(context.Context) {
			svc.shutdown()
		},
	}
}

// Keep unused net/url import avoidance unnecessary — validate query encoding cleanly.
var _ = url.QueryEscape

func main() {
	if err := hylaplugin.Run(newPlugin()); err != nil {
		log.Fatal(err)
	}
}

// importOPMLFeeds subscribes to every feed in an OPML file with at most
// opmlImportWorkers requests in flight. A sequential loop made a large import
// block for minutes. The import stops at the request deadline.
func (s *podcastService) importOPMLFeeds(ctx context.Context, st *Store, entries []OPMLEntry) (int, []string) {
	const opmlImportWorkers = 4
	type result struct {
		url string
		err error
	}
	results := make(chan result, len(entries))
	sem := make(chan struct{}, opmlImportWorkers)
	started := 0
	for _, ent := range entries {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			goto collect
		}
		started++
		s.bgWG.Add(1)
		go func(u string) {
			defer s.bgWG.Done()
			defer func() { <-sem }()
			_, _, err := s.subscribe(ctx, st, u, "", "")
			results <- result{u, err}
		}(ent.FeedURL)
	}
collect:
	added := 0
	var failed []string
	for i := 0; i < started; i++ {
		r := <-results
		if r.err != nil {
			failed = append(failed, r.url)
		} else {
			added++
		}
	}
	if failed == nil {
		failed = []string{}
	}
	return added, failed
}
