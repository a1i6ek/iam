// Package mail sends this server's emails. The SMTP settings are read per
// message, so a change on the Mail page applies to the next email. With sending
// off, only the subject is logged.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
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
	"time"

	"github.com/a1i6ek/iam/internal/metrics"
)

type Message struct {
	To      string
	Subject string
	Body    string
}

type Sender interface {
	Send(ctx context.Context, msg Message) error
}

type Encryption string

const (
	StartTLS Encryption = "starttls"
	TLS      Encryption = "tls"
	None     Encryption = "none"
)

type Settings struct {
	Enabled bool

	Host       string
	Port       int
	Encryption Encryption
	Username   string
	Password   string

	FromAddress string
	FromName    string

	// Brand heads every message; none leaves it plain text.
	Brand Brand
}

func (s Settings) Address() string {
	return net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
}

func (s Settings) From() *mail.Address {
	return &mail.Address{Name: s.FromName, Address: s.FromAddress}
}

type Source func(ctx context.Context) (Settings, error)

func New(source Source, log *slog.Logger) Sender {
	return &Mailer{source: source, log: log}
}

type Mailer struct {
	source Source
	log    *slog.Logger
}

func (m *Mailer) Send(ctx context.Context, msg Message) error {
	settings, err := m.source(ctx)
	if err != nil {
		return fmt.Errorf("mail: read the mail settings: %w", err)
	}

	if !settings.Enabled || settings.Host == "" {
		// Only the subject: the body holds a live reset link or sign-in code,
		// and the address is personal data.
		m.log.Info("email not sent: sending is off on the Mail page", "subject", msg.Subject)

		return nil
	}

	err = Deliver(ctx, settings, msg)
	metrics.Mail.WithLabelValues(outcome(err)).Inc()
	return err
}

func outcome(err error) string {
	if err != nil {
		return "failed"
	}
	return "sent"
}

func Deliver(ctx context.Context, settings Settings, msg Message) error {
	from := settings.From()
	if _, err := mail.ParseAddress(from.Address); err != nil {
		return fmt.Errorf("mail: the address messages are sent from: %w", err)
	}

	to, err := mail.ParseAddress(msg.To)
	if err != nil {
		return fmt.Errorf("mail: recipient: %w", err)
	}

	// net/smtp has no context, so the whole exchange runs beside the caller
	// and the context cancels the waiting rather than the sending.
	done := make(chan error, 1)
	go func() {
		body, err := compose(from, to, settings.Brand, msg)
		if err != nil {
			done <- err
			return
		}
		done <- deliver(settings, from, to, body)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

const dialTimeout = 15 * time.Second

const sendTimeout = 60 * time.Second

// deliver connects itself rather than using smtp.SendMail, which cannot speak
// implicit TLS on port 465.
func deliver(settings Settings, from, to *mail.Address, body []byte) error {
	conn, err := dial(settings)
	if err != nil {
		return fmt.Errorf("mail: connect to %s: %w", settings.Address(), err)
	}

	// Every read and write that follows shares one deadline, so no step of the
	// exchange can hang on a server that goes quiet.
	_ = conn.SetDeadline(time.Now().Add(sendTimeout))

	client, err := smtp.NewClient(conn, settings.Host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("mail: %s: %w", settings.Address(), err)
	}
	defer client.Close()

	if settings.Encryption == StartTLS {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return fmt.Errorf("mail: %s does not offer STARTTLS", settings.Address())
		}
		if err := client.StartTLS(&tls.Config{ServerName: settings.Host}); err != nil {
			return fmt.Errorf("mail: STARTTLS: %w", err)
		}
	}

	// No credentials configured means no AUTH at all, which is not the same as
	// an empty password.
	if settings.Username != "" {
		auth := smtp.PlainAuth("", settings.Username, settings.Password, settings.Host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("mail: sign in to %s: %w", settings.Address(), err)
		}
	}

	if err := client.Mail(from.Address); err != nil {
		return fmt.Errorf("mail: from %s: %w", from.Address, err)
	}
	if err := client.Rcpt(to.Address); err != nil {
		return fmt.Errorf("mail: to %s: %w", to.Address, err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("mail: %w", err)
	}
	if _, err := writer.Write(body); err != nil {
		return fmt.Errorf("mail: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("mail: %w", err)
	}

	return client.Quit()
}

func dial(settings Settings) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: dialTimeout}

	if settings.Encryption == TLS {
		return tls.DialWithDialer(dialer, "tcp", settings.Address(), &tls.Config{ServerName: settings.Host})
	}

	return dialer.Dial("tcp", settings.Address())
}

// compose writes the message with the headers a mail client expects. The
// subject is encoded, since it may carry an application's name in any script.
// With a brand it is the text and, beside it, the same as a page headed by the
// brand, for the clients that show one.
func compose(from, to *mail.Address, brand Brand, msg Message) ([]byte, error) {
	var b bytes.Buffer

	headers := [][2]string{
		{"From", from.String()},
		{"To", to.String()},
		{"Subject", mime.QEncoding.Encode("utf-8", msg.Subject)},
		{"Date", time.Now().Format(time.RFC1123Z)},
		{"MIME-Version", "1.0"},
	}
	for _, header := range headers {
		fmt.Fprintf(&b, "%s: %s\r\n", header[0], header[1])
	}

	text := msg.Body
	if brand.empty() {
		fmt.Fprintf(&b, "Content-Type: text/plain; charset=\"utf-8\"\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
		b.WriteString(crlf(text))
		return b.Bytes(), nil
	}

	if brand.Name != "" {
		text = strings.TrimRight(text, "\n") + "\n\n—\n" + brand.Name + "\n"
	}
	html, err := htmlOf(brand, msg)
	if err != nil {
		return nil, fmt.Errorf("mail: lay out the message: %w", err)
	}

	parts := multipart.NewWriter(&b)
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=%q\r\n\r\n", parts.Boundary())

	for _, part := range []struct{ contentType, content string }{
		{"text/plain", text},
		{"text/html", html},
	} {
		w, err := parts.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {part.contentType + `; charset="utf-8"`},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return nil, err
		}
		// Quoted-printable keeps every line of the page within SMTP's limit.
		encoder := quotedprintable.NewWriter(w)
		if _, err := encoder.Write([]byte(crlf(part.content))); err != nil {
			return nil, err
		}
		if err := encoder.Close(); err != nil {
			return nil, err
		}
	}
	if err := parts.Close(); err != nil {
		return nil, err
	}

	return b.Bytes(), nil
}

func crlf(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
}
