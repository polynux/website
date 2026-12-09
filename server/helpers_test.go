package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const (
	testIP = "203.0.113.7"
	testUA = "Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0"
)

// mailbox records what the server would have sent.
type mailbox struct {
	mu   sync.Mutex
	msgs [][]byte
	err  error
}

func (m *mailbox) send(msg []byte, from, to string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.msgs = append(m.msgs, msg)
	return m.err
}

func (m *mailbox) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.msgs)
}

type fixture struct {
	s    *server
	h    http.Handler
	root string // parent of dist and data; holds secret.txt outside dist
	dist string
	data string
	mail *mailbox
}

// newFixture builds a server over a small fake dist/ with mail captured.
func newFixture(t *testing.T, mutate func(*config)) *fixture {
	t.Helper()
	root := t.TempDir()
	dist := filepath.Join(root, "dist")
	files := map[string]string{
		"index.html":      "<!doctype html><title>Accueil</title>" + strings.Repeat("<p>bonjour</p>", 50),
		"en/index.html":   "<!doctype html><title>Home</title>",
		"work/index.html": "<!doctype html><title>Work</title>",
		"404.html":        "<!doctype html><title>Page introuvable</title>",
		"_astro/a.js":     "console.log('a');" + strings.Repeat("//pad\n", 50),
		"robots.txt":      "User-agent: *\n",
		"logo.png":        "\x89PNG\r\n\x1a\nfake",
		"../secret.txt":   "TOP SECRET",
	}
	for name, body := range files {
		p := filepath.Join(dist, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := loadConfig(func(string) string { return "" })
	cfg.DistDir = dist
	cfg.DataDir = filepath.Join(root, "data")
	cfg.SMTPUser = "site@polynux.dev"
	cfg.MailFrom = "site@polynux.dev"
	if mutate != nil {
		mutate(&cfg)
	}
	s := newServer(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	mb := &mailbox{}
	s.sendMail = mb.send
	return &fixture{s: s, h: s.handler(), root: root, dist: dist, data: cfg.DataDir, mail: mb}
}

// do sends a request through the full handler stack.
func (f *fixture) do(method, target, contentType, body string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.RemoteAddr = testIP + ":51234"
	req.Header.Set("User-Agent", testUA)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	return rec
}

func (f *fixture) contactFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(f.data, "contact", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	return files
}
