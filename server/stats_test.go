package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestStats(t *testing.T) {
	data := t.TempDir()
	dir := filepath.Join(data, "analytics")
	os.MkdirAll(dir, 0o700)
	fixtures := map[string]string{
		// today
		"2026-12-09.jsonl": `{"ts":"2026-12-09T08:00:00Z","path":"/","lang":"fr","ref":"www.google.com","device":"mobile","visitor":"aaaaaaaaaaaaaaaa"}
{"ts":"2026-12-09T08:01:00Z","path":"/en/","lang":"en","ref":"","device":"mobile","visitor":"aaaaaaaaaaaaaaaa"}
{"ts":"2026-12-09T09:00:00Z","path":"/","lang":"fr","ref":"","device":"desktop","visitor":"bbbbbbbbbbbbbbbb"}
not json
`,
		// yesterday: visitor ids are per day, so "aaaa…" counts again
		"2026-12-08.jsonl": `{"ts":"2026-12-08T10:00:00Z","path":"/","lang":"fr","ref":"www.google.com","device":"desktop","visitor":"aaaaaaaaaaaaaaaa"}
{"ts":"2026-12-08T11:00:00Z","path":"/","lang":"fr","ref":"lozere.fr","device":"desktop","visitor":"cccccccccccccccc"}
`,
		// outside a 7-day window
		"2026-11-01.jsonl": `{"ts":"2026-11-01T10:00:00Z","path":"/old/","lang":"fr","ref":"old.example","device":"desktop","visitor":"dddddddddddddddd"}
`,
	}
	for name, body := range fixtures {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2026, 12, 9, 20, 0, 0, 0, time.UTC)

	var out strings.Builder
	if err := runStats([]string{"-days", "7", "-data", data}, &out, now); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, re := range []string{
		`Période\s+2026-12-03 → 2026-12-09 \(7 jours\)`,
		`Pages vues\s+5\n`,
		`Visiteurs uniques\s+4\s`,
		`\n  /\s+4\n  /en/\s+1\n`,
		`\n  www\.google\.com\s+2\n  lozere\.fr\s+1\n`,
		`\n  fr\s+4\s+80 %\n  en\s+1\s+20 %\n`,
		`\n  desktop\s+3\s+60 %\n  mobile\s+2\s+40 %\n`,
	} {
		if !regexp.MustCompile(re).MatchString(got) {
			t.Errorf("output lacks %q:\n%s", re, got)
		}
	}
	if strings.Contains(got, "/old/") || strings.Contains(got, "old.example") {
		t.Errorf("day outside the window counted:\n%s", got)
	}

	out.Reset()
	if err := runStats([]string{"-days", "60", "-data", data}, &out, now); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`Pages vues\s+6\n`).MatchString(out.String()) {
		t.Errorf("60 days:\n%s", out.String())
	}

	out.Reset()
	if err := runStats([]string{"-data", t.TempDir()}, &out, now); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`Pages vues\s+0\n`).MatchString(out.String()) || !strings.Contains(out.String(), "(aucun)") {
		t.Errorf("empty dir:\n%s", out.String())
	}
	if err := runStats([]string{"-days", "0"}, &out, now); err == nil {
		t.Error("-days 0 accepted")
	}
}
