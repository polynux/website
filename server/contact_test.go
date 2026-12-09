package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

var jsonAccept = map[string]string{"Accept": "application/json"}

func validValues() url.Values {
	return url.Values{
		"name":      {"Marie Durand"},
		"email":     {"marie@example.fr"},
		"site":      {"monsite.fr"},
		"message":   {"Mon site ne s'affiche plus depuis hier."},
		"lang":      {"fr"},
		"situation": {"casse"},
	}
}

func jsonBody(v url.Values) string {
	m := map[string]string{}
	for k := range v {
		m[k] = v.Get(k)
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func multipartBody(v url.Values) (string, string) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k := range v {
		mw.WriteField(k, v.Get(k))
	}
	mw.Close()
	return mw.FormDataContentType(), buf.String()
}

func readRecord(t *testing.T, path string) contactRecord {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rec contactRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		t.Fatal(err)
	}
	return rec
}

func decodeReply(t *testing.T, rec *httptest.ResponseRecorder) apiReply {
	t.Helper()
	var r apiReply
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatalf("reply is not JSON: %q", rec.Body.String())
	}
	return r
}

func TestContactValid(t *testing.T) {
	mpType, mpBody := multipartBody(validValues())
	cases := []struct {
		name, contentType, body string
	}{
		{"urlencoded", "application/x-www-form-urlencoded", validValues().Encode()},
		{"json", "application/json", jsonBody(validValues())},
		{"multipart", mpType, mpBody},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, nil)
			res := f.do("POST", "/api/contact", tc.contentType, tc.body, jsonAccept)
			if res.Code != http.StatusOK {
				t.Fatalf("status %d, body %s", res.Code, res.Body)
			}
			if r := decodeReply(t, res); !r.OK {
				t.Fatalf("reply %+v", r)
			}
			files := f.contactFiles(t)
			if len(files) != 1 {
				t.Fatalf("want 1 stored file, got %v", files)
			}
			info, err := os.Stat(files[0])
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != 0o600 {
				t.Errorf("mode %v, want 0600", info.Mode().Perm())
			}
			rec := readRecord(t, files[0])
			want := contactRecord{
				ReceivedAt: rec.ReceivedAt,
				Name:       "Marie Durand",
				Email:      "marie@example.fr",
				Site:       "monsite.fr",
				Message:    "Mon site ne s'affiche plus depuis hier.",
				Lang:       "fr",
				Situation:  "casse",
				IP:         testIP,
				UserAgent:  testUA,
				MailSent:   true,
			}
			if !reflect.DeepEqual(rec, want) {
				t.Errorf("stored %+v\nwant   %+v", rec, want)
			}
			if _, err := time.Parse(time.RFC3339, rec.ReceivedAt); err != nil {
				t.Errorf("received_at %q: %v", rec.ReceivedAt, err)
			}
			if f.mail.count() != 1 {
				t.Errorf("mail sent %d times", f.mail.count())
			}
			if tmp, _ := os.ReadDir(f.data + "/contact"); len(tmp) != 1 {
				t.Errorf("leftover temp files: %v", tmp)
			}
		})
	}
}

func TestContactMailFailure(t *testing.T) {
	f := newFixture(t, nil)
	f.mail.err = errors.New("535 auth failed")
	res := f.do("POST", "/api/contact", "application/x-www-form-urlencoded", validValues().Encode(), jsonAccept)
	if res.Code != http.StatusOK {
		t.Fatalf("status %d", res.Code)
	}
	files := f.contactFiles(t)
	if len(files) != 1 {
		t.Fatalf("files %v", files)
	}
	rec := readRecord(t, files[0])
	if rec.MailSent || rec.MailError != "535 auth failed" {
		t.Errorf("mail_sent %v, mail_error %q", rec.MailSent, rec.MailError)
	}
}

func TestContactDevModeSkipsMail(t *testing.T) {
	f := newFixture(t, func(c *config) { c.SMTPUser = "" })
	res := f.do("POST", "/api/contact", "application/x-www-form-urlencoded", validValues().Encode(), jsonAccept)
	if res.Code != http.StatusOK || f.mail.count() != 0 {
		t.Fatalf("status %d, mails %d", res.Code, f.mail.count())
	}
	if rec := readRecord(t, f.contactFiles(t)[0]); rec.MailSent || rec.MailError == "" {
		t.Errorf("record %+v", rec)
	}
}

func TestContactInvalidFields(t *testing.T) {
	cases := []struct {
		field, value string
		want         []string
	}{
		{"name", "", []string{"name"}},
		{"name", "   ", []string{"name"}},
		{"name", strings.Repeat("é", 121), []string{"name"}},
		{"email", "", []string{"email"}},
		{"email", "pas-une-adresse", []string{"email"}},
		{"email", "Marie <marie@example.fr>", []string{"email"}},
		{"email", "marie@example.fr\r\nBcc: evil@example.com", []string{"email"}},
		{"email", strings.Repeat("a", 250) + "@x.fr", []string{"email"}},
		{"site", strings.Repeat("s", 301), []string{"site"}},
		{"message", "", []string{"message"}},
		{"message", "trop court", nil}, // exactly 10 chars: valid
		{"message", "  court  ", []string{"message"}},
		{"message", strings.Repeat("m", 5001), []string{"message"}},
		{"lang", "de", []string{"lang"}},
		{"situation", "autre", []string{"situation"}},
	}
	for _, tc := range cases {
		t.Run(tc.field+"="+tc.value[:min(len(tc.value), 20)], func(t *testing.T) {
			f := newFixture(t, nil)
			v := validValues()
			v.Set(tc.field, tc.value)
			res := f.do("POST", "/api/contact", "application/x-www-form-urlencoded", v.Encode(), jsonAccept)
			if tc.want == nil {
				if res.Code != http.StatusOK {
					t.Fatalf("status %d, body %s", res.Code, res.Body)
				}
				return
			}
			if res.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400", res.Code)
			}
			r := decodeReply(t, res)
			if r.OK || r.Error != "invalid" || !reflect.DeepEqual(r.Fields, tc.want) {
				t.Errorf("reply %+v, want fields %v", r, tc.want)
			}
			if files := f.contactFiles(t); len(files) != 0 || f.mail.count() != 0 {
				t.Errorf("stored %v, mails %d", files, f.mail.count())
			}
		})
	}

	t.Run("several", func(t *testing.T) {
		f := newFixture(t, nil)
		v := validValues()
		v.Set("email", "x")
		v.Set("message", "")
		r := decodeReply(t, f.do("POST", "/api/contact", "application/x-www-form-urlencoded", v.Encode(), jsonAccept))
		if !reflect.DeepEqual(r.Fields, []string{"email", "message"}) {
			t.Errorf("fields %v", r.Fields)
		}
	})
	t.Run("bad json", func(t *testing.T) {
		f := newFixture(t, nil)
		if res := f.do("POST", "/api/contact", "application/json", "{nope", jsonAccept); res.Code != http.StatusBadRequest {
			t.Errorf("status %d", res.Code)
		}
	})
	t.Run("unsupported content type", func(t *testing.T) {
		f := newFixture(t, nil)
		if res := f.do("POST", "/api/contact", "text/plain", "hello", jsonAccept); res.Code != http.StatusBadRequest {
			t.Errorf("status %d", res.Code)
		}
	})
}

func TestContactHoneypot(t *testing.T) {
	f := newFixture(t, nil)
	v := validValues()
	v.Set("company", "Spam SARL")
	res := f.do("POST", "/api/contact", "application/x-www-form-urlencoded", v.Encode(), jsonAccept)
	if res.Code != http.StatusOK || !decodeReply(t, res).OK {
		t.Fatalf("status %d, body %s", res.Code, res.Body)
	}
	if files := f.contactFiles(t); len(files) != 0 || f.mail.count() != 0 {
		t.Errorf("stored %v, mails %d", files, f.mail.count())
	}
}

func TestContactTooLarge(t *testing.T) {
	f := newFixture(t, nil)
	v := validValues()
	v.Set("message", strings.Repeat("x", 65<<10))
	res := f.do("POST", "/api/contact", "application/x-www-form-urlencoded", v.Encode(), jsonAccept)
	if res.Code != http.StatusRequestEntityTooLarge || decodeReply(t, res).Error != "too_large" {
		t.Fatalf("status %d, body %s", res.Code, res.Body)
	}
	if files := f.contactFiles(t); len(files) != 0 {
		t.Errorf("stored %v", files)
	}
}

func TestContactRateLimit(t *testing.T) {
	f := newFixture(t, nil)
	for i := 1; i <= 6; i++ {
		res := f.do("POST", "/api/contact", "application/x-www-form-urlencoded", validValues().Encode(), jsonAccept)
		want := http.StatusOK
		if i == 6 {
			want = http.StatusTooManyRequests
		}
		if res.Code != want {
			t.Fatalf("request %d: status %d, want %d", i, res.Code, want)
		}
		if i == 6 && decodeReply(t, res).Error != "rate_limited" {
			t.Errorf("body %s", res.Body)
		}
	}
	// Another client is not affected.
	req := httptest.NewRequest("POST", "/api/contact", strings.NewReader(validValues().Encode()))
	req.RemoteAddr = "198.51.100.9:4000"
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res := httptest.NewRecorder()
	f.h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Errorf("other client: status %d", res.Code)
	}
}

func TestRateLimiterWindow(t *testing.T) {
	l := newRateLimiter(2, time.Minute)
	t0 := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	if !l.allow("a", t0) || !l.allow("a", t0.Add(time.Second)) || l.allow("a", t0.Add(2*time.Second)) {
		t.Fatal("first window wrong")
	}
	if !l.allow("a", t0.Add(61*time.Second)) {
		t.Error("hit should expire after the window")
	}
}

func TestContactTurnstile(t *testing.T) {
	answer := func(body string, delay time.Duration) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if delay > 0 {
				time.Sleep(delay)
			}
			r.ParseForm()
			if r.PostForm.Get("secret") != "s3cret" || r.PostForm.Get("response") != "tok" || r.PostForm.Get("remoteip") != testIP {
				body = `{"success":false,"error-codes":["bad-request"]}`
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(body))
		}))
	}
	down := httptest.NewServer(http.NotFoundHandler())
	downURL := down.URL
	down.Close()

	cases := []struct {
		name   string
		secret string
		url    func(t *testing.T) string
		token  string
		status int
	}{
		{"verified", "s3cret", func(t *testing.T) string {
			srv := answer(`{"success":true}`, 0)
			t.Cleanup(srv.Close)
			return srv.URL
		}, "tok", http.StatusOK},
		{"rejected", "s3cret", func(t *testing.T) string {
			srv := answer(`{"success":false}`, 0)
			t.Cleanup(srv.Close)
			return srv.URL
		}, "tok", http.StatusForbidden},
		{"server down", "s3cret", func(t *testing.T) string { return downURL }, "tok", http.StatusForbidden},
		{"timeout", "s3cret", func(t *testing.T) string {
			srv := answer(`{"success":true}`, 500*time.Millisecond)
			t.Cleanup(srv.Close)
			return srv.URL
		}, "tok", http.StatusForbidden},
		{"garbage answer", "s3cret", func(t *testing.T) string {
			srv := answer(`<html>`, 0)
			t.Cleanup(srv.Close)
			return srv.URL
		}, "tok", http.StatusForbidden},
		{"missing token", "s3cret", func(t *testing.T) string {
			srv := answer(`{"success":true}`, 0)
			t.Cleanup(srv.Close)
			return srv.URL
		}, "", http.StatusForbidden},
		{"no secret skips the check", "", func(t *testing.T) string { return downURL }, "", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, func(c *config) { c.TurnstileSecret = tc.secret })
			f.s.turnstileURL = tc.url(t)
			f.s.httpClient = &http.Client{Timeout: 100 * time.Millisecond}
			v := validValues()
			if tc.token != "" {
				v.Set("cf-turnstile-response", tc.token)
			}
			res := f.do("POST", "/api/contact", "application/x-www-form-urlencoded", v.Encode(), jsonAccept)
			if res.Code != tc.status {
				t.Fatalf("status %d, want %d (body %s)", res.Code, tc.status, res.Body)
			}
			files := f.contactFiles(t)
			if tc.status == http.StatusForbidden {
				if decodeReply(t, res).Error != "captcha" || len(files) != 0 || f.mail.count() != 0 {
					t.Errorf("body %s, stored %v, mails %d", res.Body, files, f.mail.count())
				}
				return
			}
			if len(files) != 1 {
				t.Fatalf("stored %v", files)
			}
			if b, _ := os.ReadFile(files[0]); bytes.Contains(b, []byte("tok")) {
				t.Errorf("token stored: %s", b)
			}
		})
	}
}

func TestContactRedirects(t *testing.T) {
	cases := []struct {
		name     string
		lang     string
		message  string
		location string
	}{
		{"fr ok", "fr", "Un message assez long.", "/?contact=ok#contact"},
		{"en ok", "en", "A message long enough.", "/en/?contact=ok#contact"},
		{"fr error", "fr", "court", "/?contact=error#contact"},
		{"en error", "en", "short", "/en/?contact=error#contact"},
		{"no lang", "", "Un message assez long.", "/?contact=ok#contact"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, nil)
			v := validValues()
			v.Set("lang", tc.lang)
			v.Set("message", tc.message)
			res := f.do("POST", "/api/contact", "application/x-www-form-urlencoded", v.Encode(), nil)
			if res.Code != http.StatusSeeOther || res.Header().Get("Location") != tc.location {
				t.Errorf("status %d, location %q, want 303 %q", res.Code, res.Header().Get("Location"), tc.location)
			}
		})
	}
}

func TestContactMethod(t *testing.T) {
	f := newFixture(t, nil)
	for _, m := range []string{"GET", "HEAD", "PUT", "DELETE"} {
		if res := f.do(m, "/api/contact", "", "", jsonAccept); res.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: status %d", m, res.Code)
		}
	}
}

func TestContactHeaderInjection(t *testing.T) {
	f := newFixture(t, nil)
	v := validValues()
	v.Set("name", "Eve\r\nBcc: evil@example.com\r\nSubject: pwned")
	res := f.do("POST", "/api/contact", "application/x-www-form-urlencoded", v.Encode(), jsonAccept)
	if res.Code != http.StatusOK || f.mail.count() != 1 {
		t.Fatalf("status %d, mails %d", res.Code, f.mail.count())
	}
	msg, err := mail.ReadMessage(bytes.NewReader(f.mail.msgs[0]))
	if err != nil {
		t.Fatal(err)
	}
	if len(msg.Header["Bcc"]) != 0 || len(msg.Header["Subject"]) != 1 {
		t.Errorf("injected headers: %v", msg.Header)
	}
	head, _, _ := bytes.Cut(f.mail.msgs[0], []byte("\r\n\r\n"))
	for _, line := range strings.Split(string(head), "\r\n") {
		if strings.ContainsAny(line, "\r\n") || strings.HasPrefix(line, "Bcc") {
			t.Errorf("bad header line %q", line)
		}
	}
	if got := msg.Header.Get("Reply-To"); !strings.Contains(got, "<marie@example.fr>") {
		t.Errorf("Reply-To %q", got)
	}
}

func TestBuildMail(t *testing.T) {
	rec := contactRecord{
		ReceivedAt: "2026-12-09T10:00:00Z", Name: "Élodie Martin", Email: "elodie@example.fr",
		Site: "boutique.fr", Message: "Bonjour,\nma boutique ne vend plus.", Lang: "fr", Situation: "abandonne",
	}
	msg, err := mail.ReadMessage(bytes.NewReader(buildMail("site@polynux.dev", "contact@polynux.dev", rec, time.Now())))
	if err != nil {
		t.Fatal(err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil || subject != "[polynux.dev] Site abandonné — Élodie Martin" {
		t.Errorf("subject %q (%v)", subject, err)
	}
	if msg.Header.Get("To") != "<contact@polynux.dev>" || !strings.Contains(msg.Header.Get("From"), "<site@polynux.dev>") {
		t.Errorf("From %q To %q", msg.Header.Get("From"), msg.Header.Get("To"))
	}
	rec.Situation = ""
	msg, _ = mail.ReadMessage(bytes.NewReader(buildMail("a@b.fr", "c@d.fr", rec, time.Now())))
	if subject, _ := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject")); !strings.HasPrefix(subject, "[polynux.dev] Contact — ") {
		t.Errorf("subject %q", subject)
	}
}
