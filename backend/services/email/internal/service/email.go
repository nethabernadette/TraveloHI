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
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type EmailService interface {
	Send (ctx context.Context, templateName, toEmail, subject string, vars any) (string, error)
}

type SMTPConfig struct {
	Host 	 string
	Port 	 string
	From 	 string
	User 	 string
	Password string
}

type emailService struct {
	templates map[string]*template.Template
	smtp	  SMTPConfig
	logger	  *slog.Logger
}

func NewEmailService(logger *slog.Logger, templatesDir string, config SMTPConfig) (EmailService, error) {
	abs, err := filepath.Abs(templatesDir)
	if err != nil {
		return nil, fmt.Errorf("resolve templates dir: %w", err)
	}

	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, fmt.Errorf("read templates dir %q: %w", abs, err)
	}

	funcs := template.FuncMap{
		"safe": func(s string) template.HTML { return template.HTML(s)},
	}

	templates := make(map[string]*template.Template)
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
		templates[key] = t
	}

	logger.Info("templates loaded", "dir", abs, "count", len(templates))

	return &emailService{
		templates: templates,
		smtp: config,
		logger: logger,
	}, nil
}

func (service *emailService) dispatch(addr, toEmail string, payload []byte) (string, error) {
	if service.smtp.User == "" {
		return "plain", smtp.SendMail(addr, nil, service.smtp.From, []string{toEmail}, payload)
	}

	auth := smtp.PlainAuth("", service.smtp.User, service.smtp.Password, service.smtp.Host)


	c, err := smtp.Dial(addr)
	if err != nil {
		return "starttls", fmt.Errorf("smtp.Dial: %w", err)
	}
	if err := c.StartTLS(&tls.Config{ServerName: service.smtp.Host}); err != nil {
		_ = c.Close()
		return "starttls", fmt.Errorf("smtp.StartTLS: %w", err)
	}
	return "starttls", sendVia(c, auth, service.smtp.From, []string{toEmail}, payload)
}

func sendVia(c *smtp.Client, auth smtp.Auth, from string, to []string, payload []byte) error {
	defer func() { _ = c.Quit() }()
	if err := c.Auth(auth); err != nil {
		return fmt.Errorf("smtp.Auth: %w", err)
	}
	if err := c.Mail(from); err != nil {
		return fmt.Errorf("smtp.Mail: %w", err)
	}
	for _, rcpt := range to {
		if err := c.Rcpt(rcpt); err != nil {
			return fmt.Errorf("smtp.Rcpt(%s): %w", rcpt, err)
		}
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

func (service *emailService) Send(ctx context.Context, templateName, toEmail, subject string, vars any) (string, error) {
	tpl, ok := service.templates[templateName]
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
	fmt.Fprintf(&msg, "From: %s\r\n", service.smtp.From)
	fmt.Fprintf(&msg, "To: %s\r\n", toEmail)
	fmt.Fprintf(&msg, "Subject: %s\r\n", subject)
	fmt.Fprintf(&msg, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	fmt.Fprintf(&msg, "Message-ID: <%s@travelohi.local>\r\n", id)
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.Write(body.Bytes())

	addr := net.JoinHostPort(service.smtp.Host, service.smtp.Port)
	if err := service.sendStartTLS(addr, toEmail, msg.Bytes()); err != nil {
		service.logger.Warn("smtp send failed",
			"template", templateName,
			"to", toEmail,
			"addr", addr,
			"err", err,
		)
		return "", fmt.Errorf("smtp send: %w", err)
	}

	service.logger.Info("email sent",
		"template", templateName,
		"to", toEmail,
		"message_id", id,
	)
	return id, nil
}

func (service *emailService) sendStartTLS(addr, toEmail string, payload []byte) error {
	c, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("smtp.Dial: %w", err)
	}
	defer func() { _ = c.Quit() }()

	if err := c.StartTLS(&tls.Config{ServerName: service.smtp.Host}); err != nil {
		return fmt.Errorf("smtp.StartTLS: %w", err)
	}
	if err := c.Auth(smtp.PlainAuth("", service.smtp.User, service.smtp.Password, service.smtp.Host)); err != nil {
		return fmt.Errorf("smtp.Auth: %w", err)
	}
	if err := c.Mail(service.smtp.From); err != nil {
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