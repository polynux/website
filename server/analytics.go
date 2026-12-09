package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// pageView is one line of $DATA_DIR/analytics/YYYY-MM-DD.jsonl.
type pageView struct {
	TS      string `json:"ts"`
	Path    string `json:"path"`
	Lang    string `json:"lang"`
	Ref     string `json:"ref"`
	Device  string `json:"device"`
	Visitor string `json:"visitor"`
}

// analytics appends page views. The visitor hash uses a random salt kept in
// memory only and replaced at midnight UTC, so no IP or stable ID is stored.
type analytics struct {
	dir string
	now func() time.Time
	log *slog.Logger

	mu      sync.Mutex
	salt    []byte
	saltDay string
}

func newAnalytics(dir string, now func() time.Time, log *slog.Logger) *analytics {
	return &analytics{dir: dir, now: now, log: log}
}

var botMarkers = []string{"bot", "crawl", "spider", "slurp", "curl", "wget", "python", "headless", "lighthouse"}

func isBot(ua string) bool {
	ua = strings.ToLower(ua)
	if strings.TrimSpace(ua) == "" {
		return true
	}
	for _, m := range botMarkers {
		if strings.Contains(ua, m) {
			return true
		}
	}
	return false
}

func isMobile(ua string) bool {
	ua = strings.ToLower(ua)
	for _, m := range []string{"mobi", "android", "iphone", "ipad"} {
		if strings.Contains(ua, m) {
			return true
		}
	}
	return false
}

// record logs a view of page (canonical path, e.g. "/en/"), unless the
// request comes from a bot or asks not to be tracked. Errors are only
// logged: analytics must never break a page.
func (a *analytics) record(r *http.Request, page, ip string) {
	ua := r.UserAgent()
	if isBot(ua) || r.Header.Get("DNT") == "1" || r.Header.Get("Sec-GPC") == "1" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	// The clock is read under the lock so the day, the salt and the file always agree, even at midnight.
	now := a.now().UTC()
	day := now.Format("2006-01-02")
	v := pageView{
		TS:     now.Format(time.RFC3339),
		Path:   page,
		Lang:   "fr",
		Ref:    refHost(r.Referer(), r.Host),
		Device: "desktop",
	}
	if page == "/en/" || strings.HasPrefix(page, "/en/") {
		v.Lang = "en"
	}
	if isMobile(ua) {
		v.Device = "mobile"
	}

	if a.saltDay != day {
		a.salt = make([]byte, 32)
		if _, err := rand.Read(a.salt); err != nil {
			a.saltDay = ""
			a.log.Error("analytics salt", "err", err)
			return
		}
		a.saltDay = day
	}
	sum := sha256.Sum256([]byte(string(a.salt) + ip + ua))
	v.Visitor = hex.EncodeToString(sum[:])[:16]

	line, _ := json.Marshal(v)
	name := filepath.Join(a.dir, day+".jsonl")
	f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrNotExist) { // first view ever: create the directory once
		if err = os.MkdirAll(a.dir, 0o700); err == nil {
			f, err = os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		}
	}
	if err != nil {
		a.log.Error("analytics open", "err", err)
		return
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		a.log.Error("analytics write", "err", err)
	}
}

// refHost keeps only the referrer's host, and drops it for our own site.
func refHost(referer, host string) string {
	if referer == "" {
		return ""
	}
	u, err := url.Parse(referer)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	own := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		own = h
	}
	ref := strings.ToLower(u.Hostname())
	if strings.EqualFold(ref, own) {
		return ""
	}
	return ref
}
