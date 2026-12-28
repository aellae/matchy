// Package mailer writes the emails and delivers them over SMTP.
package mailer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"embed"
	"errors"
	"fmt"
	htmltemplate "html/template"
	"log/slog"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"sync"
	"text/template"
	"time"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
	"matchy/internal/platform/translate"
)

//go:embed templates
var files embed.FS

var (
	htmlMail = htmltemplate.Must(htmltemplate.ParseFS(files, "templates/mail.html"))
	textMail = template.Must(template.ParseFS(files, "templates/mail.txt"))
)

// Options says where to deliver, and what to put in the emails.
type Options struct {
	Host       string
	Port       int
	User, Pass string
	From       mail.Address
	// BaseURL is the public address of the site, for links.
	BaseURL string
	Log     *slog.Logger
}

type message struct {
	to, subject string
	body        []byte
}

// Mailer implements port.Mailer. Emails wait in a queue and are delivered one
// after the other, with a few more attempts when that fails.
type Mailer struct {
	o       Options
	queue   chan message
	retries []time.Duration

	mu     sync.RWMutex
	closed bool
	done   chan struct{}
}

var _ port.Mailer = (*Mailer)(nil)

// New starts a Mailer. Close it to deliver what is still waiting.
func New(o Options) *Mailer {
	m := &Mailer{o: o, queue: make(chan message, 200), done: make(chan struct{}),
		retries: []time.Duration{2 * time.Second, 15 * time.Second}}
	go m.work()
	return m
}

// Close stops accepting emails and waits for the queue until ctx ends.
func (m *Mailer) Close(ctx context.Context) {
	m.mu.Lock()
	if !m.closed {
		m.closed = true
		close(m.queue)
	}
	m.mu.Unlock()
	select {
	case <-m.done:
	case <-ctx.Done():
		m.o.Log.Warn("stopped with emails still waiting", "count", len(m.queue))
	}
}

// Confirm implements port.Mailer.
func (m *Mailer) Confirm(language domain.Language, to domain.Account, token string) {
	m.write(language, to, "Confirm your email address", content{
		Text:   translate.Format(language, "Welcome to Matchy! Confirm that this address is yours, then sign in as %s.", to.Username),
		Button: "Confirm my address", Link: m.o.BaseURL + "/confirm#" + token,
		Note: "The link works for 24 hours. If you didn't join Matchy, ignore this email and nothing happens.",
	})
}

// AlreadyRegistered implements port.Mailer.
func (m *Mailer) AlreadyRegistered(language domain.Language, to domain.Account) {
	m.write(language, to, "You already have an account", content{
		Text:   translate.Format(language, "Someone tried to join Matchy with this address, but it already has an account. Your username is %s.", to.Username),
		Button: "Sign in", Link: m.o.BaseURL + "/sign-in",
		Note: "Forgot your password? You can choose a new one from the sign-in page. If this wasn't you, there is nothing to do.",
	})
}

// ResetPassword implements port.Mailer.
func (m *Mailer) ResetPassword(language domain.Language, to domain.Account, token string) {
	m.write(language, to, "Choose a new password", content{
		Text:   translate.Format(language, "You asked for a new password for %s.", to.Username),
		Button: "Choose a new password", Link: m.o.BaseURL + "/reset#" + token,
		Note: "The link works for one hour, once. If you didn't ask for it, ignore this email: your password stays the same.",
	})
}

// ConfirmNewEmail implements port.Mailer.
func (m *Mailer) ConfirmNewEmail(language domain.Language, to domain.Account, token string) {
	m.write(language, to, "Confirm your new email address", content{
		Text:   translate.Format(language, "Confirm that this address is yours to use it for your Matchy account %s.", to.Username),
		Button: "Use this address", Link: m.o.BaseURL + "/confirm-email#" + token,
		Note: "The link works for 24 hours. Until then, your old address stays in use. If you didn't ask for this, ignore this email.",
	})
}

// EmailChanged implements port.Mailer.
func (m *Mailer) EmailChanged(language domain.Language, to domain.Account) {
	m.write(language, to, "Your email address was changed", content{
		Text:   translate.Format(language, "Your Matchy account %s now uses another email address, and this one no longer works for it.", to.Username),
		Button: "Go to Matchy", Link: m.o.BaseURL + "/profile",
		Note: "If this wasn't you, someone knows your password. Sign in and change your address back.",
	})
}

type content struct {
	Language                                      domain.Language
	Greeting, Text, Button, Link, Note, Otherwise string
}

func (m *Mailer) write(language domain.Language, to domain.Account, subject string, c content) {
	subject = translate.Format(language, subject)
	c.Language = language
	c.Greeting = translate.Format(language, "Hi %s,", to.FirstName)
	c.Button, c.Note = translate.Format(language, c.Button), translate.Format(language, c.Note)
	c.Otherwise = translate.Format(language, "If the button doesn't work, open this address:")
	body, err := compose(m.o.From, to, subject, c)
	if err != nil {
		m.o.Log.Error("writing an email", "subject", subject, "error", err)
		return
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.closed {
		m.o.Log.Error("email dropped: the server is stopping", "subject", subject)
		return
	}
	select {
	case m.queue <- message{to.Email, subject, body}:
	default:
		m.o.Log.Error("email dropped: the queue is full", "subject", subject)
	}
}

func compose(from mail.Address, to domain.Account, subject string, c content) ([]byte, error) {
	var parts bytes.Buffer
	w := multipart.NewWriter(&parts)
	for _, p := range []struct {
		kind    string
		execute func(*quotedprintable.Writer) error
	}{
		{"text/plain", func(q *quotedprintable.Writer) error { return textMail.Execute(q, c) }},
		{"text/html", func(q *quotedprintable.Writer) error { return htmlMail.Execute(q, c) }},
	} {
		part, err := w.CreatePart(textproto.MIMEHeader{
			"Content-Type": {p.kind + "; charset=utf-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if err != nil {
			return nil, err
		}
		q := quotedprintable.NewWriter(part)
		if err := errors.Join(p.execute(q), q.Close()); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	_, domainName, _ := strings.Cut(from.Address, "@")
	var out bytes.Buffer
	for _, h := range [][2]string{
		{"From", from.String()},
		// mail.Address encodes the name, so it can't add headers.
		{"To", (&mail.Address{Name: to.FirstName, Address: to.Email}).String()},
		{"Subject", mime.QEncoding.Encode("utf-8", subject)},
		{"Date", time.Now().Format(time.RFC1123Z)},
		{"Message-ID", "<" + rand.Text() + "@" + domainName + ">"},
		{"Auto-Submitted", "auto-generated"},
		{"MIME-Version", "1.0"},
		{"Content-Type", "multipart/alternative; boundary=" + w.Boundary()},
	} {
		fmt.Fprintf(&out, "%s: %s\r\n", h[0], h[1])
	}
	out.WriteString("\r\n")
	out.Write(parts.Bytes())
	return out.Bytes(), nil
}

func (m *Mailer) work() {
	defer close(m.done)
	for msg := range m.queue {
		err := m.deliver(msg)
		for _, wait := range m.retries {
			if err == nil {
				break
			}
			time.Sleep(wait)
			err = m.deliver(msg)
		}
		if err != nil {
			m.o.Log.Error("email not delivered", "subject", msg.subject, "error", describe(err))
		}
	}
}

// describe leaves out the text of the mail server, which often repeats the
// address of the recipient.
func describe(err error) string {
	var reply *textproto.Error
	if errors.As(err, &reply) {
		return "the mail server answered " + strconv.Itoa(reply.Code)
	}
	return err.Error()
}

func (m *Mailer) deliver(msg message) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(m.o.Host, strconv.Itoa(m.o.Port)), 10*time.Second)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
		return err
	}
	c, err := smtp.NewClient(conn, m.o.Host)
	if err != nil {
		return err
	}
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: m.o.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if m.o.User != "" {
		// PlainAuth refuses to send the password over an open connection.
		if err := c.Auth(smtp.PlainAuth("", m.o.User, m.o.Pass, m.o.Host)); err != nil {
			return err
		}
	}
	if err := errors.Join(c.Mail(m.o.From.Address), c.Rcpt(msg.to)); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg.body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	// The email is accepted. A failing goodbye must not send it twice.
	_ = c.Quit()
	return nil
}
