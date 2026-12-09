package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const maxContactBody = 64 << 10

type contactForm struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Site      string `json:"site"`
	Message   string `json:"message"`
	Lang      string `json:"lang"`
	Situation string `json:"situation"`
	Token     string `json:"cf-turnstile-response"`
	Honeypot  string `json:"contact_confirm"` // must stay empty; the name is not an autofill token
}

// contactRecord is what lands in $DATA_DIR/contact/*.json.
type contactRecord struct {
	ReceivedAt string `json:"received_at"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Site       string `json:"site"`
	Message    string `json:"message"`
	Lang       string `json:"lang"`
	Situation  string `json:"situation"`
	IP         string `json:"ip"`
	UserAgent  string `json:"user_agent"`
	MailSent   bool   `json:"mail_sent"`
	MailError  string `json:"mail_error,omitempty"`
}

type apiReply struct {
	OK     bool     `json:"ok"`
	Error  string   `json:"error,omitempty"`
	Fields []string `json:"fields,omitempty"`
}

// handleContact runs, in order: size limit, rate limit, honeypot, validation,
// Turnstile, store on disk, send mail, record the mail outcome, reply.
func (s *server) handleContact(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	wantJSON := strings.Contains(r.Header.Get("Accept"), "application/json")
	lang := "fr"
	reply := func(status int, code string, fields []string) {
		if wantJSON {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			json.NewEncoder(w).Encode(apiReply{OK: status == http.StatusOK, Error: code, Fields: fields})
			return
		}
		// The no-JS page shows the matching message with CSS :target.
		target := "/#contact-ok"
		if status != http.StatusOK {
			target = "/#contact-erreur"
		}
		if lang == "en" {
			target = "/en" + target
		}
		http.Redirect(w, r, target, http.StatusSeeOther)
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxContactBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			reply(http.StatusRequestEntityTooLarge, "too_large", nil)
		} else {
			reply(http.StatusBadRequest, "invalid", nil)
		}
		return
	}
	ip := s.clientIP(r)
	if !s.limiter.allow(ip, s.now()) {
		s.log.Info("contact rate limited", "ip", ip)
		reply(http.StatusTooManyRequests, "rate_limited", nil)
		return
	}
	form, err := parseContact(r.Header.Get("Content-Type"), body)
	if err != nil {
		reply(http.StatusBadRequest, "invalid", nil)
		return
	}
	form.normalise()
	if form.Lang == "en" {
		lang = "en"
	}
	if strings.TrimSpace(form.Honeypot) != "" {
		s.log.Info("contact honeypot filled, dropped", "ip", ip)
		reply(http.StatusOK, "", nil)
		return
	}
	if bad := form.invalidFields(); len(bad) > 0 {
		reply(http.StatusBadRequest, "invalid", bad)
		return
	}
	if s.cfg.TurnstileSecret != "" && !s.verifyTurnstile(r.Context(), form.Token, ip) {
		reply(http.StatusForbidden, "captcha", nil)
		return
	}

	now := s.now()
	rec := contactRecord{
		ReceivedAt: now.UTC().Format(time.RFC3339),
		Name:       form.Name,
		Email:      form.Email,
		Site:       form.Site,
		Message:    form.Message,
		Lang:       form.Lang,
		Situation:  form.Situation,
		IP:         ip,
		UserAgent:  r.UserAgent(),
	}
	file, err := s.storeContact(rec, now)
	if err != nil {
		s.log.Error("contact could not be stored", "err", err)
		reply(http.StatusInternalServerError, "server", nil)
		return
	}
	if s.cfg.SMTPUser == "" {
		rec.MailError = "smtp not configured (dev mode)"
		s.log.Info("contact stored, mail skipped (dev mode)", "file", file)
	} else if err := s.sendMail(buildMail(s.cfg.MailFrom, s.cfg.MailTo, rec, now), s.cfg.MailFrom, s.cfg.MailTo); err != nil {
		rec.MailError = err.Error()
		s.log.Error("contact stored, mail failed", "file", file, "err", err)
	} else {
		rec.MailSent = true
		s.log.Info("contact stored and mailed", "file", file)
	}
	if err := writeJSONAtomic(file, rec); err != nil {
		s.log.Error("contact mail status not recorded", "file", file, "err", err)
	}
	reply(http.StatusOK, "", nil)
}

func parseContact(contentType string, body []byte) (contactForm, error) {
	var f contactForm
	mt, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return f, err
	}
	var values url.Values
	switch mt {
	case "application/json":
		return f, json.Unmarshal(body, &f)
	case "application/x-www-form-urlencoded":
		if values, err = url.ParseQuery(string(body)); err != nil {
			return f, err
		}
	case "multipart/form-data":
		mf, err := multipart.NewReader(bytes.NewReader(body), params["boundary"]).ReadForm(maxContactBody)
		if err != nil {
			return f, err
		}
		defer mf.RemoveAll()
		values = url.Values(mf.Value)
	default:
		return f, errors.New("unsupported content type " + mt)
	}
	f = contactForm{
		Name:      values.Get("name"),
		Email:     values.Get("email"),
		Site:      values.Get("site"),
		Message:   values.Get("message"),
		Lang:      values.Get("lang"),
		Situation: values.Get("situation"),
		Token:     values.Get("cf-turnstile-response"),
		Honeypot:  values.Get("contact_confirm"),
	}
	return f, nil
}

func (f *contactForm) normalise() {
	f.Name = strings.TrimSpace(f.Name)
	f.Email = strings.TrimSpace(f.Email)
	f.Site = strings.TrimSpace(f.Site)
	f.Message = strings.TrimSpace(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(f.Message))
	f.Lang = strings.TrimSpace(f.Lang)
	if f.Lang == "" {
		f.Lang = "fr"
	}
	f.Situation = strings.TrimSpace(f.Situation)
}

// invalidFields returns the names of the fields that break the contract rules.
func (f *contactForm) invalidFields() []string {
	var bad []string
	if n := utf8.RuneCountInString(f.Name); n < 1 || n > 120 || !utf8.ValidString(f.Name) {
		bad = append(bad, "name")
	}
	if !validEmail(f.Email) {
		bad = append(bad, "email")
	}
	if utf8.RuneCountInString(f.Site) > 300 || !utf8.ValidString(f.Site) {
		bad = append(bad, "site")
	}
	if n := utf8.RuneCountInString(f.Message); n < 10 || n > 5000 || !utf8.ValidString(f.Message) {
		bad = append(bad, "message")
	}
	if f.Lang != "fr" && f.Lang != "en" {
		bad = append(bad, "lang")
	}
	if _, ok := situationLabels[f.Situation]; !ok && f.Situation != "" {
		bad = append(bad, "situation")
	}
	return bad
}

// validEmail accepts a bare address (no display name, no CR/LF).
func validEmail(s string) bool {
	if s == "" || len(s) > 254 || strings.ContainsAny(s, "\r\n<>") {
		return false
	}
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Name == "" && addr.Address == s
}

// verifyTurnstile fails closed: any error, timeout or odd answer means no.
func (s *server) verifyTurnstile(ctx context.Context, token, ip string) bool {
	if token == "" {
		return false
	}
	form := url.Values{"secret": {s.cfg.TurnstileSecret}, "response": {token}, "remoteip": {ip}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.turnstileURL, strings.NewReader(form.Encode()))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		s.log.Warn("turnstile verify failed", "err", err)
		return false
	}
	defer resp.Body.Close()
	var out struct {
		Success bool     `json:"success"`
		Codes   []string `json:"error-codes"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil || resp.StatusCode != http.StatusOK {
		s.log.Warn("turnstile verify bad answer", "status", resp.StatusCode, "err", err)
		return false
	}
	if !out.Success {
		s.log.Info("turnstile rejected", "ip", ip, "codes", out.Codes)
	}
	return out.Success
}

// storeContact writes a new record and returns its path.
func (s *server) storeContact(rec contactRecord, now time.Time) (string, error) {
	dir := filepath.Join(s.cfg.DataDir, "contact")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	name := filepath.Join(dir, now.UTC().Format("20060102-150405")+"-"+hex.EncodeToString(b[:])+".json")
	return name, writeJSONAtomic(name, rec)
}

// writeJSONAtomic writes v to name (mode 0600) through a temp file + rename.
func writeJSONAtomic(name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(name), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}

// rateLimiter allows max hits per key within a sliding window.
type rateLimiter struct {
	mu        sync.Mutex
	max       int
	window    time.Duration
	hits      map[string][]time.Time
	lastSweep time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{max: limit, window: window, hits: map[string][]time.Time{}}
}

func (l *rateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.lastSweep) > l.window {
		for k, ts := range l.hits {
			if len(ts) == 0 || now.Sub(ts[len(ts)-1]) >= l.window {
				delete(l.hits, k)
			}
		}
		l.lastSweep = now
	}
	recent := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < l.window {
			recent = append(recent, t)
		}
	}
	if len(recent) >= l.max {
		l.hits[key] = recent
		return false
	}
	l.hits[key] = append(recent, now)
	return true
}
