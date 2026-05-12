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

type RecaptchaVerifier struct {
	secret	 	string
	endpoint 	string
	httpClient *http.Client
}

func NewRecaptchaVerifier(secret string) *RecaptchaVerifier {
	return &RecaptchaVerifier{
		secret: secret,
		endpoint: "https://www.google.com/recaptcha/api/siteverify",
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

func (verifier *RecaptchaVerifier) Verify(ctx context.Context, token string) error {
	if verifier.secret == "" {
		return nil
	}

	if token == "" {
		return ErrRecaptchaFailed
	}

	form := url.Values{}
	form.Set("secret", verifier.secret)
	form.Set("response", token)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, verifier.endpoint, strings.NewReader(form.Encode()))

	if err != nil {
		return fmt.Errorf("build recaptcha request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := verifier.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("call recaptcha: %w", err)
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read recaptcha response: %w", err)
	}

	var out struct {
		Success 	bool 	`json:"success"`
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