package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func readViews(t *testing.T, dir string) (views []pageView, raw string) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(dir, "analytics", "*.jsonl"))
	for _, name := range files {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if info, _ := os.Stat(name); info.Mode().Perm() != 0o600 {
			t.Errorf("%s mode %v", name, info.Mode().Perm())
		}
		raw += string(b)
		sc := bufio.NewScanner(strings.NewReader(string(b)))
		for sc.Scan() {
			var v pageView
			if err := json.Unmarshal(sc.Bytes(), &v); err != nil {
				t.Fatalf("bad line %q: %v", sc.Text(), err)
			}
			views = append(views, v)
		}
	}
	return views, raw
}

func TestAnalyticsRecordsPages(t *testing.T) {
	f := newFixture(t, nil)
	fixed := time.Date(2026, 12, 9, 14, 30, 0, 0, time.UTC)
	f.s.analytics.now = func() time.Time { return fixed }

	f.do("GET", "/", "", "", map[string]string{"Referer": "https://www.google.com/search?q=polynux"})
	f.do("GET", "/en", "", "", map[string]string{
		"User-Agent": "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) Mobile/15E148",
		"Referer":    "https://example.com/en/",
	})
	f.do("GET", "/work/", "", "", nil)

	views, raw := readViews(t, f.data)
	if len(views) != 3 {
		t.Fatalf("got %d views: %s", len(views), raw)
	}
	if _, err := os.Stat(filepath.Join(f.data, "analytics", "2026-12-09.jsonl")); err != nil {
		t.Errorf("daily file: %v", err)
	}
	hex16 := regexp.MustCompile(`^[0-9a-f]{16}$`)
	want := []pageView{
		{TS: "2026-12-09T14:30:00Z", Path: "/", Lang: "fr", Ref: "www.google.com", Device: "desktop"},
		{TS: "2026-12-09T14:30:00Z", Path: "/en/", Lang: "en", Ref: "", Device: "mobile"}, // same-site referrer dropped
		{TS: "2026-12-09T14:30:00Z", Path: "/work/", Lang: "fr", Ref: "", Device: "desktop"},
	}
	for i, v := range views {
		if !hex16.MatchString(v.Visitor) {
			t.Errorf("visitor %q", v.Visitor)
		}
		want[i].Visitor = v.Visitor
		if v != want[i] {
			t.Errorf("view %d = %+v, want %+v", i, v, want[i])
		}
	}
	if views[0].Visitor != views[2].Visitor || views[0].Visitor == views[1].Visitor {
		t.Errorf("visitors: same IP+UA must match, different UA must differ: %v", views)
	}
	for _, leak := range []string{testIP, "Firefox", "iPhone", "polynux"} {
		if strings.Contains(raw, leak) {
			t.Errorf("analytics file contains %q: %s", leak, raw)
		}
	}
}

func TestAnalyticsSkips(t *testing.T) {
	cases := []struct {
		name   string
		method string
		path   string
		header map[string]string
	}{
		{"asset", "GET", "/_astro/a.js", nil},
		{"image", "GET", "/logo.png", nil},
		{"404", "GET", "/nope", nil},
		{"api", "POST", "/api/contact", nil},
		{"head", "HEAD", "/", nil},
		{"googlebot", "GET", "/", map[string]string{"User-Agent": "Mozilla/5.0 (compatible; Googlebot/2.1)"}},
		{"curl", "GET", "/", map[string]string{"User-Agent": "curl/8.10.1"}},
		{"headless", "GET", "/", map[string]string{"User-Agent": "Mozilla/5.0 HeadlessChrome/140.0"}},
		{"lighthouse", "GET", "/", map[string]string{"User-Agent": "Mozilla/5.0 Chrome-Lighthouse"}},
		{"empty UA", "GET", "/", map[string]string{"User-Agent": ""}},
		{"DNT", "GET", "/", map[string]string{"DNT": "1"}},
		{"GPC", "GET", "/", map[string]string{"Sec-GPC": "1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, nil)
			ct := ""
			if tc.method == "POST" {
				ct = "application/x-www-form-urlencoded"
			}
			f.do(tc.method, tc.path, ct, validValues().Encode(), tc.header)
			if views, raw := readViews(t, f.data); len(views) != 0 {
				t.Errorf("recorded: %s", raw)
			}
		})
	}
}

func TestAnalyticsDailySalt(t *testing.T) {
	f := newFixture(t, nil)
	day := time.Date(2026, 12, 9, 23, 59, 0, 0, time.UTC)
	f.s.analytics.now = func() time.Time { return day }
	f.do("GET", "/", "", "", nil)
	f.do("GET", "/en/", "", "", nil)
	day = day.Add(2 * time.Minute) // past midnight UTC
	f.do("GET", "/", "", "", nil)

	views, raw := readViews(t, f.data)
	if len(views) != 3 {
		t.Fatalf("views: %s", raw)
	}
	if views[0].Visitor != views[1].Visitor {
		t.Error("same IP+UA on the same day must give the same visitor")
	}
	if views[2].Visitor == views[0].Visitor {
		t.Error("a new day (new salt) must give a different visitor")
	}
	if _, err := os.Stat(filepath.Join(f.data, "analytics", "2026-12-10.jsonl")); err != nil {
		t.Errorf("second day file: %v", err)
	}
}

func TestAnalyticsOff(t *testing.T) {
	f := newFixture(t, func(c *config) { c.Analytics = false })
	if res := f.do("GET", "/", "", "", nil); res.Code != 200 {
		t.Fatalf("status %d", res.Code)
	}
	if _, err := os.Stat(filepath.Join(f.data, "analytics")); !os.IsNotExist(err) {
		t.Errorf("analytics dir exists with ANALYTICS=off (err %v)", err)
	}
	if cfg := loadConfig(func(k string) string {
		if k == "ANALYTICS" {
			return "off"
		}
		return ""
	}); cfg.Analytics {
		t.Error("ANALYTICS=off not honoured by loadConfig")
	}
}
