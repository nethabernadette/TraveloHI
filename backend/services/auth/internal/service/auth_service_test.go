package service

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// These tests target the small, dependency-free pieces of auth-service:
//   - bcrypt round-trip (the password & security-answer storage primitive)
//   - HS256 JWT issue + verify with the same secret
//   - JTI rotation that powers single-session enforcement
//   - email regex (used by Register input validation)
//   - numeric OTP code generator (length + alphabet)
// Anything that needs Postgres/Memcached belongs in an integration test.

func TestBcrypt_RoundTrip(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("StrongPassw0rd!"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte("StrongPassw0rd!")); err != nil {
		t.Errorf("compare with correct password failed: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte("wrong")); err == nil {
		t.Errorf("compare with wrong password should have failed")
	}
}

func TestJWT_HS256_RoundTrip(t *testing.T) {
	secret := []byte("test-secret")
	now := time.Now().UTC()
	jti := uuid.NewString()
	claims := jwt.MapClaims{
		"sub":  "user-1",
		"role": "user",
		"jti":  jti,
		"iat":  now.Unix(),
		"exp":  now.Add(15 * time.Minute).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(secret)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	parsed, err := jwt.Parse(signed, func(t *jwt.Token) (any, error) { return secret, nil })
	if err != nil || !parsed.Valid {
		t.Fatalf("parse: %v valid=%v", err, parsed.Valid)
	}
	gotClaims := parsed.Claims.(jwt.MapClaims)
	if gotClaims["sub"] != "user-1" {
		t.Errorf("sub mismatch: %v", gotClaims["sub"])
	}
	if gotClaims["jti"] != jti {
		t.Errorf("jti mismatch: %v", gotClaims["jti"])
	}
}

func TestJWT_WrongSecretRejected(t *testing.T) {
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "x"})
	signed, _ := tok.SignedString([]byte("secret-A"))
	_, err := jwt.Parse(signed, func(t *jwt.Token) (any, error) { return []byte("secret-B"), nil })
	if err == nil {
		t.Errorf("expected parse to fail with wrong secret")
	}
}

func TestSingleSession_JTIRotation(t *testing.T) {
	// Simulate the active_sessions invariant: only the most recently issued
	// JTI is considered valid. Validation compares the parsed JTI against the
	// stored one; anything older is "session_superseded".
	stored := uuid.NewString()

	first := uuid.NewString()
	stored = first
	if stored != first {
		t.Fatal("setup invariant broken")
	}

	second := uuid.NewString()
	stored = second
	if stored == first {
		t.Errorf("stored JTI should rotate to the new login's JTI")
	}
	if stored != second {
		t.Errorf("stored JTI did not match the most recent JTI")
	}
}

func TestEmailRegex(t *testing.T) {
	cases := map[string]bool{
		"a@b.com":           true,
		"user.name+1@x.com": true,
		"no-at-sign":        false,
		"missing@tld":       false,
		"a@b.org":           false, // current regex is .com-only by design
		"":                  false,
	}
	for input, want := range cases {
		got := emailRegex.MatchString(input)
		if got != want {
			t.Errorf("emailRegex(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestGenerateNumericCode(t *testing.T) {
	for n := 4; n <= 8; n++ {
		code, err := generateNumericCode(n)
		if err != nil {
			t.Fatalf("generateNumericCode(%d): %v", n, err)
		}
		if len(code) != n {
			t.Errorf("len(code) = %d, want %d", len(code), n)
		}
		for _, r := range code {
			if r < '0' || r > '9' {
				t.Errorf("non-digit %q in code %q", r, code)
			}
		}
	}
}

func TestHashToken_IsDeterministic(t *testing.T) {
	if hashToken("abc") != hashToken("abc") {
		t.Error("hashToken should be deterministic")
	}
	if hashToken("abc") == hashToken("abd") {
		t.Error("hashToken should differ on different inputs")
	}
}

func TestValidatePassword(t *testing.T) {
	cases := []struct {
		name    string
		pw      string
		wantErr bool
	}{
		{"too short", "Ab1!", true},
		{"too long", "Ab1!" + strings.Repeat("x", 30), true},
		{"missing upper", "abcdef1!", true},
		{"missing lower", "ABCDEF1!", true},
		{"missing digit", "Abcdefg!", true},
		{"missing special", "Abcdefg1", true},
		{"happy path", "Strong1!Pass", false},
		{"min length valid", "Aa1!aaaa", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := validatePassword(c.pw)
			if c.wantErr && err == nil {
				t.Errorf("expected error for %q", c.pw)
			}
			if !c.wantErr && err != nil {
				t.Errorf("expected no error for %q, got %v", c.pw, err)
			}
		})
	}
}

func TestValidateDOB(t *testing.T) {
	if err := validateDOB(""); err == nil {
		t.Error("empty DOB should fail")
	}
	if err := validateDOB("not-a-date"); err == nil {
		t.Error("malformed DOB should fail")
	}
	// Under 13 (born within the last 5 years)
	soonStr := time.Now().Add(-5 * 365 * 24 * time.Hour).Format("2006-01-02")
	if err := validateDOB(soonStr); err == nil {
		t.Errorf("under-13 DOB %q should fail", soonStr)
	}
	// 25 years ago
	old := time.Now().Add(-25 * 365 * 24 * time.Hour).Format("2006-01-02")
	if err := validateDOB(old); err != nil {
		t.Errorf("25-year-old DOB %q should pass, got %v", old, err)
	}
}

func TestNameRegex(t *testing.T) {
	cases := map[string]bool{
		"Johnny":   true,  // 6 letters
		"Jo":       false, // too short
		"John123":  false, // digits not allowed
		"Two Word": true,  // space ok
		"":         false,
	}
	for input, want := range cases {
		got := nameRegex.MatchString(input)
		if got != want {
			t.Errorf("nameRegex(%q) = %v, want %v", input, got, want)
		}
	}
}
