package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/travelohi/services/auth/internal/cache"
	"github.com/travelohi/services/auth/internal/domain"
	emailpb "github.com/travelohi/services/auth/internal/pb/email"
	userpb "github.com/travelohi/services/auth/internal/pb/user"
	walletpb "github.com/travelohi/services/auth/internal/pb/wallet"
	"github.com/travelohi/services/auth/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.com$`)
	nameRegex  = regexp.MustCompile(`^[A-Za-z ]{6,}$`)
)

const minRegistrationAge = 13

// validatePassword mirrors the client-side rules so server is a real second
// line of defence: 8–30 chars, upper, lower, digit, special.
func validatePassword(pw string) error {
	if len(pw) < 8 || len(pw) > 30 {
		return ErrWeakPassword
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, r := range pw {
		switch {
		case r >= 'A' && r <= 'Z':
			hasUpper = true
		case r >= 'a' && r <= 'z':
			hasLower = true
		case r >= '0' && r <= '9':
			hasDigit = true
		default:
			hasSpecial = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		return ErrWeakPassword
	}
	return nil
}

func validateDOB(dob string) error {
	if dob == "" {
		return ErrInvalidDOB
	}
	t, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return ErrInvalidDOB
	}
	now := time.Now().UTC()
	age := now.Year() - t.Year()

	if now.YearDay() < t.YearDay() {
		age--
	}

	if age < minRegistrationAge {
		return ErrUnderage
	}
	return nil
}

const (
	OTPPurposePasswordReset = "password_reset"
	OTPPurposeActivation    = "activation"
	OTPPurposeLogin         = "login"

	loginFailLimit     = 5
	loginFailWindow    = 5 * time.Minute
	otpValidity        = 10 * time.Minute
	resetTokenValidity = 15 * time.Minute
)

type RegisterInput struct {
	Email                  string
	Password               string
	FirstName              string
	LastName               string
	DOB                    string
	Gender                 string
	SubscribeNewsletter    bool
	SecurityQuestionID     int32
	SecurityQuestionAnswer string
	RecaptchaToken         string
	AvatarDataURL          string // optional inline avatar (data: URL); forwarded to user-service.
}

type RegisterResult struct {
	UserID string
	Email  string
}

type LoginInput struct {
	Email          string
	Password       string
	RecaptchaToken string
}

type LoginResult struct {
	AccessToken      string
	RefreshToken     string
	UserID           string
	Role             string
	ExpiresAt        int64
	RefreshExpiresAt int64
}

type ValidateResult struct {
	Valid  bool
	UserID string
	Role   string
	JTI    string
	Reason string
}

type OTPResult struct {
	Sent      bool
	ExpiresAt int64
}

type VerifyOTPInput struct {
	Email   string
	Code    string
	Purpose string
}

// LoginWithOTPInput is the payload for passwordless login. RecaptchaToken
// follows the same dev-bypass-on-empty contract as password Login.
type LoginWithOTPInput struct {
	Email          string
	Code           string
	RecaptchaToken string
}

type VerifyOTPResult struct {
	Verified   bool
	ResetToken string
}

type ResetPasswordInput struct {
	Email          string
	ResetToken     string
	SecurityAnswer string
	NewPassword    string
}

type LookupQuestionResult struct {
	Found        bool
	QuestionID   int32
	QuestionText string
}

type AuthService interface {
	Register(ctx context.Context, in RegisterInput) (*RegisterResult, error)
	Login(ctx context.Context, in LoginInput) (*LoginResult, error)
	Logout(ctx context.Context, userID string) error
	ValidateToken(ctx context.Context, accessToken string) *ValidateResult
	RefreshToken(ctx context.Context, refreshToken string) (*LoginResult, error)

	RequestOTP(ctx context.Context, email, purpose string) (*OTPResult, error)
	VerifyOTP(ctx context.Context, in VerifyOTPInput) (*VerifyOTPResult, error)
	LoginWithOTP(ctx context.Context, in LoginWithOTPInput) (*LoginResult, error)

	ListSecurityQuestions(ctx context.Context) ([]domain.SecurityQuestion, error)
	LookupSecurityQuestion(ctx context.Context, email string) (*LookupQuestionResult, error)

	ResetPassword(ctx context.Context, in ResetPasswordInput) error

	// Admin-only
	ListUsers(ctx context.Context, emailContains string, page, pageSize int) ([]domain.User, int64, error)
	BanUser(ctx context.Context, userID, reason string) error
	UnbanUser(ctx context.Context, userID string) error
	SetRole(ctx context.Context, userID, role string) error
}

type authService struct {
	users      repository.UserRepository
	sessions   repository.SessionRepository
	banned     repository.BannedEmailRepository
	otps       repository.OTPRepository
	refresh    repository.RefreshTokenRepository
	questions  repository.SecurityQuestionRepository
	emailCli   emailpb.EmailServiceClient
	userCli    userpb.UserServiceClient
	walletCli  walletpb.WalletServiceClient
	recaptcha  *RecaptchaVerifier
	cache      *cache.Cache
	jwtSecret  []byte
	bcryptCost int
	accessTTL  time.Duration
	refreshTTL time.Duration
	logger     *slog.Logger
}

type Deps struct {
	Users     repository.UserRepository
	Sessions  repository.SessionRepository
	Banned    repository.BannedEmailRepository
	OTPs      repository.OTPRepository
	Refresh   repository.RefreshTokenRepository
	Questions repository.SecurityQuestionRepository
	EmailCli  emailpb.EmailServiceClient
	UserCli   userpb.UserServiceClient
	WalletCli walletpb.WalletServiceClient
	Recaptcha *RecaptchaVerifier
	Cache     *cache.Cache
	Logger    *slog.Logger
}

func NewAuthService(d Deps) AuthService {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-me"
	}
	cost := 12
	if v := os.Getenv("BCRYPT_COST"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= bcrypt.MinCost && n <= bcrypt.MaxCost {
			cost = n
		}
	}
	accessTTL := 15 * time.Minute
	if v := os.Getenv("JWT_ACCESS_TTL"); v != "" {
		if dur, err := time.ParseDuration(v); err == nil {
			accessTTL = dur
		}
	}
	refreshTTL := 168 * time.Hour
	if v := os.Getenv("JWT_REFRESH_TTL"); v != "" {
		if dur, err := time.ParseDuration(v); err == nil {
			refreshTTL = dur
		}
	}
	return &authService{
		users:      d.Users,
		sessions:   d.Sessions,
		banned:     d.Banned,
		otps:       d.OTPs,
		refresh:    d.Refresh,
		questions:  d.Questions,
		emailCli:   d.EmailCli,
		userCli:    d.UserCli,
		walletCli:  d.WalletCli,
		recaptcha:  d.Recaptcha,
		cache:      d.Cache,
		jwtSecret:  []byte(secret),
		bcryptCost: cost,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		logger:     d.Logger,
	}
}

// ---------------------------------------------------------------------------
// Register
// ---------------------------------------------------------------------------

func (s *authService) Register(ctx context.Context, in RegisterInput) (*RegisterResult, error) {
	if s.recaptcha != nil {
		if err := s.recaptcha.Verify(ctx, in.RecaptchaToken); err != nil {
			s.logger.Warn("register recaptcha rejected", "err", err.Error(), "token_len", len(in.RecaptchaToken))
			return nil, ErrRecaptchaFailed
		}
	}
	if !emailRegex.MatchString(in.Email) {
		return nil, ErrInvalidEmail
	}
	if err := validatePassword(in.Password); err != nil {
		return nil, err
	}
	if !nameRegex.MatchString(in.FirstName) || !nameRegex.MatchString(in.LastName) {
		return nil, ErrInvalidName
	}
	if err := validateDOB(in.DOB); err != nil {
		return nil, err
	}
	if in.SecurityQuestionID > 0 {
		if _, err := s.questions.FindByID(ctx, int(in.SecurityQuestionID)); err != nil {
			return nil, ErrInvalidSecQuestion
		}
	}

	if banned, err := s.isBanned(ctx, in.Email); err != nil {
		return nil, err
	} else if banned {
		return nil, ErrEmailBanned
	}

	if existing, err := s.users.FindByEmail(ctx, in.Email); err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	} else if existing != nil {
		return nil, ErrUserAlreadyExists
	}

	pwHash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.bcryptCost)
	if err != nil {
		return nil, err
	}
	var sqAnswerHash string
	if in.SecurityQuestionAnswer != "" {
		h, err := bcrypt.GenerateFromPassword([]byte(in.SecurityQuestionAnswer), s.bcryptCost)
		if err != nil {
			return nil, err
		}
		sqAnswerHash = string(h)
	}

	u := &domain.User{
		Email:                      in.Email,
		PasswordHash:               string(pwHash),
		Role:                       "user",
		IsActivated:                false, // gated by OTP — Login rejects until activated
		SecurityQuestionID:         int(in.SecurityQuestionID),
		SecurityQuestionAnswerHash: sqAnswerHash,
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}

	// best-effort fan-out: an unhealthy peer must not block a successful registration.
	if s.userCli != nil {
		if _, err := s.userCli.CreateProfile(ctx, &userpb.CreateProfileRequest{
			UserId:                 u.ID,
			Email:                  u.Email,
			FirstName:              in.FirstName,
			LastName:               in.LastName,
			Dob:                    in.DOB,
			Gender:                 in.Gender,
			SubscribedToNewsletter: in.SubscribeNewsletter,
			AvatarDataUrl:          in.AvatarDataURL,
		}); err != nil {
			s.logger.Warn("user-service CreateProfile failed", "err", err, "user_id", u.ID)
		}
	}

	// Generate the activation OTP and email it. VerifyOTP(purpose=activation)
	// is what flips u.IsActivated to true. We do this best-effort: if the
	// email fails the user can hit "Resend code" on /activate.
	activationExpiry := time.Now().UTC().Add(otpValidity)
	code, codeErr := generateNumericCode(6)
	if codeErr == nil {
		hash, hErr := bcrypt.GenerateFromPassword([]byte(code), s.bcryptCost)
		if hErr == nil {
			if err := s.otps.Create(ctx, &domain.OTPCode{
				Email:     u.Email,
				Purpose:   OTPPurposeActivation,
				CodeHash:  string(hash),
				ExpiresAt: activationExpiry,
			}); err != nil {
				s.logger.Warn("persist activation OTP failed", "err", err, "user_id", u.ID)
			}
		} else {
			s.logger.Warn("hash activation OTP failed", "err", hErr)
		}
	} else {
		s.logger.Warn("generate activation OTP failed", "err", codeErr)
	}

	if s.emailCli != nil {
		if _, err := s.emailCli.SendRegistrationEmail(ctx, &emailpb.SendRegistrationEmailRequest{
			ToEmail:   u.Email,
			FirstName: in.FirstName,
			OtpCode:   code,
			ExpiresAt: activationExpiry.Unix(),
		}); err != nil {
			s.logger.Warn("email-service SendRegistrationEmail failed", "err", err, "user_id", u.ID)
		}
	}

	// Best-effort: grant the welcome wallet balance. The unique idempotency
	// key on the wallet side makes a retry from another auth instance safe.
	if s.walletCli != nil {
		if _, err := s.walletCli.GrantInitialBalance(ctx, &walletpb.GrantInitialBalanceRequest{
			UserId: u.ID,
		}); err != nil {
			s.logger.Warn("wallet-service GrantInitialBalance failed", "err", err, "user_id", u.ID)
		}
	}

	return &RegisterResult{UserID: u.ID, Email: u.Email}, nil
}

// ---------------------------------------------------------------------------
// Login
// ---------------------------------------------------------------------------

func (s *authService) Login(ctx context.Context, in LoginInput) (*LoginResult, error) {
	if s.recaptcha != nil {
		if err := s.recaptcha.Verify(ctx, in.RecaptchaToken); err != nil {
			s.logger.Warn("login recaptcha rejected", "err", err.Error(), "token_len", len(in.RecaptchaToken), "email", in.Email)
			return nil, ErrRecaptchaFailed
		}
	}

	// Sliding-window rate limit: too many failures within the window blocks the
	// next attempt regardless of credentials. Successful login clears the counter.
	failKey := "login:fail:" + in.Email
	if s.cache != nil {
		if n, ok, _ := s.cache.GetInt(failKey); ok && n >= int64(loginFailLimit) {
			return nil, ErrRateLimited
		}
	}

	// Banned-email gate: if this email is on the banned_emails list, refuse
	// before even looking the user up so leaked credentials can't be used to
	// re-test the password. Register already enforces the same check.
	if banned, err := s.isBanned(ctx, in.Email); err != nil {
		return nil, err
	} else if banned {
		return nil, ErrEmailBanned
	}

	u, err := s.users.FindByEmail(ctx, in.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.recordFailure(failKey)
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if u.IsBanned {
		return nil, ErrUserBanned
	}
	if !u.IsActivated {
		return nil, ErrUserNotActivated
	}
	
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)); err != nil {
		s.recordFailure(failKey)
		return nil, ErrInvalidCredentials
	}

	if s.cache != nil {
		_ = s.cache.Delete(failKey)
	}

	return s.issueTokenPair(ctx, u)
}

func (s *authService) recordFailure(key string) {
	if s.cache == nil {
		return
	}
	if _, err := s.cache.IncrementWithTTL(key, loginFailWindow); err != nil {
		s.logger.Warn("cache increment failed", "key", key, "err", err)
	}
}

// issueTokenPair issues a fresh access + refresh pair and rotates the
// active_sessions row so the previous access token's JTI is invalidated.
func (s *authService) issueTokenPair(ctx context.Context, u *domain.User) (*LoginResult, error) {
	now := time.Now().UTC()
	accessExp := now.Add(s.accessTTL)
	refreshExp := now.Add(s.refreshTTL)
	jti := uuid.NewString()
	claims := jwt.MapClaims{
		"sub":  u.ID,
		"role": u.Role,
		"jti":  jti,
		"iat":  now.Unix(),
		"exp":  accessExp.Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(s.jwtSecret)
	if err != nil {
		return nil, err
	}

	refreshPlain, err := randomToken(32)
	if err != nil {
		return nil, err
	}
	if err := s.refresh.Create(ctx, &domain.RefreshToken{
		UserID:    u.ID,
		TokenHash: hashToken(refreshPlain),
		ExpiresAt: refreshExp,
	}); err != nil {
		return nil, err
	}

	if err := s.sessions.Upsert(ctx, u.ID, jti); err != nil {
		return nil, err
	}

	return &LoginResult{
		AccessToken:      signed,
		RefreshToken:     refreshPlain,
		UserID:           u.ID,
		Role:             u.Role,
		ExpiresAt:        accessExp.Unix(),
		RefreshExpiresAt: refreshExp.Unix(),
	}, nil
}

// ---------------------------------------------------------------------------
// Logout / Validate / Refresh
// ---------------------------------------------------------------------------

func (s *authService) Logout(ctx context.Context, userID string) error {
	if err := s.sessions.Delete(ctx, userID); err != nil {
		return err
	}
	return s.refresh.RevokeAllForUser(ctx, userID)
}

func (s *authService) ValidateToken(ctx context.Context, accessToken string) *ValidateResult {
	parsed, err := jwt.Parse(accessToken, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return s.jwtSecret, nil
	})
	if err != nil || !parsed.Valid {
		return &ValidateResult{Valid: false, Reason: "invalid_or_expired_token"}
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return &ValidateResult{Valid: false, Reason: "invalid_claims"}
	}
	sub, _ := claims["sub"].(string)
	role, _ := claims["role"].(string)
	jti, _ := claims["jti"].(string)
	if sub == "" || jti == "" {
		return &ValidateResult{Valid: false, Reason: "missing_claims"}
	}
	sess, err := s.sessions.Get(ctx, sub)
	if err != nil {
		return &ValidateResult{Valid: false, Reason: "no_active_session"}
	}
	if sess.JTI != jti {
		return &ValidateResult{Valid: false, Reason: "session_superseded"}
	}
	// Defense-in-depth: even a structurally-valid token is rejected if the
	// account is no longer in good standing — not activated, or banned. Normally
	// tokens are only issued post-activation (Login/LoginWithOTP gate on it), so
	// this guards against any token that predates a state change. Protected
	// services call ValidateToken on every request, so this is the single
	// server-side enforcement point that covers them all.
	u, err := s.users.FindByID(ctx, sub)
	if err != nil {
		return &ValidateResult{Valid: false, Reason: "user_not_found"}
	}
	if u.IsBanned {
		return &ValidateResult{Valid: false, Reason: "user_banned"}
	}
	if !u.IsActivated {
		return &ValidateResult{Valid: false, Reason: "user_not_activated"}
	}
	return &ValidateResult{Valid: true, UserID: sub, Role: role, JTI: jti}
}

func (s *authService) RefreshToken(ctx context.Context, refreshTokenPlain string) (*LoginResult, error) {
	if refreshTokenPlain == "" {
		return nil, ErrInvalidToken
	}
	rec, err := s.refresh.FindActiveByHash(ctx, hashToken(refreshTokenPlain))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}
	u, err := s.users.FindByID(ctx, rec.UserID)
	if err != nil {
		return nil, err
	}
	if u.IsBanned {
		return nil, ErrUserBanned
	}
	if err := s.refresh.Revoke(ctx, rec.ID); err != nil {
		return nil, err
	}
	return s.issueTokenPair(ctx, u)
}

// ---------------------------------------------------------------------------
// OTP / Password reset
// ---------------------------------------------------------------------------

func (s *authService) RequestOTP(ctx context.Context, email, purpose string) (*OTPResult, error) {
	if purpose == "" {
		purpose = OTPPurposePasswordReset
	}
	now := time.Now().UTC()
	expires := now.Add(otpValidity)

	// Always return success-ish to avoid email enumeration. Only issue an OTP
	// if the user actually exists.
	u, err := s.users.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	if u == nil {
		return &OTPResult{Sent: false, ExpiresAt: expires.Unix()}, nil
	}

	code, err := generateNumericCode(6)
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(code), s.bcryptCost)
	if err != nil {
		return nil, err
	}
	if err := s.otps.Create(ctx, &domain.OTPCode{
		Email:     u.Email,
		Purpose:   purpose,
		CodeHash:  string(hash),
		ExpiresAt: expires,
	}); err != nil {
		return nil, err
	}

	if s.emailCli != nil {
		switch purpose {
		case OTPPurposeActivation:
			if _, err := s.emailCli.SendRegistrationEmail(ctx, &emailpb.SendRegistrationEmailRequest{
				ToEmail:   u.Email,
				FirstName: "",
				OtpCode:   code,
				ExpiresAt: expires.Unix(),
			}); err != nil {
				s.logger.Warn("send activation email failed", "err", err, "email", u.Email)
			}
		case OTPPurposeLogin:
			// Passwordless sign-in OTP — uses its own template so the inbox
			// copy says "verify your sign-in", not "reset your password".
			if _, err := s.emailCli.SendLoginOtpEmail(ctx, &emailpb.SendLoginOtpEmailRequest{
				ToEmail:   u.Email,
				FirstName: "",
				OtpCode:   code,
				ExpiresAt: expires.Unix(),
			}); err != nil {
				s.logger.Warn("send login otp email failed", "err", err, "email", u.Email)
			}
		default:
			// password reset.
			if _, err := s.emailCli.SendPasswordResetEmail(ctx, &emailpb.SendPasswordResetEmailRequest{
				ToEmail:   u.Email,
				FirstName: "",
				OtpCode:   code,
				ExpiresAt: expires.Unix(),
			}); err != nil {
				s.logger.Warn("send otp email failed", "err", err, "email", u.Email, "purpose", purpose)
			}
		}
	}

	return &OTPResult{Sent: true, ExpiresAt: expires.Unix()}, nil
}

func (s *authService) VerifyOTP(ctx context.Context, in VerifyOTPInput) (*VerifyOTPResult, error) {
	purpose := in.Purpose
	if purpose == "" {
		purpose = OTPPurposePasswordReset
	}
	otp, err := s.otps.FindActive(ctx, in.Email, purpose)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return &VerifyOTPResult{Verified: false}, nil
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(otp.CodeHash), []byte(in.Code)); err != nil {
		return &VerifyOTPResult{Verified: false}, nil
	}
	resetToken := uuid.NewString()
	if err := s.otps.MarkUsedWithToken(ctx, otp.ID, resetToken); err != nil {
		return nil, err
	}

	// Side effect: activation OTPs flip IsActivated on the user and fire a
	// confirmation email. Failures here are best-effort — the OTP is already
	// burned, so retry-on-error would let the user replay the same code.
	if purpose == OTPPurposeActivation {
		u, findErr := s.users.FindByEmail(ctx, in.Email)
		if findErr != nil {
			s.logger.Warn("activation: find user failed", "err", findErr, "email", in.Email)
		} else if !u.IsActivated {
			u.IsActivated = true
			if err := s.users.Update(ctx, u); err != nil {
				s.logger.Warn("activation: persist IsActivated=true failed", "err", err, "user_id", u.ID)
			} else if s.emailCli != nil {
				firstName := ""
				if s.userCli != nil {
					if prof, perr := s.userCli.GetProfile(ctx, &userpb.GetProfileRequest{UserId: u.ID}); perr == nil && prof != nil {
						firstName = prof.GetFirstName()
					}
				}
				if _, mErr := s.emailCli.SendAccountActivatedEmail(ctx, &emailpb.SendAccountActivatedEmailRequest{
					ToEmail:   u.Email,
					FirstName: firstName,
				}); mErr != nil {
					s.logger.Warn("send account-activated email failed", "err", mErr, "user_id", u.ID)
				}
			}
		}
	}

	return &VerifyOTPResult{Verified: true, ResetToken: resetToken}, nil
}

// LoginWithOTP verifies a "login" purpose code and, on success, issues a
// fresh access+refresh pair through the same issueTokenPair path that
// password Login uses. Failures consume the per-email login-fail counter
// just like password Login so brute-force attempts share the same budget.
func (s *authService) LoginWithOTP(ctx context.Context, in LoginWithOTPInput) (*LoginResult, error) {
	if s.recaptcha != nil {
		if err := s.recaptcha.Verify(ctx, in.RecaptchaToken); err != nil {
			return nil, ErrRecaptchaFailed
		}
	}
	failKey := "login:fail:" + in.Email
	if s.cache != nil {
		if n, ok, _ := s.cache.GetInt(failKey); ok && n >= int64(loginFailLimit) {
			return nil, ErrRateLimited
		}
	}

	// Banned-email gate: same as Login. Reject before user lookup.
	if banned, err := s.isBanned(ctx, in.Email); err != nil {
		return nil, err
	} else if banned {
		return nil, ErrEmailBanned
	}

	u, err := s.users.FindByEmail(ctx, in.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.recordFailure(failKey)
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if u.IsBanned {
		return nil, ErrUserBanned
	}
	if !u.IsActivated {
		return nil, ErrUserNotActivated
	}

	otp, err := s.otps.FindActive(ctx, u.Email, OTPPurposeLogin)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.recordFailure(failKey)
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(otp.CodeHash), []byte(in.Code)); err != nil {
		s.recordFailure(failKey)
		return nil, ErrInvalidCredentials
	}

	// Burn the OTP so the same code can't be replayed for another session.
	if err := s.otps.MarkUsedWithToken(ctx, otp.ID, uuid.NewString()); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.Delete(failKey)
	}
	return s.issueTokenPair(ctx, u)
}

func (s *authService) ResetPassword(ctx context.Context, in ResetPasswordInput) error {
	if err := validatePassword(in.NewPassword); err != nil {
		return err
	}
	otp, err := s.otps.FindByResetToken(ctx, in.Email, OTPPurposePasswordReset, in.ResetToken)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrInvalidResetToken
		}
		return err
	}
	// resetToken only valid for resetTokenValidity after the underlying OTP issue.
	if time.Since(otp.CreatedAt) > resetTokenValidity+otpValidity {
		return ErrInvalidResetToken
	}

	u, err := s.users.FindByEmail(ctx, in.Email)
	if err != nil {
		return err
	}
	if u.SecurityQuestionAnswerHash == "" {
		return ErrInvalidSecAnswer
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.SecurityQuestionAnswerHash), []byte(in.SecurityAnswer)); err != nil {
		return ErrInvalidSecAnswer
	}

	// Reject reuse of the current password. bcrypt.CompareHashAndPassword returns
	// nil when the supplied plaintext hashes to the stored hash.
	if u.PasswordHash != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.NewPassword)); err == nil {
			return ErrSamePassword
		}
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), s.bcryptCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(newHash)
	if err := s.usersUpdate(ctx, u); err != nil {
		return err
	}
	if err := s.otps.MarkConsumed(ctx, otp.ID); err != nil {
		s.logger.Warn("mark otp consumed failed", "err", err)
	}
	if err := s.refresh.RevokeAllForUser(ctx, u.ID); err != nil {
		s.logger.Warn("revoke refresh tokens failed", "err", err)
	}
	if err := s.sessions.Delete(ctx, u.ID); err != nil {
		s.logger.Warn("delete session failed", "err", err)
	}
	return nil
}

// usersUpdate wraps GORM Save via the repo to keep the user repo small.
func (s *authService) usersUpdate(ctx context.Context, u *domain.User) error {
	return s.users.Update(ctx, u)
}

// ---------------------------------------------------------------------------
// Security questions
// ---------------------------------------------------------------------------

func (s *authService) ListSecurityQuestions(ctx context.Context) ([]domain.SecurityQuestion, error) {
	return s.questions.List(ctx)
}

// ---------------------------------------------------------------------------
// Admin
// ---------------------------------------------------------------------------

func (s *authService) ListUsers(ctx context.Context, emailContains string, page, pageSize int) ([]domain.User, int64, error) {
	return s.users.List(ctx, emailContains, page, pageSize)
}

func (s *authService) BanUser(ctx context.Context, userID, reason string) error {
	if userID == "" {
		return ErrUserNotFound
	}
	if err := s.users.SetBanned(ctx, userID, true); err != nil {
		return err
	}
	// Force-logout the banned user and revoke any active refresh tokens. The
	// caller's role check has already gated the action.
	_ = s.sessions.Delete(ctx, userID)
	_ = s.refresh.RevokeAllForUser(ctx, userID)
	s.logger.Info("user banned", "user_id", userID, "reason", reason)
	return nil
}

func (s *authService) UnbanUser(ctx context.Context, userID string) error {
	if userID == "" {
		return ErrUserNotFound
	}
	return s.users.SetBanned(ctx, userID, false)
}

func (s *authService) SetRole(ctx context.Context, userID, role string) error {
	if userID == "" || role == "" {
		return ErrUserNotFound
	}
	return s.users.SetRole(ctx, userID, role)
}

func (s *authService) LookupSecurityQuestion(ctx context.Context, email string) (*LookupQuestionResult, error) {
	u, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return &LookupQuestionResult{Found: false}, nil
		}
		return nil, err
	}
	if u.SecurityQuestionID == 0 {
		return &LookupQuestionResult{Found: false}, nil
	}
	q, err := s.questions.FindByID(ctx, u.SecurityQuestionID)
	if err != nil {
		return nil, err
	}
	return &LookupQuestionResult{Found: true, QuestionID: int32(q.ID), QuestionText: q.Text}, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func (s *authService) isBanned(ctx context.Context, email string) (bool, error) {
	if s.cache != nil {
		if raw, ok, _ := s.cache.Get("banned:" + email); ok {
			return string(raw) == "1", nil
		}
	}
	banned, err := s.banned.IsBanned(ctx, email)
	if err != nil {
		return false, err
	}
	if s.cache != nil {
		val := []byte("0")
		if banned {
			val = []byte("1")
		}
		_ = s.cache.Set("banned:"+email, val, 5*time.Minute)
	}
	return banned, nil
}

func generateNumericCode(digits int) (string, error) {
	max := big.NewInt(10)
	out := make([]byte, digits)
	for i := 0; i < digits; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = byte('0' + n.Int64())
	}
	return string(out), nil
}

func randomToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

