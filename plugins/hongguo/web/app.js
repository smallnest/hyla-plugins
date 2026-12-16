(() => {
  "use strict";

  const I18N = {
    "zh-Hans": {
      title: "红果短剧",
      searchPlaceholder: "搜索短剧…",
      history: "历史",
      loadMore: "加载更多",
      loadingMore: "正在加载…",
      refresh: "刷新",
      featured: "精选推荐",
      watchNow: "立即观看",
      continueWatching: "继续观看",
      resume: "继续播放",
      backToList: "列表",
      episodes: "选集",
      epCount: (n) => `${n} 集`,
      epNum: (n) => `第 ${n} 集`,
      epOf: (n, total) => `第 ${n} 集 · 共 ${total} 集`,
      loadedCount: (n) => `已加载 ${n} 部短剧`,
      loadedAll: (n) => `已加载全部 ${n} 部`,
      loadingFeed: "正在加载短剧…",
      loadingEpisodes: "正在加载选集…",
      loadingStream: "正在解析播放地址…",
      decrypting: "正在解密视频…",
      buffering: "缓冲中…",
      noResults: (q) => `没有找到「${q}」相关短剧`,
      noFeed: "暂时无法加载短剧列表",
      noEpisodes: "暂无可播放剧集",
      historyEmpty: "暂无观看记录",
      clearHistory: "清空",
      autoPause: "自动暂停",
      autoPausedNotice: "Agent 已完成工作 · 点击继续观看",
      footerHint: "编码 Agent 完成工作时自动暂停",
      resetDevice: "重置设备",
      tryAgain: "重试",
      pip: "画中画",
      tabAll: "全部",
      tabRecommend: "推荐",
      tabLive: "真人剧",
      tabComic: "漫剧",
      tabRank: "榜单",
      errFfmpeg: "需要安装 ffmpeg 才能解密受保护剧集（macOS: brew install ffmpeg）",
      errAnon: "匿名设备请求受限，请尝试重置设备",
      errDevice: "匿名设备被拒绝，请尝试重置设备",
      errRate: "请求过于频繁，请稍后再试",
      errNet: "网络请求失败",
      errUnavail: "该剧集暂不可播放",
    },
    en: {
      title: "Hongguo Drama",
      searchPlaceholder: "Search dramas…",
      history: "History",
      loadMore: "Load More",
      loadingMore: "Loading more…",
      refresh: "Refresh",
      featured: "Featured",
      watchNow: "Watch Now",
      continueWatching: "Continue Watching",
      resume: "Resume",
      backToList: "List",
      episodes: "Episodes",
      epCount: (n) => `${n} eps`,
      epNum: (n) => `Ep ${n}`,
      epOf: (n, total) => `Ep ${n} · ${total} total`,
      loadedCount: (n) => `${n} dramas`,
      loadedAll: (n) => `All ${n} dramas loaded`,
      loadingFeed: "Loading dramas…",
      loadingEpisodes: "Loading episodes…",
      loadingStream: "Resolving stream…",
      decrypting: "Decrypting video…",
      buffering: "Buffering…",
      noResults: (q) => `No dramas found for "${q}"`,
      noFeed: "Unable to load dramas",
      noEpisodes: "No playable episodes available",
      historyEmpty: "No watch history yet",
      clearHistory: "Clear",
      autoPause: "Auto-Pause",
      autoPausedNotice: "Agent finished — paused · Click to resume",
      footerHint: "Auto-pauses when your coding agent finishes",
      resetDevice: "Reset Device",
      tryAgain: "Try Again",
      pip: "PiP",
      tabAll: "All",
      tabRecommend: "Recommended",
      tabLive: "Live Action",
      tabComic: "Comic",
      tabRank: "Ranking",
      errFfmpeg: "ffmpeg is required to decrypt protected episodes (macOS: brew install ffmpeg)",
      errAnon: "Anonymous device limit reached; try resetting the device",
      errDevice: "Anonymous device was rejected; try resetting",
      errRate: "Too many requests; try again shortly",
      errNet: "Network request failed",
      errUnavail: "This content is unavailable",
    },
    ja: {
      title: "紅果ショートドラマ",
      searchPlaceholder: "ドラマを検索…",
      history: "履歴",
      loadMore: "もっと読み込む",
      loadingMore: "読み込み中…",
      refresh: "更新",
      featured: "おすすめ",
      watchNow: "今すぐ視聴",
      continueWatching: "続きを見る",
      resume: "再生を再開",
      backToList: "一覧",
      episodes: "エピソード",
      epCount: (n) => `全 ${n} 話`,
      epNum: (n) => `第 ${n} 話`,
      epOf: (n, total) => `第 ${n} 話 · 全 ${total} 話`,
      loadedCount: (n) => `${n} 作品`,
      loadedAll: (n) => `全 ${n} 作品を読み込みました`,
      loadingFeed: "ドラマを読み込み中…",
      loadingEpisodes: "エピソードを読み込み中…",
      loadingStream: "再生URLを取得中…",
      decrypting: "動画を復号中…",
      buffering: "バッファリング中…",
      noResults: (q) => `「${q}」に一致するドラマはありません`,
      noFeed: "ドラマ一覧を読み込めません",
      noEpisodes: "再生可能なエピソードがありません",
      historyEmpty: "視聴履歴はまだありません",
      clearHistory: "クリア",
      autoPause: "自動一時停止",
      autoPausedNotice: "エージェント完了で一時停止 · クリックで再開",
      footerHint: "エージェント完了時に自動で一時停止します",
      resetDevice: "デバイスをリセット",
      tryAgain: "再試行",
      pip: "PiP",
      tabAll: "すべて",
      tabRecommend: "おすすめ",
      tabLive: "実写",
      tabComic: "アニメ・コミック",
      tabRank: "ランキング",
      errFfmpeg: "保護された動画を復号するには ffmpeg が必要です (macOS: brew install ffmpeg)",
      errAnon: "匿名デバイスの制限に達しました。リセットをお試しください",
      errDevice: "匿名デバイスが拒否されました。リセットをお試しください",
      errRate: "リクエストが多すぎます。しばらくしてからお試しください",
      errNet: "ネットワークエラーが発生しました",
      errUnavail: "このコンテンツは再生できません",
    },
  };

  const CHANNELS = [
    { id: "all", key: "tabAll" },
    { id: "推荐", key: "tabRecommend" },
    { id: "真人剧", key: "tabLive" },
    { id: "漫剧", key: "tabComic" },
    { id: "rank", key: "tabRank" },
  ];
  const SPEEDS = [0.5, 0.75, 1, 1.25, 1.5, 2];
  const EP_CHUNK = 50;

  const state = {
    locale: "zh-Hans",
    mode: "list",
    channel: "all",
    keyword: "",
    showHistory: false,
    items: [],
    cursor: "",
    hasMore: false,
    feedLoading: false,
    feedErr: null,
    history: [],
    prefs: { volume: 1, muted: false, rate: 1, autoPause: true },
    settings: { preferredDefinition: "auto", defaultRate: 1 },

    series: null,
    episodes: [],
    epChunk: 0,
    showEpisodes: true,
    currentEp: null,
    definitions: [],
    activeDef: "",
    playGen: 0,
    seriesGen: 0,
    playLoading: false,
    playStage: "",
    playerErr: null,
    resumeAt: 0,
    seeking: false,
    seekGuardUntil: 0,
    endedHandled: false,
    prefetchedId: "",
    autoPausedReason: "",
    lastSavedAt: 0,
    lastSavedPos: 0,
  };

  const el = {
    browseView: document.getElementById("browse-view"),
    playerView: document.getElementById("player-view"),
    brandTitle: document.getElementById("brand-title"),
    searchForm: document.getElementById("search-form"),
    searchInput: document.getElementById("search-input"),
    searchClear: document.getElementById("search-clear"),
    historyBtn: document.getElementById("history-btn"),
    refreshBtn: document.getElementById("refresh-btn"),
    channelBar: document.getElementById("channel-bar"),
    browseMain: document.getElementById("browse-main"),
    browseFooter: document.getElementById("browse-footer"),

    backBtn: document.getElementById("back-btn"),
    playerTitle: document.getElementById("player-title"),
    playerSub: document.getElementById("player-sub"),
    epsToggleBtn: document.getElementById("eps-toggle-btn"),
    autopauseBtn: document.getElementById("autopause-btn"),
    apDot: document.getElementById("ap-dot"),
    apLabel: document.getElementById("ap-label"),
    pipBtn: document.getElementById("pip-btn"),
    videoEl: document.getElementById("video-el"),
    stageOverlay: document.getElementById("stage-overlay"),
    stageText: document.getElementById("stage-text"),
    autopauseBanner: document.getElementById("autopause-banner"),
    playerError: document.getElementById("player-error"),
    playerErrorMsg: document.getElementById("player-error-msg"),
    playerRetryBtn: document.getElementById("player-retry-btn"),
    playerResetBtn: document.getElementById("player-reset-btn"),
    timeCur: document.getElementById("time-cur"),
    timeDur: document.getElementById("time-dur"),
    seekSlider: document.getElementById("seek-slider"),
    prevEpBtn: document.getElementById("prev-ep-btn"),
    playPauseBtn: document.getElementById("play-pause-btn"),
    nextEpBtn: document.getElementById("next-ep-btn"),
    defSelect: document.getElementById("def-select"),
    rateSelect: document.getElementById("rate-select"),
    muteBtn: document.getElementById("mute-btn"),
    volSlider: document.getElementById("vol-slider"),
    episodeDrawer: document.getElementById("episode-drawer"),
    episodeChunks: document.getElementById("episode-chunks"),
    episodeGrid: document.getElementById("episode-grid"),
  };

  function tr() {
    return I18N[state.locale] || I18N.en;
  }

  function mapErrText(err) {
    if (!err) return "";
    const t = tr();
    switch (err.code) {
      case "ffmpeg_missing":
        return t.errFfmpeg;
      case "anonymous_limited":
        return t.errAnon;
      case "device_rejected":
        return t.errDevice;
      case "rate_limited":
        return t.errRate;
      case "network":
        return t.errNet;
      case "unavailable":
        return t.errUnavail;
      default:
        return err.message || t.noFeed;
    }
  }

  function fmtSec(sec) {
    if (!Number.isFinite(sec) || sec < 0) sec = 0;
    const total = Math.floor(sec + 0.5);
    const m = String(Math.floor(total / 60)).padStart(2, "0");
    const s = String(total % 60).padStart(2, "0");
    return `${m}:${s}`;
  }

  async function rpc(method, params) {
    return window.hyla.rpc(method, params || {});
  }

  function posterNode(url, title, cls = "poster-img") {
    if (url) {
      const img = document.createElement("img");
      img.className = cls;
      img.src = url;
      img.alt = title || "";
      img.loading = "lazy";
      img.onerror = () => {
        const fb = document.createElement("div");
        fb.className = "poster-fallback";
        fb.textContent = (title || "?").slice(0, 1);
        img.replaceWith(fb);
      };
      return img;
    }
    const fb = document.createElement("div");
    fb.className = "poster-fallback";
    fb.textContent = (title || "?").slice(0, 1);
    return fb;
  }

  function renderChrome() {
    const t = tr();
    el.brandTitle.textContent = t.title;
    el.searchInput.placeholder = t.searchPlaceholder;
    el.searchClear.hidden = !el.searchInput.value;
    el.historyBtn.textContent = state.history.length ? `${t.history} (${state.history.length})` : t.history;
    el.historyBtn.classList.toggle("active", state.showHistory);
    el.refreshBtn.textContent = t.refresh;
    el.browseFooter.textContent = t.footerHint;

    el.channelBar.innerHTML = "";
    el.channelBar.hidden = state.showHistory || Boolean(state.keyword);
    for (const ch of CHANNELS) {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "channel-pill" + (state.channel === ch.id ? " active" : "");
      b.textContent = t[ch.key];
      b.onclick = () => {
        state.showHistory = false;
        loadCatalog(ch.id, false);
      };
      el.channelBar.appendChild(b);
    }

    el.backBtn.textContent = `‹ ${t.backToList}`;
    el.epsToggleBtn.textContent = t.episodes;
    el.epsToggleBtn.classList.toggle("active", state.showEpisodes);
    el.apLabel.textContent = t.autoPause;
    el.apDot.classList.toggle("on", Boolean(state.prefs.autoPause));
    el.pipBtn.textContent = t.pip;
    el.playerRetryBtn.textContent = t.tryAgain;
    el.playerResetBtn.textContent = t.resetDevice;

    el.rateSelect.innerHTML = "";
    for (const r of SPEEDS) {
      const opt = document.createElement("option");
      opt.value = String(r);
      opt.textContent = `${r}×`;
      if (Number(state.prefs.rate) === r) opt.selected = true;
      el.rateSelect.appendChild(opt);
    }
    el.volSlider.value = String(state.prefs.volume ?? 1);
    el.muteBtn.textContent = state.prefs.muted || state.prefs.volume === 0 ? "🔇" : "🔊";
  }

  function renderBrowse() {
    renderChrome();
    const t = tr();
    el.browseMain.innerHTML = "";

    if (state.showHistory) {
      renderHistoryView();
      return;
    }

    if (state.history.length > 0 && !state.keyword) {
      const latest = state.history[0];
      const strip = document.createElement("div");
      strip.className = "continue-strip";

      const info = document.createElement("div");
      info.className = "continue-info";
      const title = document.createElement("div");
      title.className = "continue-title";
      title.textContent = `${t.continueWatching} · ${latest.title}`;
      const sub = document.createElement("div");
      sub.className = "continue-sub";
      sub.textContent = `${t.epNum(Math.max(latest.number || 1, 1))} · ${fmtSec(latest.position)}`;
      info.append(title, sub);

      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "glass-btn primary";
      btn.textContent = t.resume;
      btn.onclick = () => openSeries(
        { id: latest.seriesId, title: latest.title, coverUrl: latest.coverUrl },
        latest.episodeId,
        latest.position || 0
      );

      strip.append(info, btn);
      el.browseMain.appendChild(strip);
    }

    if (state.feedLoading && state.items.length === 0) {
      const c = document.createElement("div");
      c.className = "center-state";
      c.innerHTML = `<span class="spinner"></span><div>${t.loadingFeed}</div>`;
      el.browseMain.appendChild(c);
      return;
    }

    if (state.feedErr && state.items.length === 0) {
      const c = document.createElement("div");
      c.className = "center-state";
      const msg = document.createElement("div");
      msg.textContent = mapErrText(state.feedErr);
      const row = document.createElement("div");
      row.className = "error-actions";
      const retry = document.createElement("button");
      retry.type = "button";
      retry.className = "glass-btn primary";
      retry.textContent = t.tryAgain;
      retry.onclick = () => {
        if (state.keyword) runSearch(state.keyword);
        else loadCatalog(state.channel, true);
      };
      row.appendChild(retry);
      if (state.feedErr.canReset) {
        const reset = document.createElement("button");
        reset.type = "button";
        reset.className = "glass-btn";
        reset.textContent = t.resetDevice;
        reset.onclick = async () => {
          await rpc("hongguo.resetDevice");
          if (state.keyword) runSearch(state.keyword);
          else loadCatalog(state.channel, true);
        };
        row.appendChild(reset);
      }
      c.append(msg, row);
      el.browseMain.appendChild(c);
      return;
    }

    if (state.items.length === 0) {
      const c = document.createElement("div");
      c.className = "center-state";
      c.textContent = state.keyword ? t.noResults(state.keyword) : t.noFeed;
      el.browseMain.appendChild(c);
      return;
    }

    const feat = state.items[0];
    if (feat && !state.keyword) {
      const card = document.createElement("div");
      card.className = "featured-card";
      const poster = document.createElement("div");
      poster.className = "featured-poster";
      poster.appendChild(posterNode(feat.coverUrl, feat.title));

      const body = document.createElement("div");
      body.className = "featured-body";
      const badges = document.createElement("div");
      badges.className = "featured-badges";
      const b1 = document.createElement("span");
      b1.className = "badge-accent";
      b1.textContent = t.featured;
      badges.appendChild(b1);
      if (feat.episodeCount > 0) {
        const b2 = document.createElement("span");
        b2.className = "badge-muted";
        b2.textContent = t.epCount(feat.episodeCount);
        badges.appendChild(b2);
      }
      const ftitle = document.createElement("div");
      ftitle.className = "featured-title";
      ftitle.textContent = feat.title;
      body.append(badges, ftitle);
      if (feat.description) {
        const fdesc = document.createElement("div");
        fdesc.className = "featured-desc";
        fdesc.textContent = feat.description;
        body.appendChild(fdesc);
      }
      const watch = document.createElement("button");
      watch.type = "button";
      watch.className = "glass-btn primary";
      watch.style.alignSelf = "flex-start";
      watch.textContent = t.watchNow;
      watch.onclick = () => openSeries(feat, "", 0);
      body.appendChild(watch);

      card.append(poster, body);
      el.browseMain.appendChild(card);
    }

    const grid = document.createElement("div");
    grid.className = "drama-grid";
    for (const d of state.items) {
      const card = document.createElement("button");
      card.type = "button";
      card.className = "drama-card";
      card.onclick = () => openSeries(d, "", 0);

      const box = document.createElement("div");
      box.className = "poster-box";
      box.appendChild(posterNode(d.coverUrl, d.title));
      if (d.episodeCount > 0) {
        const pill = document.createElement("span");
        pill.className = "ep-pill";
        pill.textContent = t.epCount(d.episodeCount);
        box.appendChild(pill);
      }
      const title = document.createElement("div");
      title.className = "card-title";
      title.textContent = d.title;
      card.append(box, title);
      grid.appendChild(card);
    }
    el.browseMain.appendChild(grid);

    const footerRow = document.createElement("div");
    footerRow.className = "load-more-row";
    if (state.hasMore) {
      const more = document.createElement("button");
      more.type = "button";
      more.className = "glass-btn";
      more.disabled = state.feedLoading;
      more.textContent = state.feedLoading ? t.loadingMore : t.loadMore;
      more.onclick = () => loadMore();
      footerRow.appendChild(more);
    }
    const count = document.createElement("span");
    count.className = "badge-muted";
    count.textContent = state.hasMore ? t.loadedCount(state.items.length) : t.loadedAll(state.items.length);
    footerRow.appendChild(count);
    el.browseMain.appendChild(footerRow);
  }

  function renderHistoryView() {
    const t = tr();
    const wrap = document.createElement("div");
    wrap.className = "history-list";

    const hdr = document.createElement("div");
    hdr.className = "history-header";
    const label = document.createElement("strong");
    label.textContent = t.history;
    hdr.appendChild(label);
    if (state.history.length > 0) {
      const clr = document.createElement("button");
      clr.type = "button";
      clr.className = "glass-btn";
      clr.textContent = t.clearHistory;
      clr.onclick = async () => {
        const res = await rpc("hongguo.clearHistory");
        state.history = res.history || [];
        renderBrowse();
      };
      hdr.appendChild(clr);
    }
    wrap.appendChild(hdr);

    if (state.history.length === 0) {
      const empty = document.createElement("div");
      empty.className = "center-state";
      empty.textContent = t.historyEmpty;
      wrap.appendChild(empty);
      el.browseMain.appendChild(wrap);
      return;
    }

    for (const h of state.history) {
      const row = document.createElement("div");
      row.className = "history-item";
      row.onclick = () => openSeries(
        { id: h.seriesId, title: h.title, coverUrl: h.coverUrl },
        h.episodeId,
        h.position || 0
      );

      const thumb = document.createElement("div");
      thumb.className = "history-thumb";
      thumb.appendChild(posterNode(h.coverUrl, h.title));

      const info = document.createElement("div");
      info.className = "continue-info";
      const tt = document.createElement("div");
      tt.className = "continue-title";
      tt.textContent = h.title;
      const sub = document.createElement("div");
      sub.className = "continue-sub";
      sub.textContent = `${t.epNum(Math.max(h.number || 1, 1))} · ${fmtSec(h.position)}`;
      info.append(tt, sub);

      const rm = document.createElement("button");
      rm.type = "button";
      rm.className = "icon-btn";
      rm.textContent = "×";
      rm.onclick = async (ev) => {
        ev.stopPropagation();
        const res = await rpc("hongguo.removeHistory", { seriesId: h.seriesId });
        state.history = res.history || [];
        renderBrowse();
      };

      row.append(thumb, info, rm);
      wrap.appendChild(row);
    }
    el.browseMain.appendChild(wrap);
  }

  async function loadCatalog(channel, force) {
    state.channel = channel || "all";
    state.keyword = "";
    state.items = force ? [] : state.items;
    if (!force) state.items = [];
    state.cursor = "";
    state.hasMore = false;
    state.feedErr = null;
    state.feedLoading = true;
    renderBrowse();

    const res = await rpc("hongguo.catalog", { channel: state.channel, force: Boolean(force) });
    state.feedLoading = false;
    if (res.error) {
      state.feedErr = res.error;
    } else {
      state.items = res.items || [];
      state.cursor = res.cursor || "";
      state.hasMore = Boolean(res.hasMore);
    }
    renderBrowse();
  }

  async function runSearch(query) {
    query = (query || "").trim();
    if (!query) {
      el.searchInput.value = "";
      loadCatalog(state.channel, false);
      return;
    }
    state.showHistory = false;
    state.keyword = query;
    state.items = [];
    state.cursor = "";
    state.hasMore = false;
    state.feedErr = null;
    state.feedLoading = true;
    renderBrowse();

    const res = await rpc("hongguo.search", { query });
    state.feedLoading = false;
    if (res.error) {
      state.feedErr = res.error;
    } else {
      state.items = res.items || [];
      state.cursor = res.cursor || "";
      state.hasMore = Boolean(res.hasMore);
    }
    renderBrowse();
  }

  async function loadMore() {
    if (!state.hasMore || state.feedLoading) return;
    state.feedLoading = true;
    renderBrowse();

    let res;
    if (state.keyword) {
      res = await rpc("hongguo.search", { query: state.keyword, cursor: state.cursor });
    } else {
      res = await rpc("hongguo.catalog", {
        channel: state.channel,
        cursor: state.cursor,
        seen: state.items.map((x) => x.id),
      });
    }
    state.feedLoading = false;
    if (res.error) {
      state.feedErr = res.error;
    } else {
      const seen = new Set(state.items.map((x) => x.id));
      for (const it of res.items || []) {
        if (it.id && !seen.has(it.id)) {
          seen.add(it.id);
          state.items.push(it);
        }
      }
      state.cursor = res.cursor || "";
      state.hasMore = Boolean(res.hasMore);
    }
    renderBrowse();
  }

  function showMode(mode) {
    state.mode = mode;
    el.browseView.hidden = mode !== "list";
    el.playerView.hidden = mode !== "player";
  }

  async function openSeries(drama, targetEpId, resumePos) {
    saveProgress(false);
    stopVideo();
    state.seriesGen++;
    const gen = state.seriesGen;
    state.playGen++;

    state.series = drama;
    state.episodes = [];
    state.epChunk = 0;
    state.currentEp = null;
    state.definitions = [];
    state.activeDef = "";
    state.playerErr = null;
    state.autoPausedReason = "";
    state.playLoading = true;
    state.playStage = "episodes";
    showMode("player");
    renderPlayerUI();

    const res = await rpc("hongguo.series", { seriesId: drama.id });
    if (state.seriesGen !== gen || state.mode !== "player") return;
    state.playLoading = false;
    state.playStage = "";

    if (res.error) {
      state.playerErr = res.error;
      renderPlayerUI();
      return;
    }
    if (res.series) {
      state.series = {
        ...drama,
        ...res.series,
        title: res.series.title || drama.title,
        coverUrl: res.series.coverUrl || drama.coverUrl,
      };
    }
    state.episodes = res.episodes || [];
    if (state.episodes.length === 0) {
      state.playerErr = { code: "unknown", message: tr().noEpisodes };
      renderPlayerUI();
      return;
    }

    let ep = null;
    let pos = resumePos || 0;
    if (targetEpId) {
      ep = state.episodes.find((e) => e.id === targetEpId && e.playable);
    }
    if (!ep && res.saved && res.saved.episodeId) {
      ep = state.episodes.find((e) => e.id === res.saved.episodeId && e.playable);
      if (ep && pos <= 0) pos = res.saved.position || 0;
    }
    if (!ep) {
      ep = state.episodes.find((e) => e.playable);
      pos = 0;
    }
    if (!ep) {
      state.playerErr = { code: "unknown", message: tr().noEpisodes };
      renderPlayerUI();
      return;
    }
    playEpisode(ep, pos, "");
  }

  async function playEpisode(ep, resumeAt, preferredDef) {
    if (!ep || !ep.playable || !ep.id) return;
    stopVideo();
    state.playGen++;
    const gen = state.playGen;

    state.currentEp = ep;
    const idx = state.episodes.findIndex((e) => e.id === ep.id);
    if (idx >= 0) state.epChunk = Math.floor(idx / EP_CHUNK);

    state.playLoading = true;
    state.playStage = "stream";
    state.playerErr = null;
    state.autoPausedReason = "";
    state.resumeAt = resumeAt || 0;
    state.endedHandled = false;
    state.prefetchedId = "";
    renderPlayerUI();
    saveProgress(true);

    const res = await rpc("hongguo.resolvePlay", {
      episodeId: ep.id,
      preferredDef: preferredDef || state.activeDef || state.settings.preferredDefinition || "",
    });
    if (state.playGen !== gen || state.mode !== "player") return;
    state.playLoading = false;
    state.playStage = "";

    if (res.error) {
      state.playerErr = res.error;
      renderPlayerUI();
      return;
    }

    state.definitions = res.definitions || [];
    state.activeDef = res.definition || "";
    el.videoEl.src = res.playUrl;
    el.videoEl.volume = state.prefs.volume ?? 1;
    el.videoEl.muted = Boolean(state.prefs.muted);
    el.videoEl.playbackRate = Number(state.prefs.rate) || 1;
    el.videoEl.load();
    try {
      await el.videoEl.play();
    } catch (_) {}
    renderPlayerUI();
  }

  function stopVideo() {
    el.videoEl.pause();
    el.videoEl.removeAttribute("src");
    el.videoEl.load();
  }

  function neighborPlayable(delta) {
    if (!state.currentEp || !state.episodes.length) return null;
    const idx = state.episodes.findIndex((e) => e.id === state.currentEp.id);
    if (idx < 0) return null;
    for (let i = idx + delta; i >= 0 && i < state.episodes.length; i += delta) {
      if (state.episodes[i].playable) return state.episodes[i];
    }
    return null;
  }

  function stepEpisode(delta) {
    const next = neighborPlayable(delta);
    if (next) playEpisode(next, 0, state.activeDef);
  }

  function togglePlayPause() {
    if (!el.videoEl.src) {
      if (state.currentEp && !state.playLoading) {
        playEpisode(state.currentEp, Number(el.seekSlider.value) || 0, state.activeDef);
      }
      return;
    }
    if (!el.videoEl.paused) {
      el.videoEl.pause();
      saveProgress(false);
    } else {
      state.autoPausedReason = "";
      el.videoEl.play().catch(() => {});
      renderPlayerUI();
    }
  }

  async function saveProgress(forceZero) {
    if (!state.series || !state.series.id || !state.currentEp || !state.currentEp.id) return;
    const pos = Number.isFinite(el.videoEl.currentTime) ? el.videoEl.currentTime : 0;
    if (!forceZero && pos <= 0) return;
    state.lastSavedAt = Date.now();
    state.lastSavedPos = pos;
    const res = await rpc("hongguo.saveProgress", {
      seriesId: state.series.id,
      title: state.series.title,
      coverUrl: state.series.coverUrl || "",
      episodeId: state.currentEp.id,
      number: state.currentEp.number,
      position: pos,
      updatedAt: Date.now(),
    });
    if (res && res.history) state.history = res.history;
  }

  function maybePrefetchNext(pos, dur) {
    const next = neighborPlayable(1);
    if (!next || state.prefetchedId === next.id) return;
    let threshold = 10;
    if (dur > 0 && dur * 0.3 < threshold) threshold = dur * 0.3;
    if (pos < threshold) return;
    state.prefetchedId = next.id;
    rpc("hongguo.prefetch", { episodeId: next.id, preferredDef: state.activeDef }).catch(() => {});
  }

  function renderPlayerUI() {
    renderChrome();
    const t = tr();
    el.playerTitle.textContent = (state.series && state.series.title) || t.title;
    if (state.currentEp) {
      const num = Math.max(state.currentEp.number || 1, 1);
      el.playerSub.textContent = state.episodes.length > 0 ? t.epOf(num, state.episodes.length) : t.epNum(num);
    } else {
      el.playerSub.textContent = "";
    }

    const buffering = el.videoEl.src && el.videoEl.readyState < 3 && !el.videoEl.paused;
    if (state.playLoading || buffering) {
      el.stageOverlay.hidden = false;
      if (state.playStage === "episodes") el.stageText.textContent = t.loadingEpisodes;
      else if (state.playStage === "decrypting") el.stageText.textContent = t.decrypting;
      else if (state.playLoading) el.stageText.textContent = t.loadingStream;
      else el.stageText.textContent = t.buffering;
    } else {
      el.stageOverlay.hidden = true;
    }

    if (state.autoPausedReason && el.videoEl.paused) {
      el.autopauseBanner.hidden = false;
      el.autopauseBanner.textContent = `▶ ${state.autoPausedReason}`;
    } else {
      el.autopauseBanner.hidden = true;
    }

    if (state.playerErr) {
      el.playerError.hidden = false;
      el.playerErrorMsg.textContent = mapErrText(state.playerErr);
      el.playerResetBtn.hidden = !state.playerErr.canReset;
    } else {
      el.playerError.hidden = true;
    }

    el.prevEpBtn.textContent = "‹";
    el.prevEpBtn.disabled = !neighborPlayable(-1);
    el.nextEpBtn.textContent = "›";
    el.nextEpBtn.disabled = !neighborPlayable(1);
    el.playPauseBtn.textContent = !el.videoEl.paused ? "❚❚" : "▶";

    if (state.definitions.length > 1) {
      el.defSelect.hidden = false;
      el.defSelect.innerHTML = "";
      for (const def of state.definitions) {
        const opt = document.createElement("option");
        opt.value = def;
        opt.textContent = def;
        if (def === state.activeDef) opt.selected = true;
        el.defSelect.appendChild(opt);
      }
    } else {
      el.defSelect.hidden = true;
    }

    el.episodeDrawer.hidden = !state.showEpisodes || state.episodes.length === 0;
    if (!el.episodeDrawer.hidden) {
      const chunks = Math.ceil(state.episodes.length / EP_CHUNK);
      if (state.epChunk >= chunks) state.epChunk = Math.max(chunks - 1, 0);
      el.episodeChunks.innerHTML = "";
      el.episodeChunks.hidden = chunks <= 1;
      for (let ch = 0; ch < chunks; ch++) {
        const start = ch * EP_CHUNK + 1;
        const end = Math.min((ch + 1) * EP_CHUNK, state.episodes.length);
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "chunk-btn" + (ch === state.epChunk ? " active" : "");
        btn.textContent = `${start}-${end}`;
        btn.onclick = () => {
          state.epChunk = ch;
          renderPlayerUI();
        };
        el.episodeChunks.appendChild(btn);
      }

      el.episodeGrid.innerHTML = "";
      const startIdx = state.epChunk * EP_CHUNK;
      const endIdx = Math.min(startIdx + EP_CHUNK, state.episodes.length);
      for (const ep of state.episodes.slice(startIdx, endIdx)) {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "ep-btn" + (state.currentEp && state.currentEp.id === ep.id ? " active" : "");
        btn.disabled = !ep.playable;
        btn.textContent = ep.number > 0 ? String(ep.number) : "·";
        btn.onclick = () => playEpisode(ep, 0, state.activeDef);
        el.episodeGrid.appendChild(btn);
      }
    }
  }

  function wireEvents() {
    el.searchForm.onsubmit = (ev) => {
      ev.preventDefault();
      runSearch(el.searchInput.value);
    };
    el.searchInput.oninput = () => {
      el.searchClear.hidden = !el.searchInput.value;
    };
    el.searchClear.onclick = () => {
      el.searchInput.value = "";
      loadCatalog(state.channel, false);
    };
    el.historyBtn.onclick = () => {
      state.showHistory = !state.showHistory;
      renderBrowse();
    };
    el.refreshBtn.onclick = () => {
      if (state.keyword) runSearch(state.keyword);
      else loadCatalog(state.channel, true);
    };

    el.backBtn.onclick = () => {
      saveProgress(false);
      stopVideo();
      state.seriesGen++;
      state.playGen++;
      state.autoPausedReason = "";
      showMode("list");
      renderBrowse();
    };
    el.epsToggleBtn.onclick = () => {
      state.showEpisodes = !state.showEpisodes;
      renderPlayerUI();
    };
    el.autopauseBtn.onclick = async () => {
      state.prefs.autoPause = !state.prefs.autoPause;
      renderPlayerUI();
      await rpc("hongguo.savePrefs", state.prefs);
    };
    el.pipBtn.onclick = async () => {
      try {
        await rpc("hongguo.pictureInPicture");
      } catch (_) {
        if (document.pictureInPictureElement) document.exitPictureInPicture().catch(() => {});
        else if (el.videoEl.requestPictureInPicture) el.videoEl.requestPictureInPicture().catch(() => {});
      }
    };

    el.videoEl.onclick = () => togglePlayPause();
    el.autopauseBanner.onclick = () => togglePlayPause();
    el.playPauseBtn.onclick = () => togglePlayPause();
    el.prevEpBtn.onclick = () => stepEpisode(-1);
    el.nextEpBtn.onclick = () => stepEpisode(1);

    el.playerRetryBtn.onclick = () => {
      if (state.episodes.length === 0 && state.series) openSeries(state.series, "", 0);
      else if (state.currentEp) playEpisode(state.currentEp, Number(el.seekSlider.value) || 0, state.activeDef);
    };
    el.playerResetBtn.onclick = async () => {
      state.playLoading = true;
      state.playerErr = null;
      renderPlayerUI();
      const res = await rpc("hongguo.resetDevice");
      if (res && res.error) {
        state.playLoading = false;
        state.playerErr = res.error;
        renderPlayerUI();
        return;
      }
      if (state.episodes.length === 0 && state.series) openSeries(state.series, "", 0);
      else if (state.currentEp) playEpisode(state.currentEp, Number(el.seekSlider.value) || 0, state.activeDef);
    };

    el.defSelect.onchange = () => {
      const curPos = Number.isFinite(el.videoEl.currentTime) ? el.videoEl.currentTime : 0;
      if (state.currentEp) playEpisode(state.currentEp, curPos, el.defSelect.value);
    };
    el.rateSelect.onchange = async () => {
      const r = Number(el.rateSelect.value) || 1;
      state.prefs.rate = r;
      el.videoEl.playbackRate = r;
      await rpc("hongguo.savePrefs", state.prefs);
    };
    el.muteBtn.onclick = async () => {
      state.prefs.muted = !state.prefs.muted;
      el.videoEl.muted = state.prefs.muted;
      renderPlayerUI();
      await rpc("hongguo.savePrefs", state.prefs);
    };
    el.volSlider.oninput = async () => {
      const v = Number(el.volSlider.value);
      state.prefs.volume = v;
      state.prefs.muted = v === 0;
      el.videoEl.volume = v;
      el.videoEl.muted = state.prefs.muted;
      el.muteBtn.textContent = state.prefs.muted ? "🔇" : "🔊";
      await rpc("hongguo.savePrefs", state.prefs);
    };

    el.seekSlider.oninput = () => {
      state.seeking = true;
      el.timeCur.textContent = fmtSec(Number(el.seekSlider.value));
    };
    el.seekSlider.onchange = () => {
      state.seeking = false;
      state.seekGuardUntil = Date.now() + 350;
      state.endedHandled = false;
      if (el.videoEl.duration > 0) {
        el.videoEl.currentTime = Number(el.seekSlider.value) || 0;
      }
    };

    el.videoEl.onloadedmetadata = () => {
      const dur = el.videoEl.duration;
      if (Number.isFinite(dur) && dur > 0) {
        el.seekSlider.max = String(dur);
        el.timeDur.textContent = fmtSec(dur);
        if (state.resumeAt > 0 && state.resumeAt < Math.max(dur - 5, 0)) {
          el.videoEl.currentTime = state.resumeAt;
          el.seekSlider.value = String(state.resumeAt);
          el.timeCur.textContent = fmtSec(state.resumeAt);
        }
      }
      state.resumeAt = 0;
      renderPlayerUI();
    };
    el.videoEl.oncanplay = () => renderPlayerUI();
    el.videoEl.onwaiting = () => renderPlayerUI();
    el.videoEl.onplay = () => renderPlayerUI();
    el.videoEl.onpause = () => renderPlayerUI();
    el.videoEl.ontimeupdate = () => {
      const pos = el.videoEl.currentTime || 0;
      const dur = Number.isFinite(el.videoEl.duration) ? el.videoEl.duration : 0;
      if (!state.seeking && Date.now() > state.seekGuardUntil) {
        el.seekSlider.value = String(pos);
        el.timeCur.textContent = fmtSec(pos);
      }
      if (!el.videoEl.paused) {
        maybePrefetchNext(pos, dur);
        if (Date.now() - state.lastSavedAt >= 3000 && Math.abs(pos - state.lastSavedPos) >= 1) {
          saveProgress(false);
        }
      }
    };
    el.videoEl.onended = () => {
      if (state.endedHandled) return;
      state.endedHandled = true;
      saveProgress(true);
      stepEpisode(1);
    };
    el.videoEl.onerror = () => {
      if (!el.videoEl.src) return;
      state.playerErr = { code: "unknown", message: tr().errUnavail };
      renderPlayerUI();
    };

    document.addEventListener("keydown", (ev) => {
      if (state.mode !== "player") return;
      const tag = ev.target && ev.target.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      switch (ev.key) {
        case " ":
          ev.preventDefault();
          togglePlayPause();
          break;
        case "ArrowLeft":
          ev.preventDefault();
          el.videoEl.currentTime = Math.max(0, (el.videoEl.currentTime || 0) - 5);
          break;
        case "ArrowRight":
          ev.preventDefault();
          el.videoEl.currentTime = Math.min(el.videoEl.duration || Infinity, (el.videoEl.currentTime || 0) + 5);
          break;
        case "ArrowUp":
          ev.preventDefault();
          el.volSlider.value = String(Math.min(1, Number(state.prefs.volume || 1) + 0.05));
          el.volSlider.oninput();
          break;
        case "ArrowDown":
          ev.preventDefault();
          el.volSlider.value = String(Math.max(0, Number(state.prefs.volume || 1) - 0.05));
          el.volSlider.oninput();
          break;
        case "m":
        case "M":
          el.muteBtn.click();
          break;
        case "n":
        case "N":
          stepEpisode(1);
          break;
        case "p":
        case "P":
          stepEpisode(-1);
          break;
        case "Escape":
          el.backBtn.click();
          break;
      }
    });

    window.hyla.on("hongguo.playStage", (p) => {
      if (p && p.stage) {
        state.playStage = p.stage;
        renderPlayerUI();
      }
    });
    window.hyla.on("hongguo.agentPaused", () => {
      if (state.mode === "player" && state.prefs.autoPause && !el.videoEl.paused) {
        el.videoEl.pause();
        saveProgress(false);
        state.autoPausedReason = tr().autoPausedNotice;
        renderPlayerUI();
      }
    });
    window.hyla.on("hongguo.localeChanged", (p) => {
      if (p && p.locale) {
        state.locale = p.locale;
        if (state.mode === "player") renderPlayerUI();
        else renderBrowse();
      }
    });
    window.hyla.on("hongguo.settingsChanged", (p) => {
      if (p && p.prefs) state.prefs = p.prefs;
      if (p && p.settings) state.settings = p.settings;
      if (state.mode === "player") renderPlayerUI();
      else renderBrowse();
    });
  }

  async function init() {
    wireEvents();
    const boot = await rpc("hongguo.bootstrap");
    if (boot) {
      if (boot.locale) state.locale = boot.locale;
      if (boot.prefs) state.prefs = boot.prefs;
      if (boot.settings) {
        state.settings = boot.settings;
        if (!state.prefs.rate && boot.settings.defaultRate) {
          state.prefs.rate = boot.settings.defaultRate;
        }
      }
      if (Array.isArray(boot.history)) state.history = boot.history;
    }
    loadCatalog("all", false);
  }

  init();
})();
