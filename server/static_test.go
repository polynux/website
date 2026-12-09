package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStaticResolution(t *testing.T) {
	f := newFixture(t, nil)
	cases := []struct {
		path   string
		status int
		body   string
		cache  string
	}{
		{"/", 200, "<title>Accueil</title>", "no-cache"},
		{"/index.html", 200, "<title>Accueil</title>", "no-cache"},
		{"/en", 200, "<title>Home</title>", "no-cache"},
		{"/en/", 200, "<title>Home</title>", "no-cache"},
		{"/work", 200, "<title>Work</title>", "no-cache"},
		{"/work/", 200, "<title>Work</title>", "no-cache"},
		{"/en/index.html", 200, "<title>Home</title>", "no-cache"},
		{"/_astro/a.js", 200, "console.log('a');", "public, max-age=31536000, immutable"},
		{"/robots.txt", 200, "User-agent", "public, max-age=3600"},
		{"/logo.png", 200, "PNG", "public, max-age=3600"},
		{"/nope", 404, "<title>Page introuvable</title>", "no-cache"},
		{"/en/nope/", 404, "<title>Page introuvable</title>", "no-cache"},
		{"/_astro/missing.js", 404, "<title>Page introuvable</title>", "no-cache"},
		{"/api/other", 404, "<title>Page introuvable</title>", "no-cache"},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			res := f.do("GET", tc.path, "", "", nil)
			if res.Code != tc.status {
				t.Fatalf("status %d, want %d", res.Code, tc.status)
			}
			if !strings.Contains(res.Body.String(), tc.body) {
				t.Errorf("body %q does not contain %q", res.Body.String(), tc.body)
			}
			if got := res.Header().Get("Cache-Control"); got != tc.cache {
				t.Errorf("Cache-Control %q, want %q", got, tc.cache)
			}
		})
	}
}

func TestStaticMissing404Page(t *testing.T) {
	f := newFixture(t, nil)
	os.Remove(filepath.Join(f.dist, "404.html"))
	if res := f.do("GET", "/nope", "", "", nil); res.Code != 404 {
		t.Errorf("status %d", res.Code)
	}
}

func TestStaticMethods(t *testing.T) {
	f := newFixture(t, nil)
	if res := f.do("HEAD", "/", "", "", nil); res.Code != 200 || res.Body.Len() != 0 {
		t.Errorf("HEAD: status %d, body %d bytes", res.Code, res.Body.Len())
	}
	if res := f.do("POST", "/", "text/plain", "x", nil); res.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: status %d", res.Code)
	}
}

// Traversal attempts through httptest requests (decoded paths).
func TestStaticTraversal(t *testing.T) {
	f := newFixture(t, nil)
	for _, p := range []string{
		"/../secret.txt",
		"/%2e%2e/secret.txt",
		"/..%2fsecret.txt",
		"/en/../../secret.txt",
		"/%2e%2e%2f%2e%2e%2fsecret.txt",
		"//../secret.txt",
		"/..\\secret.txt",
		"/" + f.root + "/secret.txt",
		"/%00",
	} {
		res := f.do("GET", p, "", "", nil)
		if res.Code != 404 && res.Code != 400 {
			t.Errorf("%s: status %d", p, res.Code)
		}
		if strings.Contains(res.Body.String(), "TOP SECRET") {
			t.Errorf("%s: leaked a file outside DIST_DIR", p)
		}
	}
}

// Traversal attempts with raw request lines, as a client would send them.
func TestStaticTraversalRaw(t *testing.T) {
	f := newFixture(t, nil)
	srv := httptest.NewServer(f.h)
	defer srv.Close()
	for _, target := range []string{"/../secret.txt", "/%2e%2e/secret.txt", "/%2E%2E%2Fsecret.txt", "/./../secret.txt", "/..%5csecret.txt"} {
		conn, err := net.Dial("tcp", srv.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: x\r\nUser-Agent: test\r\nConnection: close\r\n\r\n", target)
		res, err := http.ReadResponse(bufio.NewReader(conn), nil)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		conn.Close()
		if res.StatusCode != 404 && res.StatusCode != 400 {
			t.Errorf("%s: status %d", target, res.StatusCode)
		}
		if strings.Contains(string(body), "TOP SECRET") {
			t.Errorf("%s: leaked a file outside DIST_DIR", target)
		}
	}
}

func TestGzip(t *testing.T) {
	f := newFixture(t, nil)
	cases := []struct {
		path    string
		accept  string
		gzipped bool
	}{
		{"/", "gzip, deflate, br", true},
		{"/_astro/a.js", "gzip", true},
		{"/nope", "gzip", true},
		{"/logo.png", "gzip", false},
		{"/", "", false},
		{"/", "br", false},
		{"/", "gzip;q=0", false},
	}
	for _, tc := range cases {
		t.Run(tc.path+" "+tc.accept, func(t *testing.T) {
			res := f.do("GET", tc.path, "", "", map[string]string{"Accept-Encoding": tc.accept})
			got := res.Header().Get("Content-Encoding") == "gzip"
			if got != tc.gzipped {
				t.Fatalf("gzipped %v, want %v", got, tc.gzipped)
			}
			if !got {
				return
			}
			if res.Header().Get("Content-Length") != "" {
				t.Error("Content-Length kept on a gzipped response")
			}
			zr, err := gzip.NewReader(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			plain, err := io.ReadAll(zr)
			if err != nil {
				t.Fatal(err)
			}
			want := f.do("GET", tc.path, "", "", nil).Body.String()
			if string(plain) != want {
				t.Errorf("decompressed body differs")
			}
		})
	}
	t.Run("range requests are not compressed", func(t *testing.T) {
		res := f.do("GET", "/robots.txt", "", "", map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=0-3"})
		if res.Code != http.StatusPartialContent || res.Header().Get("Content-Encoding") != "" || res.Body.String() != "User" {
			t.Errorf("status %d, encoding %q, body %q", res.Code, res.Header().Get("Content-Encoding"), res.Body)
		}
	})
	t.Run("304 has no gzip body", func(t *testing.T) {
		first := f.do("GET", "/robots.txt", "", "", nil)
		res := f.do("GET", "/robots.txt", "", "", map[string]string{
			"Accept-Encoding": "gzip", "If-Modified-Since": first.Header().Get("Last-Modified"),
		})
		if res.Code != http.StatusNotModified || res.Body.Len() != 0 {
			t.Errorf("status %d, body %d bytes", res.Code, res.Body.Len())
		}
	})
}

func TestSecurityHeaders(t *testing.T) {
	f := newFixture(t, func(c *config) { c.PlausibleOrigin = originOf("https://stats.polynux.dev/js/script.js") })
	for _, req := range []struct{ method, path, ct string }{
		{"GET", "/", ""}, {"GET", "/nope", ""}, {"GET", "/_astro/a.js", ""},
		{"POST", "/api/contact", "application/json"}, {"GET", "/api/contact", ""},
	} {
		res := f.do(req.method, req.path, req.ct, "{}", nil)
		h := res.Header()
		for k, want := range map[string]string{
			"X-Content-Type-Options": "nosniff",
			"Referrer-Policy":        "strict-origin-when-cross-origin",
			"X-Frame-Options":        "DENY",
			"Permissions-Policy":     "camera=(), microphone=(), geolocation=()",
		} {
			if h.Get(k) != want {
				t.Errorf("%s %s: %s = %q", req.method, req.path, k, h.Get(k))
			}
		}
		csp := h.Get("Content-Security-Policy")
		for _, want := range []string{
			"default-src 'self'",
			"script-src 'self' 'unsafe-inline' https://challenges.cloudflare.com https://stats.polynux.dev;",
			"connect-src 'self' https://stats.polynux.dev;",
			"frame-src https://challenges.cloudflare.com;",
		} {
			if !strings.Contains(csp, want) {
				t.Errorf("%s %s: CSP %q lacks %q", req.method, req.path, csp, want)
			}
		}
	}
}

func TestOriginOf(t *testing.T) {
	for in, want := range map[string]string{
		"":                                  "",
		"https://stats.polynux.dev/js/x.js": "https://stats.polynux.dev",
		"http://localhost:8000":             "http://localhost:8000",
		"javascript:alert(1)":               "",
		"stats.polynux.dev":                 "",
		"https://a.fr; script-src *":        "",
	} {
		if got := originOf(in); got != want {
			t.Errorf("originOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestClientIP(t *testing.T) {
	cases := []struct {
		trust  bool
		realIP string
		xff    string
		want   string
	}{
		{false, "198.51.100.1", "", testIP},
		{true, "198.51.100.1", "203.0.113.9, 10.0.0.1", "198.51.100.1"},
		{true, " 2001:db8::1 ", "", "2001:db8::1"},
		// X-Forwarded-For alone is never trusted: its first hop comes from the visitor.
		{true, "", "203.0.113.9, 198.51.100.1", testIP},
		{true, "198.51.100.1, 10.0.0.1", "", testIP},
		{true, "garbage", "", testIP},
	}
	for _, tc := range cases {
		s := &server{cfg: config{TrustProxy: tc.trust}}
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = testIP + ":1234"
		if tc.realIP != "" {
			req.Header.Set("X-Real-IP", tc.realIP)
		}
		if tc.xff != "" {
			req.Header.Set("X-Forwarded-For", tc.xff)
		}
		if got := s.clientIP(req); got != tc.want {
			t.Errorf("trust=%v real=%q xff=%q: %q, want %q", tc.trust, tc.realIP, tc.xff, got, tc.want)
		}
	}
}
