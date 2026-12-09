package main

import (
	"compress/gzip"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
)

// handleStatic serves files from DIST_DIR. Directories (with or without a
// trailing slash) serve their index.html; anything else that is missing gets
// 404.html with status 404. Paths are cleaned and read through os.DirFS, which
// rejects names that are not valid fs paths, so nothing outside DIST_DIR is
// reachable.
func (s *server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dist := os.DirFS(s.cfg.DistDir)
	name, ok := resolve(dist, r.URL.Path)
	if !ok {
		s.notFound(w, dist)
		return
	}
	f, err := dist.Open(name)
	if err != nil {
		s.notFound(w, dist)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	rs, seekable := f.(io.ReadSeeker)
	if err != nil || !seekable {
		s.notFound(w, dist)
		return
	}

	html := strings.HasSuffix(name, ".html")
	switch {
	case strings.HasPrefix(name, "_astro/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case html:
		w.Header().Set("Cache-Control", "no-cache")
	default:
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	sw := &statusWriter{ResponseWriter: w, code: http.StatusOK}
	http.ServeContent(sw, r, name, info.ModTime(), rs)
	// A 200 or a 304 revalidation both mean the page is on screen; ranges and errors are not views.
	if html && r.Method == http.MethodGet && s.analytics != nil && (sw.code == http.StatusOK || sw.code == http.StatusNotModified) {
		s.analytics.record(r, pagePath(name), s.clientIP(r))
	}
}

// statusWriter remembers the status code written through it.
type statusWriter struct {
	http.ResponseWriter
	code int
}

func (s *statusWriter) WriteHeader(code int) {
	s.code = code
	s.ResponseWriter.WriteHeader(code)
}

// resolve maps a URL path to a regular file inside dist.
func resolve(dist fs.FS, urlPath string) (string, bool) {
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if name == "" {
		name = "index.html"
	}
	if !fs.ValidPath(name) || strings.ContainsRune(name, '\\') {
		return "", false
	}
	info, err := fs.Stat(dist, name)
	if err == nil && info.IsDir() {
		name = path.Join(name, "index.html")
		info, err = fs.Stat(dist, name)
	}
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	return name, true
}

// pagePath is the canonical page URL of an HTML file: "en/index.html" -> "/en/".
func pagePath(name string) string {
	return "/" + strings.TrimSuffix(name, "index.html")
}

func (s *server) notFound(w http.ResponseWriter, dist fs.FS) {
	body, err := fs.ReadFile(dist, "404.html")
	if err != nil {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusNotFound)
	w.Write(body)
}

// securityHeaders sets the headers every response carries.
func (s *server) securityHeaders(next http.Handler) http.Handler {
	const turnstile = "https://challenges.cloudflare.com"
	scriptSrc := "'self' 'unsafe-inline' " + turnstile
	connectSrc := "'self'"
	if o := s.cfg.PlausibleOrigin; o != "" {
		scriptSrc += " " + o
		connectSrc += " " + o
	}
	// TODO: drop 'unsafe-inline' once Astro's inline scripts and styles get hashes.
	csp := "default-src 'self'; script-src " + scriptSrc +
		"; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'" +
		"; connect-src " + connectSrc + "; frame-src " + turnstile +
		"; frame-ancestors 'none'; base-uri 'self'; form-action 'self'; object-src 'none'"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", csp)
		next.ServeHTTP(w, r)
	})
}

// gzipHandler compresses text responses for clients that accept gzip.
// Range requests are passed through untouched so byte ranges stay valid.
func gzipHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Every response varies on Accept-Encoding, compressed or not, so shared caches keep them apart.
		w.Header().Add("Vary", "Accept-Encoding")
		if r.Method == http.MethodHead || !acceptsGzip(r.Header.Get("Accept-Encoding")) || r.Header.Get("Range") != "" {
			next.ServeHTTP(w, r)
			return
		}
		gw := &gzipWriter{ResponseWriter: w}
		defer gw.close()
		next.ServeHTTP(gw, r)
	})
}

func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		coding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(coding), "gzip") {
			if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
				q, err := strconv.ParseFloat(v, 64)
				return err == nil && q > 0
			}
			return true
		}
	}
	return false
}

func compressible(contentType string) bool {
	mt, _, _ := mime.ParseMediaType(contentType)
	switch {
	case strings.HasPrefix(mt, "text/"):
		return true
	case mt == "application/javascript", mt == "application/json", mt == "application/xml",
		mt == "application/manifest+json", mt == "image/svg+xml":
		return true
	}
	return false
}

type gzipWriter struct {
	http.ResponseWriter
	decided bool
	enabled bool
	gz      *gzip.Writer
}

func (g *gzipWriter) WriteHeader(code int) {
	if !g.decided {
		g.decided = true
		h := g.Header()
		if code != http.StatusNoContent && code != http.StatusNotModified && code >= 200 &&
			h.Get("Content-Encoding") == "" && compressible(h.Get("Content-Type")) {
			g.enabled = true
			h.Set("Content-Encoding", "gzip")
			h.Del("Content-Length")
		}
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipWriter) Write(b []byte) (int, error) {
	if !g.decided {
		if g.Header().Get("Content-Type") == "" {
			g.Header().Set("Content-Type", http.DetectContentType(b))
		}
		g.WriteHeader(http.StatusOK)
	}
	if !g.enabled {
		return g.ResponseWriter.Write(b)
	}
	if g.gz == nil {
		g.gz = gzip.NewWriter(g.ResponseWriter)
	}
	return g.gz.Write(b)
}

func (g *gzipWriter) close() {
	if g.gz != nil {
		g.gz.Close()
	}
}
