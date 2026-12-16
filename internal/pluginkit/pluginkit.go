// Package pluginkit holds the helpers that every Hyla plugin needs in the
// same way. Each plugin is its own Go module, so a copy per plugin drifts:
// the locale rules and the store writes were already different in each copy.
package pluginkit

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

// NormalizeLocale maps a host locale tag to the tag that the plugins use.
// zh-CN, zh-SG, zh-Hans and bare zh become zh-Hans. ja-* becomes ja. en-*
// becomes en. Any other tag is kept as given (only trimmed) so the UI keeps
// the user's choice; an empty tag becomes en.
func NormalizeLocale(loc string) string {
	trimmed := strings.TrimSpace(loc)
	l := strings.ToLower(strings.ReplaceAll(trimmed, "_", "-"))
	switch {
	case l == "zh" || strings.HasPrefix(l, "zh-"):
		return "zh-Hans"
	case l == "ja" || strings.HasPrefix(l, "ja-"):
		return "ja"
	case l == "en" || strings.HasPrefix(l, "en-"):
		return "en"
	default:
		if trimmed != "" {
			return trimmed
		}
		return "en"
	}
}

// FindSession selects the session for an incoming request: the explicit
// session ID first, then a session that holds the pane, then the active
// session, and finally the first session. It returns nil when there are no
// sessions.
func FindSession(res *hylaplugin.HostGetStateResult, sessionID, paneID string) *hylaplugin.Session {
	if res == nil || len(res.State.Sessions) == 0 {
		return nil
	}
	sessions := res.State.Sessions
	if sessionID != "" {
		for i := range sessions {
			if sessions[i].ID == sessionID {
				return &sessions[i]
			}
		}
	}
	if paneID != "" {
		for i := range sessions {
			for j := range sessions[i].Panes {
				if sessions[i].Panes[j].ID == paneID {
					return &sessions[i]
				}
			}
		}
	}
	if res.ActiveSession != "" {
		for i := range sessions {
			if sessions[i].ID == res.ActiveSession {
				return &sessions[i]
			}
		}
	}
	return &sessions[0]
}

// DecodeParams unmarshals WebView RPC params into v. An empty payload is not
// an error so that methods without parameters accept an empty request.
// Bad JSON is reported to the caller instead of being read as zero values.
func DecodeParams(params json.RawMessage, v any) error {
	if len(strings.TrimSpace(string(params))) == 0 {
		return nil
	}
	if err := json.Unmarshal(params, v); err != nil {
		return hylaplugin.NewError(hylaplugin.ErrCodeInvalidParams, fmt.Sprintf("invalid params: %v", err))
	}
	return nil
}

// ValidateHTTPURL parses raw and accepts only http and https URLs that have
// a host. The error text never repeats the full URL: userinfo and query
// strings can hold credentials.
func ValidateHTTPURL(raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("URL must not be empty")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid URL")
	}
	if !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
		return nil, fmt.Errorf("unsupported URL scheme %q (expected http or https)", u.Scheme)
	}
	if strings.TrimSpace(u.Host) == "" {
		return nil, fmt.Errorf("URL missing host")
	}
	return u, nil
}

// IsLocalHost reports whether host names the local machine or a private
// network. The plugins use it to decide whether a proxy may be bypassed.
func IsLocalHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	if h == "" || h == "localhost" || h == "::1" || strings.HasSuffix(h, ".local") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate()
	}
	return false
}

// RedactURL returns scheme://host/path. Query strings are dropped because
// upstream media URLs often carry expiring tokens.
func RedactURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return "[invalid url]"
	}
	return u.Scheme + "://" + u.Host + u.EscapedPath()
}

// WriteFileAtomic replaces path with data. It writes a unique temporary file
// in the same directory, syncs it, and renames it over path so a crash leaves
// either the old file or the new one. A fixed ".tmp" name races when two
// writers run at once; fsync makes the rename durable.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// WriteJSONAtomic encodes v as indented JSON and stores it with
// WriteFileAtomic.
func WriteJSONAtomic(path string, v any, perm os.FileMode) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return WriteFileAtomic(path, data, perm)
}
