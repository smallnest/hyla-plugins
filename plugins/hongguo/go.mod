module github.com/smallnest/hyla-plugins/plugins/hongguo

go 1.25.0

require github.com/beilunyang/openhongguo v0.4.1

require (
	github.com/smallnest/hyla-plugins/internal/pluginkit v0.0.0
	github.com/smallnest/hyla/sdk/go/hylaplugin v0.0.0-20261210103215-288f9521f16d
)

// Temporary until https://github.com/beilunyang/openhongguo/pull/25 is merged and released.
replace github.com/beilunyang/openhongguo => github.com/J3n5en/openhongguo v0.4.1-0.20261124180309-09a0160f6f72

replace github.com/smallnest/hyla-plugins/internal/pluginkit => ../../internal/pluginkit
