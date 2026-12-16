# Music (`hyla.music`)

Native audio music player plugin for Hyla powered by [`github.com/egoist/mygo/audio`](https://github.com/egoist/mygo).

## Features

- **Background Native Audio Playback**: Plays MP3, FLAC, Ogg Vorbis, AAC/M4A, WAV, and remote HTTP audio URLs directly from the plugin process so music continues playing smoothly even after closing the Music pane.
- **Persistent Sidebar Mini-Player (`sidebar.footer`)**: Displays track title, live synced lyric line, progress bar, and playback controls (`Prev`, `Play/Pause`, `Next`, `Open Pane`, `Stop`) at the bottom of Hyla's sidebar—or floats cleanly at the bottom-left when the sidebar is collapsed. Automatically hides when playback stops (`0px`).
- **Synced LRC Lyrics**: Reads sidecar `.lrc` files (including bilingual translation timestamps) or inline LRC edits, automatically searches and downloads missing synced LRC lyrics (saving sibling `.lrc` files for local tracks), highlights the active line, auto-scrolls, and supports click-to-seek.
- **Albums & Playlists**: Groups tracks by album with embedded cover art (`id3` / `mp4` / `flac`), supports Favorites, user playlists (create / rename / delete / add / remove), and M3U playlist import.
- **Shortcuts & Command Palette**:
  - `Cmd/Ctrl + Alt + U`: Open Music Pane
  - Command Palette actions: `Open Music Pane`, `Music: Play / Pause`, `Music: Next Track`, `Music: Previous Track`.
