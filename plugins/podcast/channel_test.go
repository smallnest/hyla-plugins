package main

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// allTo is a client that sends every host to srv, as a feed host and a
// channel page would answer here: the subscriptions are https, and srv's
// certificate names a loopback address.
func allTo(t *testing.T, srv *httptest.Server) *http.Client {
	t.Helper()
	addr := strings.TrimPrefix(srv.URL, "https://")
	return &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, addr)
		},
	}}
}

// A feed host refuses an address with a page, as feed.xyzfm.space does
// for a machine outside its whitelist: the podcast's channel page, which
// a subscription kept, has the same episodes, and says how many the
// podcast has.
func TestRefreshFallsBackToChannelPage(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/feed/"):
			_, _ = io.WriteString(w, `<!doctype html><html><body>403 Forbidden</body></html>`)
		case strings.HasPrefix(r.URL.Path, "/podcast/"):
			_, _ = io.WriteString(w, `<html><head><script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"podcast":{"pid":"evgg6xle9rdc","title":"42章经","author":"KaiQu","episodeCount":77,"episodes":[{"eid":"e1","title":"第1期","duration":600,"enclosure":{"url":"https://media.xyzcdn.net/a.m4a"}}]}}}}</script></head></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	feedURL := "https://feed.xyzfm.space/evgg6xle9rdc"
	siteURL := "https://www.xiaoyuzhoufm.com/podcast/evgg6xle9rdc"
	f, eps, err := resolveFeed(context.Background(), allTo(t, srv), "", feedURL, siteURL)
	if err != nil {
		t.Fatalf("resolveFeed: %v", err)
	}
	if f.Title != "42章经" || f.TotalEpisodes != 77 || len(eps) != 1 || eps[0].Title != "第1期" {
		t.Fatalf("feed=%+v eps=%+v", f, eps)
	}
	if f.FeedURL != feedURL {
		t.Fatalf("the subscription's own address is %q, want %q", f.FeedURL, feedURL)
	}
	if f.SiteURL != siteURL {
		t.Fatalf("site is %q, want the channel page", f.SiteURL)
	}
}

// A feed that answers as a feed is the refresh's own, and no page is
// asked: the subscription's episodes come from it.
func TestRefreshKeepsItsFeed(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, ".xml") {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = io.WriteString(w, `<rss version="2.0"><channel><title>Own Feed</title><item><title>A</title><guid>a</guid><enclosure url="https://cdn.example.com/a.mp3"/></item></channel></rss>`)
	}))
	defer srv.Close()

	f, eps, err := resolveFeed(context.Background(), allTo(t, srv), "", "https://feed.example.com/own.xml",
		"https://www.xiaoyuzhoufm.com/podcast/evgg6xle9rdc")
	if err != nil || f.Title != "Own Feed" || len(eps) != 1 || f.TotalEpisodes != 0 {
		t.Fatalf("f=%+v eps=%+v err=%v", f, eps, err)
	}
	if f.FeedURL != "https://feed.example.com/own.xml" {
		t.Fatalf("feed address is %q", f.FeedURL)
	}
}

// pageURL keeps a channel page, and nothing else.
func TestPageURL(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"https://www.xiaoyuzhoufm.com/podcast/evgg6xle9rdc", "https://www.xiaoyuzhoufm.com/podcast/evgg6xle9rdc"},
		{"https://xiaoyuzhoufm.com/podcast/abc", "https://xiaoyuzhoufm.com/podcast/abc"},
		{"https://www.xiaoyuzhoufm.com/episode/abc", ""},
		{"https://feed.xyzfm.space/evgg6xle9rdc", ""},
		{"", ""},
	} {
		if got := pageURL(tc.in); got != tc.want {
			t.Errorf("pageURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
