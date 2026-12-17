package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/smallnest/hyla-plugins/internal/pluginkit"
	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

func (s *podcastService) rpcBootstrap(ctx context.Context, st *Store, ms *MediaServer, loc string) map[string]any {
	feeds, eps, vocab, stats, queue := st.Snapshot()
	outFeeds := make([]Feed, len(feeds))
	for i, f := range feeds {
		outFeeds[i] = s.enrichFeed(ms, f)
	}
	outEps := make([]Episode, len(eps))
	for i, ep := range eps {
		outEps[i] = s.enrichEpisode(ms, ep)
	}
	disc := s.enrichDiscover(ms, curatedDiscoverList())
	return map[string]any{
		"locale":       loc,
		"mediaBaseUrl": ms.BaseURL(),
		"feeds":        outFeeds,
		"episodes":     outEps,
		"queue":        queue,
		"vocab":        vocab,
		"stats":        stats,
		"discover":     disc,
		"settings":     s.getConfig(),
		"activeJobs":   s.activeJobsList(),
		"storage":      st.StorageUsage(),
	}
}

func (s *podcastService) subscribe(ctx context.Context, st *Store, rawInput, discoverID, category string) (Feed, []Episode, error) {
	input := strings.TrimSpace(rawInput)
	var discItem *DiscoverItem
	if discoverID != "" {
		for _, item := range curatedDiscoverList() {
			if item.ID == discoverID {
				cp := item
				discItem = &cp
				break
			}
		}
		if discItem == nil {
			return Feed{}, nil, fmt.Errorf("discover entry %q not found", discoverID)
		}
		if input == "" {
			input = discItem.FeedURL
		}
		if category == "" {
			category = discItem.Category
		}
	}
	if input == "" {
		return Feed{}, nil, fmt.Errorf("subscription URL is empty")
	}

	client := s.httpClient(30 * time.Second)
	feed, eps, err := ResolveAndFetchInput(ctx, client, s.itunesBaseURL, input)
	if err != nil && discItem != nil && discItem.ITunesID != "" {
		if fbURL, art, lerr := LookupITunesFeed(ctx, client, s.itunesBaseURL, discItem.ITunesID); lerr == nil {
			if rf, reps, rerr := fetchAndParseFeed(ctx, client, fbURL, "apple"); rerr == nil {
				feed, eps, err = rf, reps, nil
				if feed.ArtworkURL == "" && art != "" {
					feed.ArtworkURL = art
				}
			}
		}
	}
	if err != nil {
		return Feed{}, nil, err
	}
	if category != "" {
		feed.Category = category
	}
	if discItem != nil && feed.ArtworkURL == "" && discItem.ArtworkURL != "" {
		feed.ArtworkURL = discItem.ArtworkURL
	}
	return st.UpsertFeedAndEpisodes(feed, eps)
}

func (s *podcastService) refreshSingleFeed(ctx context.Context, st *Store, f Feed) (Feed, []Episode, error) {
	if f.SourceType == "direct" || strings.HasPrefix(f.FeedURL, "direct://") {
		return f, nil, nil
	}
	client := s.httpClient(30 * time.Second)
	fetched, eps, err := resolveFeed(ctx, client, s.itunesBaseURL, f.FeedURL, f.SiteURL)
	if err != nil {
		return Feed{}, nil, err
	}
	fetched.ID = f.ID
	fetched.SubscribedAt = f.SubscribedAt
	if fetched.Category == "" {
		fetched.Category = f.Category
	}
	if fetched.SourceType == "" {
		fetched.SourceType = f.SourceType
	}
	return st.UpsertFeedAndEpisodes(fetched, eps)
}

func (s *podcastService) loadEpisodeDetail(ctx context.Context, st *Store, epID string) (Episode, EpisodeDetail, error) {
	ep, ok := st.GetEpisode(epID)
	if !ok {
		return Episode{}, EpisodeDetail{}, hylaplugin.NewError(hylaplugin.ErrCodeTargetNotFound, "episode not found")
	}
	det, err := st.LoadDetail(epID)
	if err != nil {
		return Episode{}, EpisodeDetail{}, err
	}

	needSave := false
	var fetchedSegs []TranscriptSegment
	var fetchedSource string
	var fetchedChapters []Chapter

	if len(det.Segments) == 0 && ep.TranscriptURL != "" {
		tctx, cancel := context.WithTimeout(ctx, 12*time.Second)
		b, _, terr := fetchBytes(tctx, s.httpClient(12*time.Second), ep.TranscriptURL, 8<<20)
		cancel()
		if terr == nil {
			if segs := ParseTranscriptAuto(b, ep.TranscriptType, ep.TranscriptURL); len(segs) > 0 {
				fetchedSegs = segs
				fetchedSource = "rss"
				needSave = true
			}
		} else {
			log.Printf("fetch transcript %s: %v", ep.TranscriptURL, terr)
		}
	}

	if len(ep.Chapters) == 0 && len(det.Chapters) == 0 && ep.ChaptersURL != "" {
		cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		b, _, cerr := fetchBytes(cctx, s.httpClient(10*time.Second), ep.ChaptersURL, 2<<20)
		cancel()
		if cerr == nil {
			if ch, perr := ParsePodcastChaptersJSON(b); perr == nil && len(ch) > 0 {
				fetchedChapters = ch
				needSave = true
			}
		}
	}

	if needSave {
		det, err = st.UpdateEpisodeDetail(epID, func(_ *Episode, d *EpisodeDetail) {
			if len(fetchedSegs) > 0 {
				d.Segments = fetchedSegs
				d.TranscriptSource = fetchedSource
			}
			if len(fetchedChapters) > 0 {
				d.Chapters = fetchedChapters
			}
		})
		if err != nil {
			return Episode{}, EpisodeDetail{}, err
		}
		if refreshed, ok := st.GetEpisode(epID); ok {
			ep = refreshed
		}
	}
	if len(det.Chapters) == 0 && len(ep.Chapters) > 0 {
		det.Chapters = ep.Chapters
	}
	return ep, det, nil
}

func (s *podcastService) handleAction(ctx context.Context, host *hylaplugin.Host, p hylaplugin.ActionInvokeParams) (hylaplugin.ActionInvokeResult, error) {
	if p.ActionID != "" && p.ActionID != "open" && p.ActionID != pluginID+".open" {
		return hylaplugin.ActionInvokeResult{}, hylaplugin.NewError(hylaplugin.ErrCodeMethodNotFound, "unknown action: "+p.ActionID)
	}
	loc := s.resolveLocale(p.Locale)
	st, err := host.GetState(ctx)
	if err != nil {
		return hylaplugin.ActionInvokeResult{}, err
	}
	sess := pluginkit.FindSession(st, p.SessionID, p.PaneID)
	var sessID, splitID string
	if sess != nil {
		sessID = sess.ID
		splitID = p.PaneID
		if splitID == "" {
			splitID = sess.Focus
		}
		if splitID == "" {
			splitID = st.FocusedPane
		}
	}
	if err := host.OpenPane(ctx, hylaplugin.UIOpenPaneParams{
		Session:       sessID,
		Split:         splitID,
		Plugin:        pluginID,
		View:          slotID,
		Title:         localizedPodcastTitle(loc),
		Direction:     "right",
		FocusExisting: true,
	}); err != nil {
		return hylaplugin.ActionInvokeResult{}, err
	}
	return hylaplugin.ActionInvokeResult{OK: true}, nil
}

func (s *podcastService) handleWebRPC(ctx context.Context, host *hylaplugin.Host, p hylaplugin.WebViewRPCParams) (hylaplugin.WebViewRPCResult, error) {
	loc := s.resolveLocale(p.Locale)
	st, ms, err := s.ensureStore()
	if err != nil {
		return hylaplugin.WebViewRPCResult{}, err
	}

	var data any
	switch p.Method {
	case "podcast.bootstrap":
		data = s.rpcBootstrap(ctx, st, ms, loc)

	case "podcast.search":
		var req struct {
			Query   string `json:"query"`
			Country string `json:"country"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		results, rerr := SearchITunes(ctx, s.httpClient(20*time.Second), s.itunesBaseURL, req.Query, req.Country)
		if rerr != nil {
			return hylaplugin.WebViewRPCResult{}, rerr
		}
		for i := range results {
			if results[i].ArtworkURL != "" && ms != nil {
				results[i].CoverURL = ms.RegisterCover(results[i].ArtworkURL)
			}
		}
		data = map[string]any{"results": results}

	case "podcast.subscribe":
		var req struct {
			Input      string `json:"input"`
			DiscoverID string `json:"discoverId"`
			Category   string `json:"category"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		feed, eps, serr := s.subscribe(ctx, st, req.Input, req.DiscoverID, req.Category)
		if serr != nil {
			return hylaplugin.WebViewRPCResult{}, serr
		}
		outEps := make([]Episode, len(eps))
		for i, ep := range eps {
			outEps[i] = s.enrichEpisode(ms, ep)
		}
		data = map[string]any{
			"feed":     s.enrichFeed(ms, feed),
			"episodes": outEps,
		}

	case "podcast.unsubscribe":
		var req struct {
			FeedID string `json:"feedId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if rerr := st.RemoveFeed(req.FeedID); rerr != nil {
			return hylaplugin.WebViewRPCResult{}, rerr
		}
		data = s.rpcBootstrap(ctx, st, ms, loc)

	case "podcast.refreshFeeds":
		var req struct {
			FeedID string `json:"feedId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if req.FeedID != "" {
			f, ok := st.GetFeed(req.FeedID)
			if !ok {
				return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeTargetNotFound, "feed not found")
			}
			updated, eps, rerr := s.refreshSingleFeed(ctx, st, f)
			if rerr != nil {
				return hylaplugin.WebViewRPCResult{}, rerr
			}
			outEps := make([]Episode, len(eps))
			for i, ep := range eps {
				outEps[i] = s.enrichEpisode(ms, ep)
			}
			data = map[string]any{
				"feed":     s.enrichFeed(ms, updated),
				"episodes": outEps,
			}
		} else {
			job := s.startJob("refresh", "", "Refreshing feeds…")
			s.bgWG.Add(1)
			go func() {
				defer s.bgWG.Done()
				s.runRefreshAllJob(job, st)
			}()
			data = map[string]any{"job": job}
		}

	case "podcast.importOPML":
		var req struct {
			XML string `json:"xml"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		entries, perr := ParseOPML([]byte(req.XML))
		if perr != nil {
			return hylaplugin.WebViewRPCResult{}, perr
		}
		added, failedList := s.importOPMLFeeds(ctx, st, entries)
		data = map[string]any{
			"added":     added,
			"total":     len(entries),
			"failed":    failedList,
			"bootstrap": s.rpcBootstrap(ctx, st, ms, loc),
		}

	case "podcast.exportOPML":
		feeds, _, _, _, _ := st.Snapshot()
		data = map[string]any{"opml": ExportOPML(feeds)}

	case "podcast.episodeDetail":
		var req struct {
			EpisodeID string `json:"episodeId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		ep, det, derr := s.loadEpisodeDetail(ctx, st, req.EpisodeID)
		if derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		data = map[string]any{
			"episode": s.enrichEpisode(ms, ep),
			"detail":  det,
		}

	case "podcast.saveProgress":
		var req struct {
			EpisodeID      string  `json:"episodeId"`
			PositionSec    float64 `json:"positionSec"`
			DurationSec    float64 `json:"durationSec"`
			Completed      bool    `json:"completed"`
			PlayedDeltaSec float64 `json:"playedDeltaSec"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		ep, stats, perr := st.SaveProgress(req.EpisodeID, req.PositionSec, req.DurationSec, req.Completed, req.PlayedDeltaSec)
		if perr != nil {
			return hylaplugin.WebViewRPCResult{}, perr
		}
		data = map[string]any{
			"episode": s.enrichEpisode(ms, ep),
			"stats":   stats,
		}

	case "podcast.toggleFavorite":
		var req struct {
			EpisodeID string `json:"episodeId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		ep, terr := st.ToggleFavorite(req.EpisodeID)
		if terr != nil {
			return hylaplugin.WebViewRPCResult{}, terr
		}
		data = map[string]any{"episode": s.enrichEpisode(ms, ep)}

	case "podcast.queueSet":
		var req struct {
			Queue []string `json:"queue"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		q, qerr := st.SetQueue(req.Queue)
		if qerr != nil {
			return hylaplugin.WebViewRPCResult{}, qerr
		}
		data = map[string]any{"queue": q}

	case "podcast.downloadEpisode":
		var req struct {
			EpisodeID string `json:"episodeId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		ep, ok := st.GetEpisode(req.EpisodeID)
		if !ok {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeTargetNotFound, "episode not found")
		}
		job := s.startJob("download", ep.ID, "Downloading episode…")
		s.bgWG.Add(1)
		go func() {
			defer s.bgWG.Done()
			s.runDownloadJob(job, st, ms, ep)
		}()
		data = map[string]any{"job": job}

	case "podcast.deleteDownload":
		var req struct {
			EpisodeID string `json:"episodeId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		ep, ok := st.GetEpisode(req.EpisodeID)
		if !ok {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeTargetNotFound, "episode not found")
		}
		if ep.DownloadedFile != "" {
			_ = os.Remove(st.DownloadPath(ep.DownloadedFile))
		}
		updated, derr := st.SetDownload(ep.ID, "", 0)
		if derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		data = map[string]any{
			"episode": s.enrichEpisode(ms, updated),
			"storage": st.StorageUsage(),
		}

	case "podcast.clearCache":
		info, cerr := st.ClearDownloadsAndCovers()
		if cerr != nil {
			return hylaplugin.WebViewRPCResult{}, cerr
		}
		data = map[string]any{
			"storage":   info,
			"bootstrap": s.rpcBootstrap(ctx, st, ms, loc),
		}

	case "podcast.importTranscript":
		var req struct {
			EpisodeID string `json:"episodeId"`
			Content   string `json:"content"`
			Format    string `json:"format"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		segs := ParseTranscriptAuto([]byte(req.Content), req.Format, "")
		if len(segs) == 0 {
			return hylaplugin.WebViewRPCResult{}, fmt.Errorf("no transcript segments found in pasted text")
		}
		det, uerr := st.UpdateEpisodeDetail(req.EpisodeID, func(ep *Episode, det *EpisodeDetail) {
			det.Segments = segs
			det.TranscriptSource = "imported"
		})
		if uerr != nil {
			return hylaplugin.WebViewRPCResult{}, uerr
		}
		data = map[string]any{"detail": det}

	case "podcast.translateTranscript":
		var req struct {
			EpisodeID  string `json:"episodeId"`
			TargetLang string `json:"targetLang"`
			Force      bool   `json:"force"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if _, ok := st.GetEpisode(req.EpisodeID); !ok {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeTargetNotFound, "episode not found")
		}
		job := s.startJob("translate", req.EpisodeID, "Translating transcript…")
		s.bgWG.Add(1)
		go func() {
			defer s.bgWG.Done()
			s.runTranslateJob(job, st, req.EpisodeID, req.TargetLang, req.Force)
		}()
		data = map[string]any{"job": job}

	case "podcast.transcribeEpisode":
		var req struct {
			EpisodeID string `json:"episodeId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		ep, ok := st.GetEpisode(req.EpisodeID)
		if !ok {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeTargetNotFound, "episode not found")
		}
		job := s.startJob("transcribe", ep.ID, "Transcribing audio…")
		s.bgWG.Add(1)
		go func() {
			defer s.bgWG.Done()
			s.runTranscribeJob(job, st, ep)
		}()
		data = map[string]any{"job": job}

	case "podcast.exportTranscript":
		var req struct {
			EpisodeID string `json:"episodeId"`
			Format    string `json:"format"`
			Mode      string `json:"mode"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		ep, ok := st.GetEpisode(req.EpisodeID)
		if !ok {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeTargetNotFound, "episode not found")
		}
		det, derr := st.LoadDetail(ep.ID)
		if derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		data = map[string]any{
			"content": ExportTranscript(ep, det.Segments, req.Format, req.Mode),
		}

	case "podcast.aiGuide":
		var req struct {
			EpisodeID string `json:"episodeId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		ep, ok := st.GetEpisode(req.EpisodeID)
		if !ok {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeTargetNotFound, "episode not found")
		}
		job := s.startJob("guide", ep.ID, "Generating AI guide…")
		s.bgWG.Add(1)
		go func() {
			defer s.bgWG.Done()
			s.runGuideJob(job, st, ep, loc)
		}()
		data = map[string]any{"job": job}

	case "podcast.aiAsk":
		var req struct {
			EpisodeID string `json:"episodeId"`
			Question  string `json:"question"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		if strings.TrimSpace(req.Question) == "" {
			return hylaplugin.WebViewRPCResult{}, fmt.Errorf("question must not be empty")
		}
		ep, ok := st.GetEpisode(req.EpisodeID)
		if !ok {
			return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeTargetNotFound, "episode not found")
		}
		det, derr := st.LoadDetail(ep.ID)
		if derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		ans, aerr := AskEpisode(ctx, s.httpClient(90*time.Second), s.getConfig(), ep, det.Segments, det.Chat, req.Question, loc)
		if aerr != nil {
			return hylaplugin.WebViewRPCResult{}, aerr
		}
		now := time.Now().UnixMilli()
		updatedDet, uerr := st.UpdateEpisodeDetail(ep.ID, func(_ *Episode, d *EpisodeDetail) {
			d.Chat = append(d.Chat,
				ChatMessage{Role: "user", Content: strings.TrimSpace(req.Question), CreatedAt: now},
				ChatMessage{Role: "assistant", Content: ans, CreatedAt: time.Now().UnixMilli()},
			)
		})
		if uerr != nil {
			return hylaplugin.WebViewRPCResult{}, uerr
		}
		data = map[string]any{"chat": updatedDet.Chat}

	case "podcast.aiClearChat":
		var req struct {
			EpisodeID string `json:"episodeId"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		updatedDet, uerr := st.UpdateEpisodeDetail(req.EpisodeID, func(_ *Episode, d *EpisodeDetail) {
			d.Chat = nil
		})
		if uerr != nil {
			return hylaplugin.WebViewRPCResult{}, uerr
		}
		data = map[string]any{"chat": updatedDet.Chat}

	case "podcast.wordLookup":
		var req struct {
			Word       string `json:"word"`
			Sentence   string `json:"sentence"`
			TargetLang string `json:"targetLang"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		res, werr := LookupWord(ctx, s.httpClient(15*time.Second), s.getConfig(), s.dictionaryAPIBase, s.googleTransBase, req.Word, req.Sentence, req.TargetLang)
		if werr != nil {
			return hylaplugin.WebViewRPCResult{}, werr
		}
		data = res

	case "podcast.vocabAdd":
		var req VocabEntry
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		list, verr := st.AddVocab(req)
		if verr != nil {
			return hylaplugin.WebViewRPCResult{}, verr
		}
		data = map[string]any{"vocab": list}

	case "podcast.vocabDelete":
		var req struct {
			ID string `json:"id"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		list, verr := st.DeleteVocab(req.ID)
		if verr != nil {
			return hylaplugin.WebViewRPCResult{}, verr
		}
		data = map[string]any{"vocab": list}

	case "podcast.vocabReview":
		var req struct {
			ID string `json:"id"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		list, verr := st.ReviewVocab(req.ID)
		if verr != nil {
			return hylaplugin.WebViewRPCResult{}, verr
		}
		data = map[string]any{"vocab": list}

	case "podcast.vocabExportCSV":
		_, _, vocab, _, _ := st.Snapshot()
		data = map[string]any{"csv": exportVocabCSV(vocab)}

	case "podcast.saveSettings":
		var req struct {
			AutoPauseOnAgent *bool   `json:"autoPauseOnAgent"`
			AIProvider       *string `json:"aiProvider"`
			AIBaseURL        *string `json:"aiBaseUrl"`
			AIModel          *string `json:"aiModel"`
			AIAPIKey         *string `json:"aiApiKey"`
			TranslateEngine  *string `json:"translateEngine"`
			ASRBaseURL       *string `json:"asrBaseUrl"`
			ASRModel         *string `json:"asrModel"`
			ASRAPIKey        *string `json:"asrApiKey"`
			HTTPProxy        *string `json:"httpProxy"`
		}
		if derr := pluginkit.DecodeParams(p.Params, &req); derr != nil {
			return hylaplugin.WebViewRPCResult{}, derr
		}
		settingsMap := map[string]any{}
		secretsMap := map[string]string{}
		if req.AutoPauseOnAgent != nil {
			settingsMap["auto_pause_on_agent"] = *req.AutoPauseOnAgent
		}
		if req.AIProvider != nil {
			settingsMap["ai_provider"] = strings.TrimSpace(*req.AIProvider)
		}
		if req.AIBaseURL != nil {
			settingsMap["ai_base_url"] = strings.TrimSpace(*req.AIBaseURL)
		}
		if req.AIModel != nil {
			settingsMap["ai_model"] = strings.TrimSpace(*req.AIModel)
		}
		if req.TranslateEngine != nil {
			settingsMap["translate_engine"] = strings.TrimSpace(*req.TranslateEngine)
		}
		if req.ASRBaseURL != nil {
			settingsMap["asr_base_url"] = strings.TrimSpace(*req.ASRBaseURL)
		}
		if req.ASRModel != nil {
			settingsMap["asr_model"] = strings.TrimSpace(*req.ASRModel)
		}
		if req.HTTPProxy != nil {
			settingsMap["http_proxy"] = strings.TrimSpace(*req.HTTPProxy)
		}
		if req.AIAPIKey != nil && strings.TrimSpace(*req.AIAPIKey) != "" {
			secretsMap["ai_api_key"] = strings.TrimSpace(*req.AIAPIKey)
		}
		if req.ASRAPIKey != nil && strings.TrimSpace(*req.ASRAPIKey) != "" {
			secretsMap["asr_api_key"] = strings.TrimSpace(*req.ASRAPIKey)
		}
		if len(settingsMap) > 0 || len(secretsMap) > 0 {
			if serr := host.SetSettings(ctx, settingsMap, secretsMap); serr != nil {
				return hylaplugin.WebViewRPCResult{}, serr
			}
			s.reloadSettings(ctx)
		}
		data = map[string]any{"settings": s.getConfig()}

	default:
		return hylaplugin.WebViewRPCResult{}, hylaplugin.NewError(hylaplugin.ErrCodeMethodNotFound, "unknown method: "+p.Method)
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return hylaplugin.WebViewRPCResult{}, err
	}
	return hylaplugin.WebViewRPCResult{Data: raw}, nil
}
