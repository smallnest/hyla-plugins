# Hyla Hongguo Drama Plugin (`hyla.hongguo`)

Standalone sandboxed WebView pane plugin for Hyla that lets you browse channels (`All`, `Recommended`, `Live Action`, `Comic`, `Ranking`), search short dramas, track watch history, decrypt DRM-protected episodes locally via `ffmpeg`, pop out Picture-in-Picture, and automatically pause playback when a coding agent finishes its turn.

Because `openhongguo` runs inside this independent out-of-process plugin binary, protocol or signature updates can be released and upgraded directly through Hyla's Plugin Marketplace without rebuilding the main Hyla app.

## Features

- **Browse, Filter & Search**: Channel tabs (`全部`, `推荐`, `真人剧`, `漫剧`, `榜单`), infinite pagination (`Load More`), featured hero card, continue-watching strip, and keyword search.
- **Local Loopback Media & Cover Server**: Token-gated `127.0.0.1` HTTP server supporting HTTP `206 Partial Content` Range seeking for decrypted `.mp4` files and disk-cached poster conversion (`HEIC` -> `JPEG`).
- **DRM Decryption & Next-Episode Prefetch**: Automatically derives content keys locally and remuxes protected MP4 streams with `ffmpeg`, plus pre-warms the next playable episode after 10s (or 30%).
- **Coding-Agent Auto-Pause**: Pauses playback when a coding agent in Hyla transitions from `working` to `idle` / `waiting` / `failed`, with a one-click resume pill.
- **Picture-in-Picture & Shortcuts**: `Space` (play/pause), `←`/`→` (seek ±5s), `↑`/`↓` (volume), `M` (mute), `N`/`P` (next/prev episode), `Escape` (back to list).

## Local Development

```sh
(cd plugins/hongguo && go build -o bin/hyla-hongguo .)
hyla plugin link /Users/smallnest/ai/hyla/plugins/hongguo --grant-all
```

Once enabled, open via **Pane › Open Hongguo Drama Pane** (`⌥⌘V` / `Ctrl+Alt+V`) or the Command Palette (`⌘P`).

## Package & Install (`.hylapkg`)

```sh
(cd plugins/hongguo && go build -o bin/hyla-hongguo .)
hyla plugin pack ./plugins/hongguo -o hyla-hongguo.hylapkg
hyla plugin install ./hyla-hongguo.hylapkg --grant-all
```

## Tests

```sh
cd plugins/hongguo && go test -race -v ./...
```
