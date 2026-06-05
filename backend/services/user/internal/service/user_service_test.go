package service

import (
	"strings"
	"testing"
)

func TestParseDOB(t *testing.T) {
	got, err := parseDOB("2000-01-15")
	if err != nil || got == nil {
		t.Fatalf("parseDOB error: %v got=%v", err, got)
	}
	if got.Year() != 2000 || int(got.Month()) != 1 || got.Day() != 15 {
		t.Errorf("parsed wrong date: %v", got)
	}

	if _, err := parseDOB("not-a-date"); err == nil {
		t.Errorf("expected error on invalid input")
	}

	if got, err := parseDOB(""); err != nil || got != nil {
		t.Errorf("empty input should return (nil, nil), got (%v, %v)", got, err)
	}
}

func TestStripSpaces(t *testing.T) {
	cases := map[string]string{
		"4111 1111 1111 1111": "4111111111111111",
		"4111-1111-1111-1111": "4111111111111111",
		"4111111111111111":    "4111111111111111",
	}
	for in, want := range cases {
		if got := stripSpaces(in); got != want {
			t.Errorf("stripSpaces(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDetectBrand(t *testing.T) {
	cases := map[string]string{
		"4111111111111111": "VISA",
		"5500000000000004": "MASTERCARD",
		"340000000000009":  "AMEX",
		"371449635398431":  "AMEX",
		"6011000000000004": "DISCOVER",
		"9999999999999999": "UNKNOWN",
	}
	for pan, want := range cases {
		if got := detectBrand(pan); got != want {
			t.Errorf("detectBrand(%q) = %q, want %q", pan, got, want)
		}
	}
}

func TestTokenize_IsDeterministicAndOpaque(t *testing.T) {
	a := tokenize("4111111111111111", "123")
	b := tokenize("4111111111111111", "123")
	if a != b {
		t.Errorf("tokenize should be deterministic for same input")
	}
	if !strings.HasPrefix(a, "psp_tok_") {
		t.Errorf("token should carry the PSP prefix, got %q", a)
	}
	if strings.Contains(a, "4111111111111111") {
		t.Errorf("token must not embed the PAN, got %q", a)
	}

	c := tokenize("4111111111111111", "999")
	if a == c {
		t.Errorf("different CVVs should yield different tokens")
	}
}
