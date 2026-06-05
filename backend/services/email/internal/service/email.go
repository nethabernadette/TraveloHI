package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"html/template"
	"log/slog"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type EmailService interface {
	Send(ctx context.Context, templateName, toEmail, subject string, vars any) (string, error)
}

// SMTPConfig captures everything needed to dispatch outgoing mail over the
// STARTTLS path Gmail expects on port 587. User + Password must both be set;
// the empty-User path (nil-auth) and implicit-TLS (port 465) variants from
// earlier iterations were removed once Gmail STARTTLS became the only
// supported transport.
type SMTPConfig struct {
	Host     string
	Port     string
	From     string // address shown in the From header (e.g. no-reply@…)
	FromName string // optional display name (e.g. "TraveloHI") — From: "Name" <addr>
	User     string
	Password string
}

type emailService struct {
	templates map[string]*template.Template
	smtp      SMTPConfig
	logger    *slog.Logger
}

func NewEmailService(logger *slog.Logger, templatesDir string, cfg SMTPConfig) (EmailService, error) {
	abs, err := filepath.Abs(templatesDir)
	if err != nil {
		return nil, fmt.Errorf("resolve templates dir: %w", err)
	}

	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, fmt.Errorf("read templates dir %q: %w", abs, err)
	}

	funcs := template.FuncMap{
		"safe": func(s string) template.HTML { return template.HTML(s) },
	}

	tpls := make(map[string]*template.Template)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".html") {
			continue
		}
		path := filepath.Join(abs, e.Name())
		t, err := template.New(e.Name()).Funcs(funcs).ParseFiles(path)
		if err != nil {
			return nil, fmt.Errorf("parse template %s: %w", e.Name(), err)
		}
		key := strings.TrimSuffix(e.Name(), ".html")
		tpls[key] = t
	}

	logger.Info("templates loaded", "dir", abs, "count", len(tpls))

	return &emailService{
		templates: tpls,
		smtp:      cfg,
		logger:    logger,
	}, nil
}

func (s *emailService) Send(ctx context.Context, templateName, toEmail, subject string, vars any) (string, error) {
	tpl, ok := s.templates[templateName]
	if !ok {
		return "", fmt.Errorf("template %q not found", templateName)
	}

	var body bytes.Buffer
	if err := tpl.ExecuteTemplate(&body, templateName+".html", vars); err != nil {
		return "", fmt.Errorf("render template %q: %w", templateName, err)
	}

	id, err := randomHexID()
	if err != nil {
		return "", fmt.Errorf("generate message id: %w", err)
	}

	var msg bytes.Buffer
	fmt.Fprintf(&msg, "From: %s\r\n", s.fromHeader())
	fmt.Fprintf(&msg, "To: %s\r\n", toEmail)
	fmt.Fprintf(&msg, "Subject: %s\r\n", subject)
	fmt.Fprintf(&msg, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	fmt.Fprintf(&msg, "Message-ID: <%s@travelohi.local>\r\n", id)
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.Write(body.Bytes())

	addr := net.JoinHostPort(s.smtp.Host, s.smtp.Port)
	if err := s.sendStartTLS(addr, toEmail, msg.Bytes()); err != nil {
		s.logger.Warn("smtp send failed",
			"template", templateName,
			"to", toEmail,
			"addr", addr,
			"err", err,
		)
		return "", fmt.Errorf("smtp send: %w", err)
	}

	s.logger.Info("email sent",
		"template", templateName,
		"to", toEmail,
		"message_id", id,
	)
	return id, nil
}

// fromHeader builds the value for the message's "From:" header. When a display
// name is configured it renders RFC 5322 form — `"TraveloHI" <no-reply@…>` —
// otherwise just the bare address.
//
// NOTE: most providers (Gmail in particular) will REWRITE this header's address
// to the authenticated account unless `From` is the auth account itself or a
// verified "send mail as" alias. So with a personal Gmail App Password the
// recipient sees the Gmail address regardless of what we put here — the display
// name is the only part reliably honored. To actually send AS no-reply@<domain>,
// authenticate (SMTP_USER) with an account that owns that address/alias.
func (s *emailService) fromHeader() string {
	if s.smtp.FromName != "" {
		return (&mail.Address{Name: s.smtp.FromName, Address: s.smtp.From}).String()
	}
	return s.smtp.From
}

// envelopeSender returns the SMTP envelope MAIL FROM (the return-path). Gmail
// requires this to be the authenticated account, so we use SMTP_USER when set;
// otherwise we fall back to the From address (e.g. for local/dev SMTP).
func (s *emailService) envelopeSender() string {
	if s.smtp.User != "" {
		return s.smtp.User
	}
	return s.smtp.From
}

// sendStartTLS drives the only supported wire path: plaintext dial → c.StartTLS
// → PlainAuth → envelope. Matches Gmail's port-587 expectations. Always Quit()s
// the client so the server sees a clean connection close even on a mid-envelope
// failure.
func (s *emailService) sendStartTLS(addr, toEmail string, payload []byte) error {
	c, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("smtp.Dial: %w", err)
	}
	defer func() { _ = c.Quit() }()

	if err := c.StartTLS(&tls.Config{ServerName: s.smtp.Host}); err != nil {
		return fmt.Errorf("smtp.StartTLS: %w", err)
	}
	if err := c.Auth(smtp.PlainAuth("", s.smtp.User, s.smtp.Password, s.smtp.Host)); err != nil {
		return fmt.Errorf("smtp.Auth: %w", err)
	}
	if err := c.Mail(s.envelopeSender()); err != nil {
		return fmt.Errorf("smtp.Mail: %w", err)
	}
	if err := c.Rcpt(toEmail); err != nil {
		return fmt.Errorf("smtp.Rcpt(%s): %w", toEmail, err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("smtp.Data: %w", err)
	}
	if _, err := w.Write(payload); err != nil {
		return fmt.Errorf("smtp.Write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp.Close: %w", err)
	}
	return nil
}

func randomHexID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
