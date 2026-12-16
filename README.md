# Hyla Plugins

Official first-party plugins and marketplace catalog (`plugin_market.json`) for [Hyla](https://github.com/smallnest/hyla).

## Official Plugins

| Plugin ID | Directory | Type | Version | Description |
| --- | --- | --- | --- | --- |
| `hyla.timeline` | [`plugins/timeline`](plugins/timeline) | Go (`app`) + WebView | `1.0.0` | Interactive coding-agent turn timeline pane |
| `hyla.podcast` | [`plugins/podcast`](plugins/podcast) | Go (`app`) + WebView | `1.0.0` | Podcast player with RSS/Apple/Xiaoyuzhou, transcripts, and AI Q&A |
| `hyla.iptv` | [`plugins/iptv`](plugins/iptv) | Go (`app`) + WebView | `1.2.2` | Live IPTV player with XMLTV EPG and HLS proxy (`iptv.md` presets) |
| `hyla.pomodoro` | [`plugins/pomodoro`](plugins/pomodoro) | Go (`app`) + WebView | `1.0.1` | Pomodoro focus timer and 7-day focus analytics |
| `hyla.webgames` | [`plugins/webgames`](plugins/webgames) | Go (`app`) + WebView | `2.0.0` | Bee.games HTML5 mini-games pane |
| `hyla.hongguo` | [`plugins/hongguo`](plugins/hongguo) | Go (`app`) + WebView | `1.0.0` | Short drama pane with local ffmpeg playback |
| `hyla.camera` | [`plugins/camera`](plugins/camera) | Declarative WebView | `1.0.2` | Camera live preview, mic, and local recording |
| `hyla.music` | [`plugins/music`](plugins/music) | Go (`app`) + WebView | `1.0.3` | Native music player with synced LRC lyrics and sidebar mini-player |
| `hyla.magpie` | [`plugins/magpie`](plugins/magpie) | Go (`daemon`) | `1.0.0` | Magpie coding-agent gateway usage card |

## Development

Each Go plugin is an independent Go module depending on `github.com/smallnest/hyla/sdk/go/hylaplugin`.

### Test all plugins and the packaging tool

```sh
go mod tidy
go vet ./scripts/build-plugins && go test -race ./scripts/build-plugins
go run ./scripts/build-plugins -verify-market plugin_market.json
for mod in plugins/*/go.mod; do
  (cd "$(dirname "$mod")" && go vet ./... && go test -race ./...)
done
```

### Build and pack `.hylapkg` archives

```sh
sh scripts/build-plugins.sh
# Or target a single platform during local dev:
sh scripts/build-plugins.sh darwin/arm64
```

Outputs are written to `build/plugins/*.hylapkg` and `build/plugins/*.hylapkg.sha256`.

### Marketplace (`plugin_market.json`)

Hyla fetches the catalog from:

```
https://raw.githubusercontent.com/smallnest/hyla-plugins/master/plugin_market.json
```

When bumping a plugin version or permissions in `plugins/<name>/hyla-plugin.toml`, update `plugin_market.json` to match and verify with:

```sh
go run ./scripts/build-plugins -verify-market plugin_market.json
```

### Releasing

Tagging `v*` on `master` (e.g., `git tag v1.0.0 && git push origin v1.0.0`) runs [`.github/workflows/release.yml`](.github/workflows/release.yml), which tests every plugin, cross-compiles all 6 platforms (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`, `windows/arm64`), verifies SHA-256 checksums and release assets, and publishes the GitHub Release so `releases/latest/download/*.hylapkg` resolves automatically.
