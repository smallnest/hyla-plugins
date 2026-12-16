(() => {
  "use strict";

  const copy = {
    en: {
      brand: "Music",
      navNow: "Now Playing",
      navAlbums: "Albums",
      navPlaylists: "Playlists",
      navSongs: "All Songs",
      navQueue: "Queue",
      navSources: "Sources",
      searchPlaceholder: "Search tracks, artists, albums...",
      rescan: "Rescan",
      scanning: "Scanning...",
      notPlaying: "Not Playing",
      emptyHint: "Add a music folder or URL in Sources to start listening",
      favorites: "Favorites",
      allSongs: "All Songs",
      albumsTitle: "Albums",
      playlistsTitle: "Playlists",
      queueTitle: "Play Queue",
      sourcesTitle: "Music Sources & Import",
      tracksCount: "{n} tracks",
      playAll: "Play All",
      playAlbum: "Play Album",
      playPlaylist: "Play Playlist",
      backToAlbums: "← Albums",
      newPlaylist: "New Playlist",
      renamePlaylist: "Rename",
      deletePlaylist: "Delete",
      playlistNamePrompt: "Playlist name",
      create: "Create",
      save: "Save",
      cancel: "Cancel",
      addToPlaylist: "Add to playlist",
      addToQueue: "Add to queue",
      removeFromPlaylist: "Remove from playlist",
      removeTrack: "Remove from library",
      clearQueue: "Clear Queue",
      lyricsTitle: "Synced Lyrics",
      editLyrics: "Edit LRC",
      fetchLyrics: "Fetch Lyrics",
      searchingLyrics: "Searching...",
      fetchedLyrics: "Downloaded synced lyrics",
      lyricsNotFound: "No synced lyrics found",
      unknownArtist: "Unknown Artist",
      unknownAlbum: "Unknown Album",
      foldersTitle: "Watched Local Folders",
      folderPlaceholder: "/Users/you/Music or ~/Music",
      addFolder: "Add Folder",
      noFolders: "No folders added yet.",
      addUrlTitle: "Add Audio Stream / URL",
      urlPlaceholder: "https://example.com/song.mp3",
      titlePlaceholder: "Title (optional)",
      artistPlaceholder: "Artist (optional)",
      albumPlaceholder: "Album (optional)",
      lrcOptionalPlaceholder: "Optional LRC lyrics...",
      addUrlBtn: "Add URL Track",
      m3uTitle: "Import M3U Playlist",
      m3uPathPlaceholder: "~/Music/favorites.m3u",
      m3uContentPlaceholder: "Or paste #EXTM3U content here...",
      m3uNamePlaceholder: "Playlist name (optional)",
      importM3UBtn: "Import M3U",
      emptySongs: "Your library is empty. Add a local folder or audio URL under Sources.",
      emptyAlbums: "No albums indexed yet.",
      emptyQueue: "Play queue is empty.",
      emptyPlaylistTracks: "This playlist has no tracks yet. Add songs from All Songs.",
      queue: "Queue",
      addedUrl: "Added track URL to library",
      importedM3U: "Imported M3U playlist",
      savedLyrics: "Saved LRC lyrics",
      shuffle: "Shuffle",
      prev: "Previous",
      play: "Play",
      pause: "Pause",
      next: "Next",
      repeatOff: "Repeat: Off",
      repeatAll: "Repeat: All",
      repeatOne: "Repeat: One",
      mute: "Mute / Unmute",
      favorite: "Favorite",
      openNowPlaying: "Open Now Playing",
    },
    "zh-Hans": {
      brand: "音乐",
      navNow: "正在播放",
      navAlbums: "专辑",
      navPlaylists: "播放列表",
      navSongs: "全部歌曲",
      navQueue: "播放队列",
      navSources: "曲库与导入",
      searchPlaceholder: "搜索歌曲、歌手、专辑...",
      rescan: "重新扫描",
      scanning: "扫描中...",
      notPlaying: "暂未播放",
      emptyHint: "请在「曲库与导入」中添加本地音乐文件夹或音频 URL",
      favorites: "我喜欢的音乐",
      allSongs: "全部歌曲",
      albumsTitle: "专辑",
      playlistsTitle: "播放列表",
      queueTitle: "播放队列",
      sourcesTitle: "音乐来源与导入",
      tracksCount: "{n} 首歌曲",
      playAll: "播放全部",
      playAlbum: "播放专辑",
      playPlaylist: "播放列表",
      backToAlbums: "← 返回专辑",
      newPlaylist: "新建播放列表",
      renamePlaylist: "重命名",
      deletePlaylist: "删除",
      playlistNamePrompt: "播放列表名称",
      create: "创建",
      save: "保存",
      cancel: "取消",
      addToPlaylist: "添加到播放列表",
      addToQueue: "添加到播放队列",
      removeFromPlaylist: "从列表移除",
      removeTrack: "从曲库移除",
      clearQueue: "清空队列",
      lyricsTitle: "同步歌词",
      editLyrics: "编辑 LRC",
      fetchLyrics: "搜索歌词",
      searchingLyrics: "搜索中...",
      fetchedLyrics: "已下载同步歌词",
      lyricsNotFound: "未找到同步歌词",
      unknownArtist: "未知歌手",
      unknownAlbum: "未知专辑",
      foldersTitle: "本地音乐文件夹",
      folderPlaceholder: "/Users/you/Music 或 ~/Music",
      addFolder: "添加文件夹",
      noFolders: "尚未添加本地文件夹。",
      addUrlTitle: "添加网络音频 URL",
      urlPlaceholder: "https://example.com/song.mp3",
      titlePlaceholder: "歌名（可选）",
      artistPlaceholder: "歌手（可选）",
      albumPlaceholder: "专辑（可选）",
      lrcOptionalPlaceholder: "可选：粘贴 LRC 歌词...",
      addUrlBtn: "添加 URL 歌曲",
      m3uTitle: "导入 M3U 播放列表",
      m3uPathPlaceholder: "~/Music/favorites.m3u",
      m3uContentPlaceholder: "或直接粘贴 #EXTM3U 内容...",
      m3uNamePlaceholder: "播放列表名称（可选）",
      importM3UBtn: "导入 M3U",
      emptySongs: "曲库为空，请先在「曲库与导入」中添加本地目录或音频链接。",
      emptyAlbums: "暂无专辑信息。",
      emptyQueue: "播放队列为空。",
      emptyPlaylistTracks: "该播放列表暂无歌曲，可在「全部歌曲」中添加。",
      queue: "队列",
      addedUrl: "已添加音频链接到曲库",
      importedM3U: "M3U 播放列表导入成功",
      savedLyrics: "歌词已保存",
      shuffle: "随机播放",
      prev: "上一首",
      play: "播放",
      pause: "暂停",
      next: "下一首",
      repeatOff: "循环：关闭",
      repeatAll: "循环：列表循环",
      repeatOne: "循环：单曲循环",
      mute: "静音 / 取消静音",
      favorite: "收藏",
      openNowPlaying: "查看正在播放",
    },
    ja: {
      brand: "ミュージック",
      navNow: "再生中",
      navAlbums: "アルバム",
      navPlaylists: "プレイリスト",
      navSongs: "すべての曲",
      navQueue: "再生キュー",
      navSources: "ソース・追加",
      searchPlaceholder: "曲名・アーティスト・アルバムを検索...",
      rescan: "再スキャン",
      scanning: "スキャン中...",
      notPlaying: "再生していません",
      emptyHint: "「ソース・追加」から音楽フォルダまたは URL を追加してください",
      favorites: "お気に入り",
      allSongs: "すべての曲",
      albumsTitle: "アルバム",
      playlistsTitle: "プレイリスト",
      queueTitle: "再生キュー",
      sourcesTitle: "ライブラリとインポート",
      tracksCount: "{n} 曲",
      playAll: "すべて再生",
      playAlbum: "アルバムを再生",
      playPlaylist: "プレイリストを再生",
      backToAlbums: "← アルバム一覧",
      newPlaylist: "新規プレイリスト",
      renamePlaylist: "名前変更",
      deletePlaylist: "削除",
      playlistNamePrompt: "プレイリスト名",
      create: "作成",
      save: "保存",
      cancel: "キャンセル",
      addToPlaylist: "プレイリストに追加",
      addToQueue: "キューに追加",
      removeFromPlaylist: "リストから削除",
      removeTrack: "ライブラリから削除",
      clearQueue: "キューを空にする",
      lyricsTitle: "同期歌詞",
      editLyrics: "LRC を編集",
      fetchLyrics: "歌詞を検索",
      searchingLyrics: "検索中...",
      fetchedLyrics: "同期歌詞をダウンロードしました",
      lyricsNotFound: "同期歌詞が見つかりませんでした",
      unknownArtist: "不明なアーティスト",
      unknownAlbum: "不明なアルバム",
      foldersTitle: "監視フォルダ",
      folderPlaceholder: "/Users/you/Music または ~/Music",
      addFolder: "フォルダ追加",
      noFolders: "フォルダがまだ追加されていません。",
      addUrlTitle: "オーディオ URL を追加",
      urlPlaceholder: "https://example.com/song.mp3",
      titlePlaceholder: "曲名（任意）",
      artistPlaceholder: "アーティスト（任意）",
      albumPlaceholder: "アルバム（任意）",
      lrcOptionalPlaceholder: "LRC 歌詞（任意）...",
      addUrlBtn: "URL 曲を追加",
      m3uTitle: "M3U プレイリストをインポート",
      m3uPathPlaceholder: "~/Music/favorites.m3u",
      m3uContentPlaceholder: "または #EXTM3U の内容を貼り付け...",
      m3uNamePlaceholder: "プレイリスト名（任意）",
      importM3UBtn: "M3U をインポート",
      emptySongs: "ライブラリが空です。「ソース・追加」からフォルダまたは URL を追加してください。",
      emptyAlbums: "アルバムがありません。",
      emptyQueue: "再生キューは空です。",
      emptyPlaylistTracks: "このプレイリストにはまだ曲がありません。",
      queue: "キュー",
      addedUrl: "オーディオ URL を追加しました",
      importedM3U: "M3U プレイリストをインポートしました",
      savedLyrics: "歌詞を保存しました",
      shuffle: "シャッフル",
      prev: "前の曲",
      play: "再生",
      pause: "一時停止",
      next: "次の曲",
      repeatOff: "リピート: オフ",
      repeatAll: "リピート: 全曲",
      repeatOne: "リピート: 1曲",
      mute: "ミュート",
      favorite: "お気に入り",
      openNowPlaying: "再生中を表示",
    },
  };

  const state = {
    locale: "en",
    tab: "now",
    search: "",
    selectedAlbumId: "",
    selectedPlaylistId: "__favorites__",
    seeking: false,
    player: {
      track: null,
      playing: false,
      loading: false,
      error: "",
      positionMs: 0,
      durationMs: 0,
      volume: 0.8,
      muted: false,
      shuffle: false,
      repeat: "all",
      queue: [],
      queueIndex: -1,
      lyrics: [],
      lyricsSearching: false,
      activeLyricIndex: -1,
      activeLyricText: "",
      activeLyricTrans: "",
    },
    library: {
      folders: [],
      tracks: [],
      albums: [],
      playlists: [],
      scanning: false,
    },
  };

  const dom = {
    brandTitle: document.getElementById("brandTitle"),
    navTabs: document.getElementById("navTabs"),
    searchInput: document.getElementById("searchInput"),
    rescanBtn: document.getElementById("rescanBtn"),
    statusBanner: document.getElementById("statusBanner"),
    mainView: document.getElementById("mainView"),
    pbCoverBtn: document.getElementById("pbCoverBtn"),
    pbCover: document.getElementById("pbCover"),
    pbTitle: document.getElementById("pbTitle"),
    pbSub: document.getElementById("pbSub"),
    pbFavBtn: document.getElementById("pbFavBtn"),
    pbShuffleBtn: document.getElementById("pbShuffleBtn"),
    pbPrevBtn: document.getElementById("pbPrevBtn"),
    pbPlayBtn: document.getElementById("pbPlayBtn"),
    pbNextBtn: document.getElementById("pbNextBtn"),
    pbRepeatBtn: document.getElementById("pbRepeatBtn"),
    pbTimeCur: document.getElementById("pbTimeCur"),
    pbSeek: document.getElementById("pbSeek"),
    pbTimeDur: document.getElementById("pbTimeDur"),
    pbMuteBtn: document.getElementById("pbMuteBtn"),
    pbVolume: document.getElementById("pbVolume"),
    pbQueueBtn: document.getElementById("pbQueueBtn"),
    modalBackdrop: document.getElementById("modalBackdrop"),
    modalTitle: document.getElementById("modalTitle"),
    modalBody: document.getElementById("modalBody"),
    modalCloseBtn: document.getElementById("modalCloseBtn"),
  };

  let bannerTimer = null;

  function t(key, vars) {
    const dict = copy[state.locale] || copy.en;
    let str = dict[key] || copy.en[key] || key;
    if (vars) {
      for (const [k, v] of Object.entries(vars)) {
        str = str.replace(`{${k}}`, String(v));
      }
    }
    return str;
  }

  function normLocale(loc) {
    const low = String(loc || "").toLowerCase();
    if (low.startsWith("zh")) return "zh-Hans";
    if (low.startsWith("ja")) return "ja";
    return "en";
  }

  function showBanner(msg, isError) {
    if (!msg) {
      dom.statusBanner.hidden = true;
      dom.statusBanner.textContent = "";
      return;
    }
    dom.statusBanner.textContent = msg;
    dom.statusBanner.classList.toggle("error", !!isError);
    dom.statusBanner.hidden = false;
    clearTimeout(bannerTimer);
    bannerTimer = setTimeout(() => {
      dom.statusBanner.hidden = true;
    }, isError ? 5000 : 2800);
  }

  function fmtTime(ms) {
    if (!ms || ms < 0) return "00:00";
    const total = Math.floor(ms / 1000);
    const m = Math.floor(total / 60);
    const s = total % 60;
    return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
  }

  function el(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }

  function fillCover(container, coverUrl, fallbackGlyph) {
    container.textContent = "";
    if (coverUrl) {
      const img = document.createElement("img");
      img.src = coverUrl;
      img.alt = "";
      img.addEventListener("error", () => {
        container.textContent = fallbackGlyph || "♪";
      });
      container.appendChild(img);
    } else {
      container.textContent = fallbackGlyph || "♪";
    }
  }

  function renderVinylDisc(container, playing) {
    container.textContent = "";
    container.classList.add("is-vinyl");

    const disc = el("div", `vinyl-disc${playing ? " playing" : ""}`);
    const sheen = el("div", "vinyl-sheen");
    const label = el("div", "vinyl-label");
    label.appendChild(el("span", "vinyl-glyph", "♪"));
    label.appendChild(el("div", "vinyl-spindle"));

    disc.append(sheen, label);
    container.appendChild(disc);
  }

  function fillNowCover(container, coverUrl, playing) {
    container.textContent = "";
    container.classList.remove("is-vinyl");
    if (coverUrl) {
      const img = document.createElement("img");
      img.src = coverUrl;
      img.alt = "";
      img.addEventListener("error", () => {
        renderVinylDisc(container, !!state.player.playing);
      });
      container.appendChild(img);
    } else {
      renderVinylDisc(container, playing);
    }
  }

  function updateVinylPlaybackState() {
    if (!dom.mainView) return;
    const disc = dom.mainView.querySelector(".vinyl-disc");
    if (disc) {
      disc.classList.toggle("playing", !!state.player.playing);
    }
  }

  async function rpc(method, params) {
    try {
      return await window.hyla.rpc(method, params || {});
    } catch (err) {
      showBanner(err && err.message ? err.message : String(err), true);
      throw err;
    }
  }

  function tracksByIdMap() {
    const map = new Map();
    for (const tr of state.library.tracks || []) {
      map.set(tr.id, tr);
    }
    return map;
  }

  function filteredTracks() {
    const tracks = state.library.tracks || [];
    const q = state.search.trim().toLowerCase();
    if (!q) return tracks;
    return tracks.filter((tr) =>
      [tr.title, tr.artist, tr.album].some((s) => String(s || "").toLowerCase().includes(q))
    );
  }

  function filteredAlbums() {
    const albums = state.library.albums || [];
    const q = state.search.trim().toLowerCase();
    if (!q) return albums;
    return albums.filter((al) =>
      [al.name, al.artist].some((s) => String(s || "").toLowerCase().includes(q))
    );
  }

  function closeModal() {
    dom.modalBackdrop.hidden = true;
    dom.modalBody.textContent = "";
  }

  function openModal(title, builder) {
    dom.modalTitle.textContent = title;
    dom.modalBody.textContent = "";
    builder(dom.modalBody);
    dom.modalBackdrop.hidden = false;
  }

  function openLyricsModal(track) {
    if (!track) return;
    openModal(`${t("editLyrics")} — ${track.title}`, (body) => {
      const area = el("textarea", "field");
      area.value = track.lyrics || "";
      area.placeholder = "[00:12.30] Lyric line";
      body.appendChild(area);

      const row = el("div", "form-row");
      const saveBtn = el("button", "btn primary", t("save"));
      const cancelBtn = el("button", "btn", t("cancel"));
      cancelBtn.addEventListener("click", closeModal);
      saveBtn.addEventListener("click", async () => {
        const res = await rpc("lyrics.save", { trackId: track.id, lyrics: area.value });
        if (res && res.library) state.library = res.library;
        if (res && res.player) state.player = res.player;
        closeModal();
        showBanner(t("savedLyrics"));
        renderAll();
      });
      row.appendChild(saveBtn);
      row.appendChild(cancelBtn);
      body.appendChild(row);
    });
  }

  function openAddToPlaylistModal(track) {
    if (!track) return;
    const playlists = state.library.playlists || [];
    openModal(`${t("addToPlaylist")} — ${track.title}`, (body) => {
      for (const pl of playlists) {
        const btn = el("button", "btn", `${pl.name} (${(pl.trackIds || []).length})`);
        btn.addEventListener("click", async () => {
          const lib = await rpc("playlist.addTrack", { playlistId: pl.id, trackId: track.id });
          if (lib) state.library = lib;
          closeModal();
          renderMain();
        });
        body.appendChild(btn);
      }
      const row = el("div", "form-row");
      const inp = el("input", "field");
      inp.placeholder = t("playlistNamePrompt");
      const createBtn = el("button", "btn primary", t("create"));
      createBtn.addEventListener("click", async () => {
        const name = inp.value.trim();
        if (!name) return;
        const lib = await rpc("playlist.create", { name, trackIds: [track.id] });
        if (lib) state.library = lib;
        closeModal();
        renderMain();
      });
      row.appendChild(inp);
      row.appendChild(createBtn);
      body.appendChild(row);
    });
  }

  function openPlaylistNameModal(initialName, onConfirm) {
    openModal(initialName ? t("renamePlaylist") : t("newPlaylist"), (body) => {
      const inp = el("input", "field");
      inp.value = initialName || "";
      inp.placeholder = t("playlistNamePrompt");
      body.appendChild(inp);
      const row = el("div", "form-row");
      const ok = el("button", "btn primary", t("save"));
      const cancel = el("button", "btn", t("cancel"));
      cancel.addEventListener("click", closeModal);
      ok.addEventListener("click", async () => {
        const val = inp.value.trim();
        if (!val) return;
        await onConfirm(val);
        closeModal();
      });
      row.appendChild(ok);
      row.appendChild(cancel);
      body.appendChild(row);
      setTimeout(() => inp.focus(), 20);
    });
  }

  function renderTabs() {
    dom.brandTitle.textContent = t("brand");
    dom.searchInput.placeholder = t("searchPlaceholder");
    dom.rescanBtn.textContent = state.library.scanning ? t("scanning") : t("rescan");
    dom.rescanBtn.disabled = !!state.library.scanning;
    dom.pbQueueBtn.textContent = `${t("queue")} (${(state.player.queue || []).length})`;

    const defs = [
      ["now", t("navNow")],
      ["albums", t("navAlbums")],
      ["playlists", t("navPlaylists")],
      ["songs", t("navSongs")],
      ["queue", t("navQueue")],
      ["sources", t("navSources")],
    ];

    dom.navTabs.textContent = "";
    for (const [id, label] of defs) {
      const b = el("button", `tab-btn${state.tab === id ? " active" : ""}`, label);
      b.type = "button";
      b.setAttribute("role", "tab");
      b.setAttribute("aria-selected", String(state.tab === id));
      b.addEventListener("click", () => {
        state.tab = id;
        renderAll();
      });
      dom.navTabs.appendChild(b);
    }
  }

  function renderPlayerBar() {
    const ps = state.player;
    const tr = ps.track;

    dom.pbCoverBtn.title = t("openNowPlaying");
    fillCover(dom.pbCover, tr && tr.coverUrl, "♪");

    if (tr) {
      dom.pbTitle.textContent = tr.title || "Untitled";
      dom.pbSub.textContent = ps.activeLyricText || tr.artist || t("unknownArtist");
      dom.pbFavBtn.disabled = false;
      const fav = !!tr.favorite;
      dom.pbFavBtn.textContent = fav ? "♥" : "♡";
      dom.pbFavBtn.setAttribute("aria-pressed", String(fav));
      dom.pbFavBtn.classList.toggle("active", fav);
    } else {
      dom.pbTitle.textContent = t("notPlaying");
      dom.pbSub.textContent = t("emptyHint");
      dom.pbFavBtn.disabled = true;
      dom.pbFavBtn.textContent = "♡";
      dom.pbFavBtn.setAttribute("aria-pressed", "false");
      dom.pbFavBtn.classList.remove("active");
    }

    dom.pbFavBtn.title = t("favorite");
    dom.pbShuffleBtn.title = t("shuffle");
    dom.pbPrevBtn.title = t("prev");
    dom.pbPlayBtn.title = ps.playing ? t("pause") : t("play");
    dom.pbNextBtn.title = t("next");
    dom.pbMuteBtn.title = t("mute");

    dom.pbShuffleBtn.setAttribute("aria-pressed", String(!!ps.shuffle));
    dom.pbShuffleBtn.classList.toggle("active", !!ps.shuffle);
    dom.pbPlayBtn.textContent = ps.loading ? "…" : (ps.playing ? "⏸" : "▶");

    const rep = ps.repeat || "all";
    dom.pbRepeatBtn.textContent = rep === "one" ? "↻1" : (rep === "all" ? "↻" : "→");
    dom.pbRepeatBtn.classList.toggle("active", rep !== "off");
    dom.pbRepeatBtn.setAttribute("aria-pressed", String(rep !== "off"));
    dom.pbRepeatBtn.title = rep === "one" ? t("repeatOne") : (rep === "all" ? t("repeatAll") : t("repeatOff"));

    dom.pbTimeCur.textContent = fmtTime(ps.positionMs);
    dom.pbTimeDur.textContent = fmtTime(ps.durationMs);
    if (!state.seeking) {
      const pct = ps.durationMs > 0 ? Math.round((ps.positionMs / ps.durationMs) * 1000) : 0;
      dom.pbSeek.value = String(Math.max(0, Math.min(1000, pct)));
    }
    dom.pbSeek.disabled = !tr || !ps.durationMs;

    dom.pbMuteBtn.textContent = ps.muted || ps.volume === 0 ? "🔇" : "🔊";
    dom.pbVolume.value = String(Math.round((ps.volume ?? 0.8) * 100));

    if (ps.error) {
      showBanner(ps.error, true);
    }
    updateVinylPlaybackState();
  }

  function renderTrackRows(tracks, options) {
    const opts = options || {};
    const wrap = el("div", "track-list");
    const playingId = state.player.track && state.player.track.id;

    tracks.forEach((tr, idx) => {
      const isPlaying = playingId === tr.id;
      const row = el("div", `track-row${isPlaying ? " playing" : ""}`);

      const num = el("div", "track-num", isPlaying && state.player.playing ? "▶" : String(tr.trackNum || idx + 1));
      const thumb = el("div", "cover-thumb");
      fillCover(thumb, tr.coverUrl, "♪");

      const main = el("div", "track-main");
      main.appendChild(el("div", "track-title", tr.title || "Untitled"));
      main.appendChild(el("div", "track-artist", tr.artist || t("unknownArtist")));
      main.addEventListener("click", async () => {
        const ps = await opts.onPlay(tr);
        if (ps) state.player = ps;
        renderAll();
      });

      const albumEl = el("div", "track-album", tr.album || t("unknownAlbum"));
      const durEl = el("div", "track-dur", fmtTime(tr.durationMs));

      const acts = el("div", "track-actions");
      const favBtn = el("button", `icon-btn${tr.favorite ? " active" : ""}`, tr.favorite ? "♥" : "♡");
      favBtn.type = "button";
      favBtn.title = t("favorite");
      favBtn.addEventListener("click", async (ev) => {
        ev.stopPropagation();
        const res = await rpc("favorite.toggle", { trackId: tr.id });
        if (res && res.library) state.library = res.library;
        if (res && res.player) state.player = res.player;
        renderAll();
      });
      acts.appendChild(favBtn);

      if (!opts.hideQueueAdd) {
        const qBtn = el("button", "icon-btn", "+");
        qBtn.type = "button";
        qBtn.title = t("addToQueue");
        qBtn.addEventListener("click", async (ev) => {
          ev.stopPropagation();
          const ps = await rpc("player.queueAdd", { trackId: tr.id });
          if (ps) state.player = ps;
          renderTabs();
        });
        acts.appendChild(qBtn);
      }

      if (!opts.hideAddToPlaylist) {
        const plBtn = el("button", "icon-btn", "≡+");
        plBtn.type = "button";
        plBtn.title = t("addToPlaylist");
        plBtn.addEventListener("click", (ev) => {
          ev.stopPropagation();
          openAddToPlaylistModal(tr);
        });
        acts.appendChild(plBtn);
      }

      if (opts.onRemove) {
        const rmBtn = el("button", "icon-btn", "✕");
        rmBtn.type = "button";
        rmBtn.title = opts.removeTitle || t("removeTrack");
        rmBtn.addEventListener("click", async (ev) => {
          ev.stopPropagation();
          await opts.onRemove(tr);
        });
        acts.appendChild(rmBtn);
      }

      row.append(num, thumb, main, albumEl, durEl, acts);
      wrap.appendChild(row);
    });
    return wrap;
  }

  function renderNowView() {
    const tr = state.player.track;
    if (!tr) {
      const box = el("div", "empty-state");
      box.appendChild(el("p", "", t("emptyHint")));
      const btn = el("button", "btn primary", t("navSources"));
      btn.addEventListener("click", () => {
        state.tab = "sources";
        renderAll();
      });
      box.appendChild(btn);
      dom.mainView.appendChild(box);
      return;
    }

    const lines = state.player.lyrics || [];
    const hasLyrics = lines.length > 0;
    const layout = el("div", hasLyrics ? "now-layout" : "now-layout no-lyrics");
    const left = el("div", "now-left");

    const cover = el("div", "cover-art now-cover");
    fillNowCover(cover, tr.coverUrl, !!state.player.playing);
    left.appendChild(cover);
    left.appendChild(el("h2", "now-title", tr.title));
    left.appendChild(el("div", "now-artist", `${tr.artist || t("unknownArtist")} · ${tr.album || t("unknownAlbum")}`));

    const badges = el("div", "now-meta-row");
    if (tr.year) badges.appendChild(el("span", "pill", String(tr.year)));
    badges.appendChild(el("span", "pill", tr.source === "url" ? "URL" : "LOCAL"));
    if (tr.durationMs) badges.appendChild(el("span", "pill", fmtTime(tr.durationMs)));
    left.appendChild(badges);

    const editBtn = el("button", "btn small ghost", t("editLyrics"));
    editBtn.type = "button";
    editBtn.addEventListener("click", () => openLyricsModal(tr));

    const fetchBtn = el(
      "button",
      "btn small ghost",
      state.player.lyricsSearching ? t("searchingLyrics") : t("fetchLyrics")
    );
    fetchBtn.type = "button";
    fetchBtn.disabled = !!state.player.lyricsSearching;
    fetchBtn.addEventListener("click", async () => {
      state.player.lyricsSearching = true;
      renderMain();
      try {
        const res = await rpc("lyrics.fetch", { trackId: tr.id });
        if (res && res.library) state.library = res.library;
        if (res && res.player) state.player = res.player;
        if (res && res.found) {
          showBanner(t("fetchedLyrics"));
        } else {
          showBanner(t("lyricsNotFound"));
        }
      } catch {
        // Error banner already shown by rpc().
      } finally {
        state.player.lyricsSearching = false;
        renderAll();
      }
    });

    if (!hasLyrics) {
      const actions = el("div", "now-actions");
      actions.append(fetchBtn, editBtn);
      left.appendChild(actions);
      layout.appendChild(left);
      dom.mainView.appendChild(layout);
      return;
    }

    const lyricsCard = el("div", "lyrics-card");
    const lHead = el("div", "lyrics-head");
    lHead.appendChild(el("span", "", t("lyricsTitle")));
    const headActions = el("div", "lyrics-head-actions");
    headActions.append(fetchBtn, editBtn);
    lHead.appendChild(headActions);
    lyricsCard.appendChild(lHead);

    const lScroll = el("div", "lyrics-scroll");
    lScroll.id = "lyricsScroll";
    lines.forEach((ln, idx) => {
      const lineBtn = el("button", `lyric-line${idx === state.player.activeLyricIndex ? " active" : ""}`);
      lineBtn.type = "button";
      lineBtn.dataset.lyricIdx = String(idx);
      lineBtn.appendChild(el("div", "lyric-main", ln.text || ""));
      if (ln.translation) {
        lineBtn.appendChild(el("div", "lyric-trans", ln.translation));
      }
      if (typeof ln.atMs === "number") {
        lineBtn.addEventListener("click", async () => {
          const ps = await rpc("player.seek", { positionMs: ln.atMs });
          if (ps) state.player = ps;
          renderPlayerBar();
          updateActiveLyricDOM();
        });
      }
      lScroll.appendChild(lineBtn);
    });
    lyricsCard.appendChild(lScroll);

    layout.append(left, lyricsCard);
    dom.mainView.appendChild(layout);
    scrollActiveLyricIntoView(false);
  }

  function updateActiveLyricDOM() {
    const scroller = document.getElementById("lyricsScroll");
    if (!scroller) return;
    const idx = state.player.activeLyricIndex;
    const children = scroller.querySelectorAll(".lyric-line");
    children.forEach((node) => {
      const active = Number(node.dataset.lyricIdx) === idx;
      node.classList.toggle("active", active);
    });
    scrollActiveLyricIntoView(true);
  }

  function scrollActiveLyricIntoView(smooth) {
    const scroller = document.getElementById("lyricsScroll");
    if (!scroller) return;
    const active = scroller.querySelector(".lyric-line.active");
    if (active && typeof active.scrollIntoView === "function") {
      active.scrollIntoView({ block: "center", behavior: smooth ? "smooth" : "auto" });
    }
  }

  function renderAlbumsView() {
    const albums = state.library.albums || [];
    if (state.selectedAlbumId) {
      const album = albums.find((a) => a.id === state.selectedAlbumId);
      if (album) {
        const backBtn = el("button", "btn small ghost", t("backToAlbums"));
        backBtn.style.marginBottom = "12px";
        backBtn.addEventListener("click", () => {
          state.selectedAlbumId = "";
          renderMain();
        });
        dom.mainView.appendChild(backBtn);

        const hero = el("div", "album-hero");
        const cover = el("div", "cover-art album-hero-cover");
        fillCover(cover, album.coverUrl, "♫");
        const meta = el("div", "");
        meta.appendChild(el("h2", "now-title", album.name));
        const subParts = [album.artist || t("unknownArtist")];
        if (album.year) subParts.push(String(album.year));
        subParts.push(t("tracksCount", { n: album.trackCount }));
        meta.appendChild(el("div", "section-sub", subParts.join(" · ")));
        const playBtn = el("button", "btn primary", `▶ ${t("playAlbum")}`);
        playBtn.style.marginTop = "10px";
        playBtn.addEventListener("click", async () => {
          const ps = await rpc("player.playAlbum", { albumId: album.id });
          if (ps) state.player = ps;
          renderAll();
        });
        meta.appendChild(playBtn);
        hero.append(cover, meta);
        dom.mainView.appendChild(hero);

        const byId = tracksByIdMap();
        const albumTracks = (album.trackIds || []).map((id) => byId.get(id)).filter(Boolean);
        dom.mainView.appendChild(
          renderTrackRows(albumTracks, {
            onPlay: (tr) => rpc("player.playAlbum", { albumId: album.id, startTrackId: tr.id }),
          })
        );
        return;
      }
      state.selectedAlbumId = "";
    }

    const head = el("div", "section-head");
    head.appendChild(el("h2", "section-title", t("albumsTitle")));
    dom.mainView.appendChild(head);

    const visible = filteredAlbums();
    if (visible.length === 0) {
      dom.mainView.appendChild(el("div", "empty-state", t("emptyAlbums")));
      return;
    }

    const grid = el("div", "album-grid");
    for (const al of visible) {
      const card = el("button", "album-card");
      card.type = "button";
      const cover = el("div", "cover-art album-cover");
      fillCover(cover, al.coverUrl, "♫");
      card.appendChild(cover);
      card.appendChild(el("div", "album-name", al.name));
      card.appendChild(el("div", "album-artist", `${al.artist || t("unknownArtist")} · ${t("tracksCount", { n: al.trackCount })}`));
      card.addEventListener("click", () => {
        state.selectedAlbumId = al.id;
        renderMain();
      });
      grid.appendChild(card);
    }
    dom.mainView.appendChild(grid);
  }

  function renderPlaylistsView() {
    const head = el("div", "section-head");
    head.appendChild(el("h2", "section-title", t("playlistsTitle")));
    const newBtn = el("button", "btn primary small", `+ ${t("newPlaylist")}`);
    newBtn.addEventListener("click", () => {
      openPlaylistNameModal("", async (name) => {
        const lib = await rpc("playlist.create", { name, trackIds: [] });
        if (lib) {
          state.library = lib;
          const created = (lib.playlists || [])[lib.playlists.length - 1];
          if (created) state.selectedPlaylistId = created.id;
        }
        renderMain();
      });
    });
    head.appendChild(newBtn);
    dom.mainView.appendChild(head);

    const layout = el("div", "playlists-layout");
    const side = el("div", "playlist-sidebar");
    const allTracks = state.library.tracks || [];
    const favCount = allTracks.filter((tr) => tr.favorite).length;

    const addSideItem = (id, name, count) => {
      const btn = el("button", `playlist-item${state.selectedPlaylistId === id ? " active" : ""}`);
      btn.type = "button";
      btn.appendChild(el("span", "", name));
      btn.appendChild(el("span", "pill", String(count)));
      btn.addEventListener("click", () => {
        state.selectedPlaylistId = id;
        renderMain();
      });
      side.appendChild(btn);
    };

    addSideItem("__favorites__", `♥ ${t("favorites")}`, favCount);
    for (const pl of state.library.playlists || []) {
      addSideItem(pl.id, pl.name, (pl.trackIds || []).length);
    }

    const content = el("div", "");
    const plId = state.selectedPlaylistId || "__favorites__";
    const isFav = plId === "__favorites__";
    const activePlaylist = (state.library.playlists || []).find((p) => p.id === plId);

    if (!isFav && !activePlaylist) {
      state.selectedPlaylistId = "__favorites__";
    }

    const pHead = el("div", "section-head");
    const plTitle = isFav ? t("favorites") : activePlaylist.name;
    pHead.appendChild(el("h3", "section-title", plTitle));
    const pActs = el("div", "form-row");

    const playBtn = el("button", "btn primary small", `▶ ${t("playPlaylist")}`);
    playBtn.addEventListener("click", async () => {
      const ps = await rpc("player.playPlaylist", { playlistId: plId });
      if (ps) state.player = ps;
      renderAll();
    });
    pActs.appendChild(playBtn);

    if (!isFav && activePlaylist) {
      const renBtn = el("button", "btn small", t("renamePlaylist"));
      renBtn.addEventListener("click", () => {
        openPlaylistNameModal(activePlaylist.name, async (name) => {
          const lib = await rpc("playlist.rename", { id: activePlaylist.id, name });
          if (lib) state.library = lib;
          renderMain();
        });
      });
      const delBtn = el("button", "btn small danger", t("deletePlaylist"));
      delBtn.addEventListener("click", async () => {
        const lib = await rpc("playlist.delete", { id: activePlaylist.id });
        if (lib) state.library = lib;
        state.selectedPlaylistId = "__favorites__";
        renderMain();
      });
      pActs.append(renBtn, delBtn);
    }
    pHead.appendChild(pActs);
    content.appendChild(pHead);

    const byId = tracksByIdMap();
    const listTracks = isFav
      ? allTracks.filter((tr) => tr.favorite)
      : (activePlaylist ? (activePlaylist.trackIds || []).map((id) => byId.get(id)).filter(Boolean) : []);

    if (listTracks.length === 0) {
      content.appendChild(el("div", "empty-state", t("emptyPlaylistTracks")));
    } else {
      content.appendChild(
        renderTrackRows(listTracks, {
          onPlay: (tr) => rpc("player.playPlaylist", { playlistId: plId, startTrackId: tr.id }),
          hideAddToPlaylist: true,
          removeTitle: t("removeFromPlaylist"),
          onRemove: isFav
            ? async (tr) => {
                const res = await rpc("favorite.toggle", { trackId: tr.id });
                if (res && res.library) state.library = res.library;
                if (res && res.player) state.player = res.player;
                renderAll();
              }
            : async (tr) => {
                const lib = await rpc("playlist.removeTrack", { playlistId: plId, trackId: tr.id });
                if (lib) state.library = lib;
                renderMain();
              },
        })
      );
    }

    layout.append(side, content);
    dom.mainView.appendChild(layout);
  }

  function renderSongsView() {
    const visible = filteredTracks();
    const head = el("div", "section-head");
    head.appendChild(el("h2", "section-title", `${t("allSongs")} (${visible.length})`));
    if (visible.length > 0) {
      const playAll = el("button", "btn primary small", `▶ ${t("playAll")}`);
      playAll.addEventListener("click", async () => {
        const ps = await rpc("player.playTrack", {
          trackId: visible[0].id,
          queueIds: visible.map((x) => x.id),
        });
        if (ps) state.player = ps;
        renderAll();
      });
      head.appendChild(playAll);
    }
    dom.mainView.appendChild(head);

    if (visible.length === 0) {
      dom.mainView.appendChild(el("div", "empty-state", t("emptySongs")));
      return;
    }

    const qIds = visible.map((x) => x.id);
    dom.mainView.appendChild(
      renderTrackRows(visible, {
        onPlay: (tr) => rpc("player.playTrack", { trackId: tr.id, queueIds: qIds }),
        removeTitle: t("removeTrack"),
        onRemove: async (tr) => {
          const lib = await rpc("library.removeTrack", { trackId: tr.id });
          if (lib) state.library = lib;
          renderAll();
        },
      })
    );
  }

  function renderQueueView() {
    const q = state.player.queue || [];
    const head = el("div", "section-head");
    head.appendChild(el("h2", "section-title", `${t("queueTitle")} (${q.length})`));
    if (q.length > 0) {
      const clearBtn = el("button", "btn small danger", t("clearQueue"));
      clearBtn.addEventListener("click", async () => {
        const ps = await rpc("player.queueClear", {});
        if (ps) state.player = ps;
        renderAll();
      });
      head.appendChild(clearBtn);
    }
    dom.mainView.appendChild(head);

    if (q.length === 0) {
      dom.mainView.appendChild(el("div", "empty-state", t("emptyQueue")));
      return;
    }

    const qIds = q.map((x) => x.id);
    dom.mainView.appendChild(
      renderTrackRows(q, {
        hideQueueAdd: true,
        onPlay: (tr) => rpc("player.playTrack", { trackId: tr.id, queueIds: qIds }),
        removeTitle: t("clearQueue"),
        onRemove: async (tr) => {
          const ps = await rpc("player.queueRemove", { trackId: tr.id });
          if (ps) state.player = ps;
          renderAll();
        },
      })
    );
  }

  function renderSourcesView() {
    const head = el("div", "section-head");
    head.appendChild(el("h2", "section-title", t("sourcesTitle")));
    dom.mainView.appendChild(head);

    const grid = el("div", "cards-grid");

    // Card 1: Local folders
    const folderCard = el("div", "panel-card");
    folderCard.appendChild(el("h3", "", t("foldersTitle")));
    const folderForm = el("div", "form-row");
    const folderInp = el("input", "field");
    folderInp.placeholder = t("folderPlaceholder");
    const folderAddBtn = el("button", "btn primary small", t("addFolder"));
    folderAddBtn.addEventListener("click", async () => {
      const p = folderInp.value.trim();
      if (!p) return;
      const lib = await rpc("library.addFolder", { path: p });
      if (lib) state.library = lib;
      folderInp.value = "";
      renderAll();
    });
    folderForm.append(folderInp, folderAddBtn);
    folderCard.appendChild(folderForm);

    const folders = state.library.folders || [];
    if (folders.length === 0) {
      folderCard.appendChild(el("div", "section-sub", t("noFolders")));
    } else {
      for (const dir of folders) {
        const row = el("div", "folder-chip-row");
        row.appendChild(el("span", "", dir));
        const rm = el("button", "icon-btn", "✕");
        rm.addEventListener("click", async () => {
          const lib = await rpc("library.removeFolder", { path: dir });
          if (lib) state.library = lib;
          renderAll();
        });
        row.appendChild(rm);
        folderCard.appendChild(row);
      }
    }

    // Card 2: Add URL
    const urlCard = el("div", "panel-card");
    urlCard.appendChild(el("h3", "", t("addUrlTitle")));
    const urlInp = el("input", "field");
    urlInp.placeholder = t("urlPlaceholder");
    const titleInp = el("input", "field");
    titleInp.placeholder = t("titlePlaceholder");
    const artistInp = el("input", "field");
    artistInp.placeholder = t("artistPlaceholder");
    const albumInp = el("input", "field");
    albumInp.placeholder = t("albumPlaceholder");
    const lrcInp = el("textarea", "field");
    lrcInp.placeholder = t("lrcOptionalPlaceholder");
    const addUrlBtn = el("button", "btn primary", t("addUrlBtn"));
    addUrlBtn.addEventListener("click", async () => {
      const url = urlInp.value.trim();
      if (!url) return;
      const lib = await rpc("library.addUrl", {
        url,
        title: titleInp.value.trim(),
        artist: artistInp.value.trim(),
        album: albumInp.value.trim(),
        lyrics: lrcInp.value,
      });
      if (lib) state.library = lib;
      urlInp.value = "";
      titleInp.value = "";
      artistInp.value = "";
      albumInp.value = "";
      lrcInp.value = "";
      showBanner(t("addedUrl"));
      renderAll();
    });
    urlCard.append(urlInp, titleInp, artistInp, albumInp, lrcInp, addUrlBtn);

    // Card 3: Import M3U
    const m3uCard = el("div", "panel-card");
    m3uCard.appendChild(el("h3", "", t("m3uTitle")));
    const m3uPath = el("input", "field");
    m3uPath.placeholder = t("m3uPathPlaceholder");
    const m3uName = el("input", "field");
    m3uName.placeholder = t("m3uNamePlaceholder");
    const m3uContent = el("textarea", "field");
    m3uContent.placeholder = t("m3uContentPlaceholder");
    const m3uBtn = el("button", "btn primary", t("importM3UBtn"));
    m3uBtn.addEventListener("click", async () => {
      const lib = await rpc("library.importM3U", {
        path: m3uPath.value.trim(),
        content: m3uContent.value,
        playlistName: m3uName.value.trim(),
      });
      if (lib) state.library = lib;
      m3uPath.value = "";
      m3uName.value = "";
      m3uContent.value = "";
      showBanner(t("importedM3U"));
      renderAll();
    });
    m3uCard.append(m3uPath, m3uName, m3uContent, m3uBtn);

    grid.append(folderCard, urlCard, m3uCard);
    dom.mainView.appendChild(grid);
  }

  function renderMain() {
    dom.mainView.textContent = "";
    switch (state.tab) {
      case "albums":
        renderAlbumsView();
        break;
      case "playlists":
        renderPlaylistsView();
        break;
      case "songs":
        renderSongsView();
        break;
      case "queue":
        renderQueueView();
        break;
      case "sources":
        renderSourcesView();
        break;
      case "now":
      default:
        renderNowView();
        break;
    }
  }

  function renderAll() {
    renderTabs();
    renderMain();
    renderPlayerBar();
  }

  // Event bindings
  dom.searchInput.addEventListener("input", () => {
    state.search = dom.searchInput.value;
    if (state.tab !== "albums" && state.tab !== "songs") {
      state.tab = "songs";
      renderTabs();
    }
    renderMain();
  });

  dom.rescanBtn.addEventListener("click", async () => {
    const lib = await rpc("library.rescan", {});
    if (lib) state.library = lib;
    renderAll();
  });

  dom.pbCoverBtn.addEventListener("click", () => {
    state.tab = "now";
    renderAll();
  });

  dom.pbQueueBtn.addEventListener("click", () => {
    state.tab = "queue";
    renderAll();
  });

  dom.pbFavBtn.addEventListener("click", async () => {
    const tr = state.player.track;
    if (!tr) return;
    const res = await rpc("favorite.toggle", { trackId: tr.id });
    if (res && res.library) state.library = res.library;
    if (res && res.player) state.player = res.player;
    renderAll();
  });

  dom.pbShuffleBtn.addEventListener("click", async () => {
    const ps = await rpc("player.toggleShuffle", {});
    if (ps) state.player = ps;
    renderPlayerBar();
  });

  dom.pbPrevBtn.addEventListener("click", async () => {
    const ps = await rpc("player.prev", {});
    if (ps) state.player = ps;
    renderAll();
  });

  dom.pbPlayBtn.addEventListener("click", async () => {
    if (!state.player.track && (state.library.tracks || []).length > 0) {
      const first = state.library.tracks[0];
      const ps = await rpc("player.playTrack", {
        trackId: first.id,
        queueIds: state.library.tracks.map((x) => x.id),
      });
      if (ps) state.player = ps;
      renderAll();
      return;
    }
    const ps = await rpc("player.togglePlay", {});
    if (ps) state.player = ps;
    renderAll();
  });

  dom.pbNextBtn.addEventListener("click", async () => {
    const ps = await rpc("player.next", {});
    if (ps) state.player = ps;
    renderAll();
  });

  dom.pbRepeatBtn.addEventListener("click", async () => {
    const ps = await rpc("player.cycleRepeat", {});
    if (ps) state.player = ps;
    renderPlayerBar();
  });

  dom.pbSeek.addEventListener("input", () => {
    state.seeking = true;
    const dur = state.player.durationMs || 0;
    const ms = Math.round((Number(dom.pbSeek.value) / 1000) * dur);
    dom.pbTimeCur.textContent = fmtTime(ms);
  });

  dom.pbSeek.addEventListener("change", async () => {
    const dur = state.player.durationMs || 0;
    const ms = Math.round((Number(dom.pbSeek.value) / 1000) * dur);
    state.seeking = false;
    const ps = await rpc("player.seek", { positionMs: ms });
    if (ps) state.player = ps;
    renderPlayerBar();
    updateActiveLyricDOM();
  });

  dom.pbMuteBtn.addEventListener("click", async () => {
    const ps = await rpc("player.toggleMute", {});
    if (ps) state.player = ps;
    renderPlayerBar();
  });

  dom.pbVolume.addEventListener("input", async () => {
    const vol = Math.max(0, Math.min(1, Number(dom.pbVolume.value) / 100));
    const ps = await rpc("player.setVolume", { volume: vol });
    if (ps) state.player = ps;
    renderPlayerBar();
  });

  dom.modalCloseBtn.addEventListener("click", closeModal);
  dom.modalBackdrop.addEventListener("click", (ev) => {
    if (ev.target === dom.modalBackdrop) closeModal();
  });

  // Live host / plugin events
  if (window.hyla && typeof window.hyla.on === "function") {
    window.hyla.on("music.state", (ps) => {
      if (!ps) return;
      const prevId = state.player.track && state.player.track.id;
      const nextId = ps.track && ps.track.id;
      state.player = ps;
      renderPlayerBar();
      if (state.tab === "now" || state.tab === "queue" || prevId !== nextId) {
        renderMain();
      }
    });

    window.hyla.on("music.tick", (tick) => {
      if (!tick) return;
      state.player.positionMs = tick.positionMs ?? state.player.positionMs;
      state.player.durationMs = tick.durationMs ?? state.player.durationMs;
      state.player.playing = tick.playing ?? state.player.playing;
      const lyricChanged = state.player.activeLyricIndex !== tick.activeLyricIndex;
      state.player.activeLyricIndex = tick.activeLyricIndex ?? -1;
      state.player.activeLyricText = tick.activeLyricText || "";
      state.player.activeLyricTrans = tick.activeLyricTrans || "";
      renderPlayerBar();
      if (lyricChanged && state.tab === "now") {
        updateActiveLyricDOM();
      }
    });

    window.hyla.on("music.library", (lib) => {
      if (!lib) return;
      state.library = lib;
      renderAll();
    });

    window.hyla.on("locale.changed", (payload) => {
      if (payload && payload.locale) {
        state.locale = normLocale(payload.locale);
        renderAll();
      }
    });
  }

  async function init() {
    try {
      const snap = await rpc("state.get", {});
      if (snap) {
        if (snap.locale) state.locale = normLocale(snap.locale);
        if (snap.player) state.player = snap.player;
        if (snap.library) state.library = snap.library;
      }
    } catch {
      // Banner already shown by rpc().
    }
    renderAll();
  }

  init();
})();
