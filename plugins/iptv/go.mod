module github.com/smallnest/hyla-plugins/plugins/iptv

go 1.24.0

require golang.org/x/text v0.30.0

require (
	github.com/smallnest/hyla-plugins/internal/pluginkit v0.0.0
	github.com/smallnest/hyla/sdk/go/hylaplugin v0.0.0-20261210103215-288f9521f16d
)

replace github.com/smallnest/hyla-plugins/internal/pluginkit => ../../internal/pluginkit
