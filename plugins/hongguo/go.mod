module github.com/smallnest/hyla-plugins/plugins/hongguo

go 1.25.0

require github.com/beilunyang/openhongguo v0.4.1

require (
	github.com/smallnest/hyla-plugins/internal/pluginkit v0.0.0
	github.com/smallnest/hyla/sdk/go/hylaplugin v0.0.0-20261210103215-288f9521f16d
)

// Temporary until https://github.com/beilunyang/openhongguo/pull/30 is merged and released.
// Includes PR #25 (keep x-medusa on playback) and PR #30 (zero device risk flags).
replace github.com/beilunyang/openhongguo => github.com/hoangnecon/openhongguo v0.4.1-0.20261216201726-730b6c37b0e1

replace github.com/smallnest/hyla-plugins/internal/pluginkit => ../../internal/pluginkit
