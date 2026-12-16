package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A cover URL carries a per-process token; a request without that token is
// refused, so other local processes cannot read the covers.
func TestCoverServerRequiresToken(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.jpg"), []byte("jpg"), 0o644); err != nil {
		t.Fatal(err)
	}
	cs, err := StartCoverServer(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	resp, err := http.Get(cs.URLFor("a.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("tokenized URL: status %d", resp.StatusCode)
	}

	unauthed := cs.baseURL + "/cover/a.jpg"
	resp, err = http.Get(unauthed)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("cover served without token")
	}
	if strings.Contains(cs.URLFor("a.jpg"), cs.token) == false {
		t.Fatal("URLFor does not include token")
	}
}
