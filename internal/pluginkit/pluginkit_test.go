package pluginkit

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/smallnest/hyla/sdk/go/hylaplugin"
)

func TestNormalizeLocale(t *testing.T) {
	cases := map[string]string{
		"zh-CN":       "zh-Hans",
		"zh_CN":       "zh-Hans",
		"zh-Hans-CN":  "zh-Hans",
		"zh-TW":       "zh-Hans",
		" ja_JP ":     "ja",
		"en-US":       "en",
		"fr-FR":       "fr-FR",
		"":            "en",
		"   ":         "en",
		"zh-Hant-TW":  "zh-Hans",
	}
	for in, want := range cases {
		if got := NormalizeLocale(in); got != want {
			t.Errorf("NormalizeLocale(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDecodeParams(t *testing.T) {
	var req struct {
		ID string `json:"id"`
	}
	if err := DecodeParams(nil, &req); err != nil {
		t.Fatalf("empty params returned error: %v", err)
	}
	if err := DecodeParams(json.RawMessage(`{"id":"a"}`), &req); err != nil || req.ID != "a" {
		t.Fatalf("valid params: %v, id=%q", err, req.ID)
	}
	err := DecodeParams(json.RawMessage(`{"id":`), &req)
	var rpcErr *hylaplugin.RPCError
	if !errors.As(err, &rpcErr) || rpcErr.Code != hylaplugin.ErrCodeInvalidParams {
		t.Fatalf("bad params error = %v, want ErrCodeInvalidParams", err)
	}
}

func TestValidateHTTPURLAndRedact(t *testing.T) {
	if _, err := ValidateHTTPURL("ftp://example.com/a"); err == nil {
		t.Fatal("ftp URL accepted")
	}
	if _, err := ValidateHTTPURL("https://user:secret@example.com/a?token=x"); err != nil {
		t.Fatalf("https URL rejected: %v", err)
	}
	if got := RedactURL("https://cdn.example.com/v.mp4?token=secret"); got != "https://cdn.example.com/v.mp4" {
		t.Fatalf("RedactURL = %q", got)
	}
}

func TestIsLocalHost(t *testing.T) {
	for _, h := range []string{"localhost", "127.0.0.1", "10.0.0.2", "::1", "host.local"} {
		if !IsLocalHost(h) {
			t.Errorf("IsLocalHost(%q) = false", h)
		}
	}
	if IsLocalHost("example.com") {
		t.Error("IsLocalHost(example.com) = true")
	}
}

func TestWriteJSONAtomicReplacesAndLeavesNoTemp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	if err := WriteJSONAtomic(path, map[string]int{"a": 1}, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteJSONAtomic(path, map[string]int{"a": 2}, 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]int
	if err := json.Unmarshal(data, &got); err != nil || got["a"] != 2 {
		t.Fatalf("state = %s, err=%v", data, err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("leftover files: %d", len(entries))
	}
}
