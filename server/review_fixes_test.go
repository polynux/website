package main

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// A revalidation that ends in 304 must not count as a second page view.
func TestAnalyticsSkipsNotModified(t *testing.T) {
	f := newFixture(t, nil)
	first := f.do("GET", "/", "", "", nil)
	lm := first.Header().Get("Last-Modified")
	if lm == "" {
		t.Fatal("no Last-Modified on the page")
	}
	again := f.do("GET", "/", "", "", map[string]string{"If-Modified-Since": lm})
	if again.Code != http.StatusNotModified {
		t.Fatalf("revalidation status %d, want 304", again.Code)
	}
	if views, raw := readViews(t, f.data); len(views) != 1 {
		t.Fatalf("got %d views, want 1: %s", len(views), raw)
	}
}

// Identity responses carry Vary too, and HEAD never advertises a gzip body.
func TestVaryAndHead(t *testing.T) {
	f := newFixture(t, nil)
	plain := f.do("GET", "/_astro/a.js", "", "", nil)
	if !strings.Contains(plain.Header().Get("Vary"), "Accept-Encoding") {
		t.Errorf("identity response Vary = %q", plain.Header().Get("Vary"))
	}
	head := f.do("HEAD", "/_astro/a.js", "", "", map[string]string{"Accept-Encoding": "gzip"})
	if ce := head.Header().Get("Content-Encoding"); ce != "" {
		t.Errorf("HEAD Content-Encoding = %q, want none", ce)
	}
}

// The redirect language follows the trimmed value, and a lone CR becomes a newline.
func TestContactLangTrimAndLoneCR(t *testing.T) {
	f := newFixture(t, nil)
	v := url.Values{"name": {"Ana"}, "email": {"ana@example.org"}, "message": {"Bonjour\rje voudrais un devis."}, "lang": {" en "}}
	rec := f.do("POST", "/api/contact", "application/x-www-form-urlencoded", v.Encode(), nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/en/#contact-ok" {
		t.Fatalf("got %d %q", rec.Code, rec.Header().Get("Location"))
	}
	files := f.contactFiles(t)
	if len(files) != 1 {
		t.Fatalf("stored %d files", len(files))
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if b := string(raw); strings.Contains(b, `\r`) {
		t.Errorf("stored message keeps a CR: %s", b)
	}
}
