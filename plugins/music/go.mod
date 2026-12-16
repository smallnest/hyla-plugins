module github.com/smallnest/hyla-plugins/plugins/music

go 1.27.3

require (
	github.com/dhowden/tag v0.0.0-20240417053706-3d75831295e8
	github.com/egoist/mygo v0.10.0
	github.com/smallnest/hyla/sdk/go/hylaplugin v0.0.0-20261210103215-288f9521f16d
)

require (
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/hajimehoshi/go-mp3 v0.3.4 // indirect
	github.com/icza/bitio v1.1.0 // indirect
	github.com/jfreymuth/oggvorbis v1.0.5 // indirect
	github.com/jfreymuth/vorbis v1.0.2 // indirect
	github.com/mewkiz/flac v1.0.14 // indirect
	github.com/mewkiz/pkg v0.0.0-20250417130911-3f050ff8c56d // indirect
	github.com/mewpkg/term v0.0.0-20241026122259-37a80af23985 // indirect
	github.com/smallnest/hyla-plugins/internal/pluginkit v0.0.0
	github.com/tphakala/go-aac v0.7.1 // indirect
	github.com/tphakala/simd v1.11.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
)

replace github.com/smallnest/hyla-plugins/internal/pluginkit => ../../internal/pluginkit
