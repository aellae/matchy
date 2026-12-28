package mailer

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"strings"
	"testing"
	"time"

	"matchy/internal/domain"
)

// fakeSMTP accepts emails, after refusing the first few recipients.
func fakeSMTP(t *testing.T, refuse int) (int, <-chan string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	got := make(chan string, 10)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			r := bufio.NewReader(conn)
			say := func(s string) { _, _ = io.WriteString(conn, s+"\r\n") }
			say("220 test")
			for {
				line, err := r.ReadString('\n')
				if err != nil {
					break
				}
				switch command := strings.ToUpper(line); {
				case strings.HasPrefix(command, "RCPT") && refuse > 0:
					refuse--
					say("451 later, " + line)
				case strings.HasPrefix(command, "DATA"):
					say("354 go")
					var body strings.Builder
					for {
						line, err := r.ReadString('\n')
						if err != nil || line == ".\r\n" {
							break
						}
						body.WriteString(line)
					}
					got <- body.String()
					say("250 ok")
				default:
					say("250 ok")
				}
			}
			_ = conn.Close()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port, got
}

func start(t *testing.T, refuse int) (*Mailer, <-chan string, *bytes.Buffer) {
	port, got := fakeSMTP(t, refuse)
	logs := &bytes.Buffer{}
	m := New(Options{Host: "127.0.0.1", Port: port, From: mail.Address{Name: "Matchy", Address: "no-reply@matchy.local"},
		BaseURL: "https://matchy.example", Log: slog.New(slog.NewTextHandler(logs, nil))})
	m.retries = []time.Duration{time.Millisecond}
	return m, got, logs
}

func TestDeliversBothVersions(t *testing.T) {
	m, got, _ := start(t, 1) // One refusal, so this also covers trying again.
	m.Confirm(domain.English, domain.Account{Username: "momo", Email: "momo@example.com", FirstName: "Zoë <b>"}, "TOKEN")
	m.Close(context.Background())
	msg, err := mail.ReadMessage(strings.NewReader(<-got))
	if err != nil {
		t.Fatal(err)
	}
	if to, err := mail.ParseAddress(msg.Header.Get("To")); err != nil || to.Address != "momo@example.com" || to.Name != "Zoë <b>" {
		t.Errorf("To: %v, error %v", to, err)
	}
	_, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	parts := multipart.NewReader(msg.Body, params["boundary"])
	for _, name := range []string{"Zoë <b>", "Zoë &lt;b&gt;"} {
		p, err := parts.NextRawPart()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(quotedprintable.NewReader(p))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), name) || !strings.Contains(string(body), "https://matchy.example/confirm#TOKEN") {
			t.Errorf("unexpected body: %s", body)
		}
	}
}

func TestFailureIsLoggedWithoutTheAddress(t *testing.T) {
	m, _, logs := start(t, 100)
	m.ResetPassword(domain.English, domain.Account{Username: "momo", Email: "momo@example.com"}, "TOKEN")
	m.Close(context.Background())
	if !strings.Contains(logs.String(), "451") {
		t.Errorf("the failure should be logged: %s", logs)
	}
	if strings.Contains(logs.String(), "momo") || strings.Contains(logs.String(), "TOKEN") {
		t.Errorf("private details in the log: %s", logs)
	}
	m.Confirm(domain.English, domain.Account{}, "") // After closing: must not panic.
}

func TestEveryEmailInItalian(t *testing.T) {
	m, got, _ := start(t, 0)
	to := domain.Account{Username: "momo", Email: "momo@example.com", FirstName: "Zoë"}
	m.Confirm(domain.Italian, to, "TOKEN")
	m.AlreadyRegistered(domain.Italian, to)
	m.ResetPassword(domain.Italian, to, "TOKEN")
	m.ConfirmNewEmail(domain.Italian, to, "TOKEN")
	m.EmailChanged(domain.Italian, to)
	m.Close(context.Background())
	for _, subject := range []string{"Conferma il tuo indirizzo email", "Hai già un account", "Scegli una nuova password",
		"Conferma il tuo nuovo indirizzo email", "Il tuo indirizzo email è cambiato"} {
		msg, err := mail.ReadMessage(strings.NewReader(<-got))
		if err != nil {
			t.Fatal(err)
		}
		if title, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject")); err != nil || title != subject {
			t.Errorf("subject %q, error %v, want %q", title, err, subject)
		}
		body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"Ciao Zoë,", `lang="it"`, "Se il pulsante non funziona", "momo"} {
			if !strings.Contains(string(body), part) {
				t.Errorf("%s: %q is missing in %s", subject, part, body)
			}
		}
	}
}
