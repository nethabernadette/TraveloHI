package service

import (
	"bytes"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// templatesDir resolves to services/email/templates regardless of cwd at test time.
func templatesDir(t *testing.T) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Join(filepath.Dir(here), "..", "..", "templates")
}

func newServiceForTest(t *testing.T) *emailService {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc, err := NewEmailService(logger, templatesDir(t), SMTPConfig{
		Host: "localhost",
		Port: "1025",
		From: "test@travelohi.local",
	})
	if err != nil {
		t.Fatalf("NewEmailService: %v", err)
	}
	es, ok := svc.(*emailService)
	if !ok {
		t.Fatalf("unexpected service type")
	}
	return es
}

func renderTemplate(t *testing.T, es *emailService, name string, vars any) string {
	t.Helper()
	tpl, ok := es.templates[name]
	if !ok {
		t.Fatalf("template %q not loaded", name)
	}
	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, name+".html", vars); err != nil {
		t.Fatalf("render %q: %v", name, err)
	}
	return buf.String()
}

func TestRegistrationTemplate_RendersFirstName(t *testing.T) {
	es := newServiceForTest(t)
	out := renderTemplate(t, es, "registration", struct {
		FirstName          string
		OTPCode            string
		ExpiresAtFormatted string
	}{"Demo", "123456", "15:04 UTC on Jan 2, 2026"})
	if !strings.Contains(out, "Hi Demo") {
		t.Errorf("expected greeting, got: %s", out)
	}
}

func TestRegistrationTemplate_ShowsOTPCode(t *testing.T) {
	es := newServiceForTest(t)
	out := renderTemplate(t, es, "registration", struct {
		FirstName          string
		OTPCode            string
		ExpiresAtFormatted string
	}{"Demo", "654321", "15:04 UTC on Jan 2, 2026"})
	if !strings.Contains(out, "654321") {
		t.Errorf("expected OTP code in output")
	}
	if !strings.Contains(out, "15:04 UTC on Jan 2, 2026") {
		t.Errorf("expected expiry timestamp in output")
	}
}

func TestPaymentReceiptTemplate_Fields(t *testing.T) {
	es := newServiceForTest(t)
	out := renderTemplate(t, es, "payment-receipt", struct {
		FirstName     string
		OrderID       string
		TotalAmount   string
		Currency      string
		PaymentMethod string
	}{"Demo", "ORDER-123", "199.00", "USD", "HI-Wallet"})
	for _, want := range []string{"Demo", "ORDER-123", "199.00", "USD", "HI-Wallet"} {
		if !strings.Contains(out, want) {
			t.Errorf("payment-receipt output missing %q", want)
		}
	}
}

func TestPasswordResetTemplate_ShowsCodeAndExpiry(t *testing.T) {
	es := newServiceForTest(t)
	out := renderTemplate(t, es, "password-reset", struct {
		FirstName          string
		OTPCode            string
		ExpiresAtFormatted string
	}{"Demo", "123456", "23:59 UTC on May 16, 2026"})
	for _, want := range []string{"Demo", "123456", "23:59 UTC on May 16, 2026"} {
		if !strings.Contains(out, want) {
			t.Errorf("password-reset output missing %q", want)
		}
	}
}

func TestNewsletterTemplate_PassesThroughHTML(t *testing.T) {
	es := newServiceForTest(t)
	out := renderTemplate(t, es, "newsletter", struct{ BodyHTML string }{"<p>Hello <strong>traveler</strong>!</p>"})
	if !strings.Contains(out, "<strong>traveler</strong>") {
		t.Errorf("newsletter body should pass HTML through unescaped via safe func; got: %s", out)
	}
}
