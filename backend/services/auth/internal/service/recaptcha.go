package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RecaptchaVerifier verifies tokens against Google's siteverify endpoint.
// When secret is empty (dev/test, no RECAPTCHA_SECRET_KEY env set), Verify
// is a permissive no-op so backend flows remain runnable without a real
// reCAPTCHA frontend. Once a secret is configured the verifier is fully
// strict — empty tokens are rejected (otherwise a client could bypass the
// challenge by simply omitting the token).
//
// The bypass flag overrides both checks: when true, Verify is a no-op
// regardless of secret/token. Use it in local dev when the site key is
// configured (so the widget renders) but you don't want every request to
// hit Google's siteverify.
type RecaptchaVerifier struct {
	secret     string
	bypass     bool
	endpoint   string
	httpClient *http.Client
}

func NewRecaptchaVerifier(secret string) *RecaptchaVerifier {
	return &RecaptchaVerifier{
		secret:     secret,
		endpoint:   "https://www.google.com/recaptcha/api/siteverify",
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

// NewRecaptchaVerifierWithBypass mirrors NewRecaptchaVerifier but lets the
// caller force the dev bypass regardless of whether a secret is set. Wire it
// from RECAPTCHA_BYPASS=true in the auth-service entrypoint.
func NewRecaptchaVerifierWithBypass(secret string, bypass bool) *RecaptchaVerifier {
	v := NewRecaptchaVerifier(secret)
	v.bypass = bypass
	return v
}

// Verify returns nil on success.
//   - bypass == true                                → dev bypass, returns nil
//   - secret == "" (env not configured)            → dev bypass, returns nil
//   - secret set, token == ""                      → rejects with ErrRecaptchaFailed
//   - secret set, token rejected by Google         → wraps ErrRecaptchaFailed + error codes
func (v *RecaptchaVerifier) Verify(ctx context.Context, token string) error {
	if v.bypass || v.secret == "" {
		return nil
	}
	if token == "" {
		return ErrRecaptchaFailed
	}
	form := url.Values{}
	form.Set("secret", v.secret)
	form.Set("response", token)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("build recaptcha request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("call recaptcha: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var out struct {
		Success    bool     `json:"success"`
		ErrorCodes []string `json:"error-codes"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return fmt.Errorf("decode recaptcha response: %w", err)
	}
	if !out.Success {
		return fmt.Errorf("%w: %v", ErrRecaptchaFailed, out.ErrorCodes)
	}
	return nil
}
