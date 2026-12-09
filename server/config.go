package main

import (
	"net/url"
	"strings"
)

// config holds the settings read from the environment at start.
type config struct {
	ListenAddr      string
	DistDir         string
	DataDir         string
	TrustProxy      bool
	TurnstileSecret string
	SMTPHost        string
	SMTPPort        string
	SMTPUser        string
	SMTPPass        string
	MailFrom        string
	MailTo          string
	Analytics       bool
	PlausibleOrigin string // normalised to scheme://host, empty if unset or invalid
}

func loadConfig(getenv func(string) string) config {
	get := func(key, def string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return def
	}
	c := config{
		ListenAddr:      get("LISTEN_ADDR", "127.0.0.1:8080"),
		DistDir:         get("DIST_DIR", "./dist"),
		DataDir:         get("DATA_DIR", "./data"),
		TrustProxy:      get("TRUST_PROXY", "") == "1",
		TurnstileSecret: get("TURNSTILE_SECRET", ""),
		SMTPHost:        get("SMTP_HOST", "smtp.protonmail.ch"),
		SMTPPort:        get("SMTP_PORT", "587"),
		SMTPUser:        get("SMTP_USER", ""),
		SMTPPass:        getenv("SMTP_PASS"),
		MailTo:          get("MAIL_TO", "contact@polynux.dev"),
		Analytics:       !strings.EqualFold(get("ANALYTICS", "on"), "off"),
		PlausibleOrigin: originOf(get("PLAUSIBLE_ORIGIN", "")),
	}
	c.MailFrom = get("MAIL_FROM", c.SMTPUser)
	return c
}

// originOf reduces a URL to its scheme://host origin, or returns "" when the
// value is not a plain http(s) URL (it ends up in the CSP header).
func originOf(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		strings.ContainsAny(u.Host, " ;,'\"") {
		return ""
	}
	return u.Scheme + "://" + u.Host
}
