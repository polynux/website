// Command polynux-site serves the polynux.dev static build, the contact form
// API and a cookie-free page-view log. "polynux-site stats" prints the report.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// server carries everything the handlers need. turnstileURL, httpClient and
// sendMail are fields so tests can replace them.
type server struct {
	cfg          config
	log          *slog.Logger
	turnstileURL string
	httpClient   *http.Client
	sendMail     func(msg []byte, from, to string) error
	limiter      *rateLimiter
	analytics    *analytics // nil when ANALYTICS=off
	now          func() time.Time
}

func newServer(cfg config, log *slog.Logger) *server {
	s := &server{
		cfg:          cfg,
		log:          log,
		turnstileURL: turnstileVerifyURL,
		httpClient:   &http.Client{Timeout: 5 * time.Second},
		limiter:      newRateLimiter(5, 10*time.Minute),
		now:          time.Now,
	}
	s.sendMail = func(msg []byte, from, to string) error { return smtpSend(cfg, msg, from, to) }
	if cfg.Analytics {
		s.analytics = newAnalytics(filepath.Join(cfg.DataDir, "analytics"), s.now, log)
	}
	return s
}

// handler is the whole site: security headers and gzip around a two-way
// dispatch (no ServeMux, which would redirect "/../" paths instead of 404ing).
func (s *server) handler() http.Handler {
	return s.securityHeaders(gzipHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/contact" {
			s.handleContact(w, r)
			return
		}
		s.handleStatic(w, r)
	})))
}

// clientIP is the TCP peer, or, behind the reverse proxy (TRUST_PROXY=1), the
// X-Real-IP header it sets from {client_ip}. X-Forwarded-For is never read:
// behind Cloudflare its first hop is whatever the visitor sent.
func (s *server) clientIP(r *http.Request) string {
	if s.cfg.TrustProxy {
		if ip := net.ParseIP(strings.TrimSpace(r.Header.Get("X-Real-IP"))); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "stats" {
		if err := runStats(os.Args[2:], os.Stdout, time.Now()); err != nil {
			fmt.Fprintln(os.Stderr, "stats:", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "usage: polynux-site [stats [-days N] [-data DIR]]")
		os.Exit(2)
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := serve(loadConfig(os.Getenv), log); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func serve(cfg config, log *slog.Logger) error {
	if _, err := os.Stat(filepath.Join(cfg.DistDir, "index.html")); err != nil {
		log.Warn("dist directory has no index.html", "dist_dir", cfg.DistDir, "err", err)
	}
	if cfg.TurnstileSecret == "" {
		log.Warn("TURNSTILE_SECRET is empty: captcha check disabled (dev mode)")
	}
	if cfg.SMTPUser == "" {
		log.Warn("SMTP_USER is empty: contact requests are stored but no mail is sent (dev mode)")
	}
	s := newServer(cfg, log)
	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           s.handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second, // covers Turnstile (5 s) + SMTP (30 s)
		IdleTimeout:       120 * time.Second,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Info("listening", "addr", cfg.ListenAddr, "dist_dir", cfg.DistDir, "data_dir", cfg.DataDir,
		"analytics", cfg.Analytics, "trust_proxy", cfg.TrustProxy)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
