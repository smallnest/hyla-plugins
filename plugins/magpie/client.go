// Magpie client reads usage, quotas, and request history from a Magpie
// coding agent gateway (defaulting to http://127.0.0.1:3425).
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	// pages bounds the reads of its requests, which one session's calls
	// may lie deep in.
	pages = 16
)

// Usage is Magpie's usage as the Info card shows it.
type Usage struct {
	Today       Bucket
	Session     int  // this pane's conversation's calls, 0 if another
	SessErr     bool // its calls are past the pages read
	SessionCost float64
	Latest      Call
	Windows     []Window // the plan's, closest to its limit first
}

// Call is the latest call through the gateway.
type Call struct {
	Status int
	Served string
	Ms     int
}

// Window is a plan's window, as left.
type Window struct {
	Provider string // the provider's name, as Magpie names it
	Key      string // the provider's key, as an agent's name: "antigravity"
	Name     string
	Left     float64 // percent
}

// Bucket is calls' count, tokens and cost, as Magpie keeps them.
type Bucket struct {
	Calls      int     `json:"calls"`
	Errors     int     `json:"errors"`
	Input      int     `json:"input"`
	Output     int     `json:"output"`
	CacheRead  int     `json:"cache_read"`
	CacheWrite int     `json:"cache_write"`
	Reasoning  int     `json:"reasoning"`
	Cost       float64 `json:"cost"`
}

// Count counts the bucket's tokens: input, output, cache read/write, and reasoning.
func (b Bucket) Count() int {
	return b.Input + b.Output + b.CacheRead + b.CacheWrite + b.Reasoning
}

// HitShare is the bucket's share of its input that the cache read, in percent.
func (b Bucket) HitShare() float64 {
	if in := b.Input + b.CacheRead + b.CacheWrite; in > 0 {
		return float64(b.CacheRead) * 100 / float64(in)
	}
	return 0
}

// defaultMagpieURL is where Magpie answers: MAGPIE_URL, else MAGPIE_PORT, else 3425.
func defaultMagpieURL() string {
	if u := strings.TrimSpace(os.Getenv("MAGPIE_URL")); u != "" {
		return strings.TrimRight(u, "/")
	}
	port := "3425"
	if p := strings.TrimSpace(os.Getenv("MAGPIE_PORT")); p != "" {
		port = p
	}
	return "http://127.0.0.1:" + port
}

// fetchMagpie reads Magpie at base: its usage, the calls of session and
// the plan windows.
func fetchMagpie(base, session string) (*Usage, error) {
	now := time.Now()
	if !runsMagpie(base) {
		return nil, errors.New("magpie does not run at " + base)
	}
	var usage usageJSON
	if err := getJSON(base+"/v1/magpie/usage", &usage); err != nil {
		return nil, err
	}
	u := &Usage{Today: usage.Bucket}
	if s := usage.Series; len(s) > 0 {
		if day := s[len(s)-1].Time; day != "" {
			if d, err := time.Parse(time.RFC3339, day); err == nil && sameDay(d, now) {
				u.Today = s[len(s)-1].Bucket
			}
		}
	}
	var quotas quotasJSON
	if err := getJSON(base+"/v1/magpie/quotas", &quotas); err == nil {
		u.Windows = mostLeft(quotas)
	}
	var reqs struct {
		requestsJSON
		Since string `json:"since"`
	}
	if err := getJSON(base+"/v1/magpie/usage/requests?limit=1", &reqs); err != nil || len(reqs.Rows) == 0 {
		return u, nil
	}
	l := reqs.Rows[0]
	u.Latest = Call{Status: l.Status, Served: l.Served, Ms: l.Ms}
	if session == "" {
		return u, nil
	}
	if l.Session == session && reqs.Total == 1 {
		u.Session, u.SessionCost = 1, l.Cost
		return u, nil
	}
	since, err := time.Parse(time.RFC3339, reqs.Since)
	if err != nil {
		since = startOfDay(now)
	}
	for page, offset := 0, 0; page < pages; page, offset = page+1, offset+500 {
		var r requestsJSON
		url := base + "/v1/magpie/usage/requests?limit=500&offset=" + strconv.Itoa(offset)
		if err := getJSON(url, &r); err != nil {
			u.SessErr = true
			return u, nil
		}
		for _, row := range r.Rows {
			if row.Session != session {
				continue
			}
			if t, err := time.Parse(time.RFC3339, row.T); err == nil && t.After(since) {
				u.Session++
				u.SessionCost += row.Cost
			}
		}
		if len(r.Rows) < 500 || offset+500 >= r.Total {
			return u, nil
		}
		if last := r.Rows[len(r.Rows)-1]; last.T != "" {
			if t, err := time.Parse(time.RFC3339, last.T); err == nil && t.Before(since) {
				return u, nil
			}
		}
	}
	u.SessErr = true
	return u, nil
}

// runsMagpie reports whether Magpie answers at base.
func runsMagpie(base string) bool {
	var root struct {
		Name string `json:"name"`
	}
	if err := getJSON(base+"/", &root); err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(root.Name), "magpie")
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func getJSON(url string, v any) error {
	client := http.Client{Timeout: 4 * time.Second}
	res, err := client.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, res.Status)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(v)
}

func mostLeft(q quotasJSON) []Window {
	var all []Window
	for _, p := range q.Data {
		for _, w := range p.Windows {
			if w.Unlimited {
				continue
			}
			all = append(all, Window{Provider: p.Name, Key: p.Provider, Name: w.Name, Left: w.Remaining})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Left < all[j].Left })
	return all
}

type usageJSON struct {
	Bucket
	Series []struct {
		Bucket
		Time string `json:"time"`
	} `json:"series"`
}

type requestsJSON struct {
	Total int `json:"total"`
	Rows  []struct {
		T       string  `json:"t"`
		Session string  `json:"session"`
		Status  int     `json:"status"`
		Served  string  `json:"served"`
		Ms      int     `json:"ms"`
		Cost    float64 `json:"cost"`
	} `json:"rows"`
}

type quotasJSON struct {
	Data []struct {
		Name     string `json:"name"`
		Provider string `json:"provider"`
		Windows  []struct {
			Name      string  `json:"name"`
			Remaining float64 `json:"remaining"`
			Unlimited bool    `json:"unlimited"`
		} `json:"windows"`
	} `json:"data"`
}

// formatCost formats dollars in short words: $1.18, $0.042, $0.0006.
func formatCost(c float64) string {
	switch {
	case c >= 100:
		return "$" + strconv.Itoa(int(math.Round(c)))
	case c >= 10:
		return "$" + strconv.FormatFloat(c, 'f', 1, 64)
	case c >= 1:
		return "$" + strconv.FormatFloat(c, 'f', 2, 64)
	case c >= 0.01:
		return "$" + strconv.FormatFloat(c, 'f', 3, 64)
	case c > 0:
		return "$" + strconv.FormatFloat(c, 'f', 4, 64)
	}
	return "$0"
}

// formatTokensShort formats token counts in short words: 1.2M, 34.5k, 812.
func formatTokensShort(n int) string {
	switch {
	case n >= 10_000_000:
		return strconv.Itoa(n/1_000_000) + "M"
	case n >= 1_000_000:
		return strconv.FormatFloat(float64(n)/1e6, 'f', 1, 64) + "M"
	case n >= 100_000:
		return strconv.Itoa(n/1_000) + "k"
	case n >= 1_000:
		return strconv.FormatFloat(float64(n)/1e3, 'f', 1, 64) + "k"
	}
	return strconv.Itoa(n)
}
