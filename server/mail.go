package main

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

var situationLabels = map[string]string{
	"casse":     "Site cassé",
	"abandonne": "Site abandonné",
	"nexiste":   "Nouveau site",
	"mission":   "Mission / sous-traitance",
}

var crlf = strings.NewReplacer("\r", " ", "\n", " ")

// buildMail renders the notification as an RFC 5322 message. Every header
// value goes through crlf so visitor input cannot add header lines.
func buildMail(from, to string, rec contactRecord, now time.Time) []byte {
	label := situationLabels[rec.Situation]
	if label == "" {
		label = "Contact"
	}
	name := crlf.Replace(rec.Name)
	var id [8]byte
	if _, err := rand.Read(id[:]); err != nil {
		binary.BigEndian.PutUint64(id[:], uint64(time.Now().UnixNano()))
	}

	var b bytes.Buffer
	header := func(key, value string) {
		b.WriteString(key + ": " + crlf.Replace(value) + "\r\n")
	}
	header("From", (&mail.Address{Name: "polynux.dev", Address: from}).String())
	header("To", (&mail.Address{Address: to}).String())
	header("Reply-To", (&mail.Address{Name: name, Address: crlf.Replace(rec.Email)}).String())
	header("Subject", mime.QEncoding.Encode("utf-8", "[polynux.dev] "+label+" — "+name))
	header("Date", now.Format(time.RFC1123Z))
	header("Message-ID", "<"+hex.EncodeToString(id[:])+"@polynux.dev>")
	header("MIME-Version", "1.0")
	header("Content-Type", "text/plain; charset=utf-8")
	header("Content-Transfer-Encoding", "quoted-printable")
	b.WriteString("\r\n")

	situation := rec.Situation
	if l, ok := situationLabels[situation]; ok {
		situation = l + " (" + situation + ")"
	}
	qp := quotedprintable.NewWriter(&b)
	fmt.Fprintf(qp, "Nom : %s\nE-mail : %s\nSite : %s\nSituation : %s\nLangue : %s\nReçu le : %s\nIP : %s\nNavigateur : %s\n\nMessage :\n%s\n",
		rec.Name, rec.Email, rec.Site, situation, rec.Lang, rec.ReceivedAt, rec.IP, rec.UserAgent, rec.Message)
	qp.Close()
	return b.Bytes()
}

// smtpSend delivers msg over SMTP with mandatory STARTTLS and PLAIN auth.
func smtpSend(cfg config, msg []byte, from, to string) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(cfg.SMTPHost, cfg.SMTPPort), 10*time.Second)
	if err != nil {
		return err
	}
	conn.SetDeadline(time.Now().Add(30 * time.Second))
	c, err := smtp.NewClient(conn, cfg.SMTPHost)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if err := c.Hello("polynux.dev"); err != nil {
		return err
	}
	if ok, _ := c.Extension("STARTTLS"); !ok {
		return errors.New("smtp server does not offer STARTTLS")
	}
	if err := c.StartTLS(&tls.Config{ServerName: cfg.SMTPHost, MinVersion: tls.VersionTLS12}); err != nil {
		return err
	}
	if err := c.Auth(smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)); err != nil {
		return err
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	wc, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write(msg); err != nil {
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return c.Quit()
}
