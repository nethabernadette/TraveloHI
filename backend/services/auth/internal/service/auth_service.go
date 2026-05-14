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

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
	"github.com/travelohi/backend/services/auth/internal/domain"
	emailpb "github.com/travelohi/backend/services/auth/internal/pb/email"
	userpb "github.com/travelohi/backend/services/auth/internal/pb/user"
	"github.com/travelohi/backend/services/auth/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

const minAge = 13

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.com$`)
	nameRegex  = regexp.MustCompile(`^[A-Za-z ]{6,}$`)
)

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

	birthdayThisYear := time.Date(
		now.Year(),
		t.Month(),
		t.Day(),
		0, 0, 0, 0,
		time.UTC,
	)

	if now.Before(birthdayThisYear) {
		age--
	}

	if age < minAge {
		return ErrUnderage
	}

	return nil
}

func validatePassword(pw string) error {
	if len(pw) < 8 || len(pw) > 30 {
		return ErrWeakPassword
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, char := range pw {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= '0' && char <= '9':
			hasDigit = true
		case (char >= '!' && char <= '/') || (char >= ':' && char <= '@') || (char >= '[' && char <= '`') || (char >= '{' && char <= '~'):
			hasSpecial = true
		}
	}

	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		return ErrWeakPassword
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
	AvatarDataURL          string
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
	Register(ctx context.Context, input RegisterInput) (*RegisterResult, error)
	Login(ctx context.Context, input LoginInput) (*LoginResult, error)
	Logout(ctx context.Context, userID string) error
	ValidateToken(ctx context.Context, accessToken string) *ValidateResult
	RefreshToken(ctx context.Context, refreshToken string) (*LoginResult, error)

	RequestOTP(ctx context.Context, email, purpose string) (*OTPResult, error)
	VerifyOTP(ctx context.Context, input VerifyOTPInput) (*VerifyOTPResult, error)
	LoginWithOTP(ctx context.Context, input LoginWithOTPInput) (*LoginResult, error)

	ListSecurityQuestions(ctx context.Context) ([]domain.SecurityQuestion, error)
	LookupSecurityQuestion(ctx context.Context, email string) (*LookupQuestionResult, error)

	ResetPassword(ctx context.Context, input ResetPasswordInput) error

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
	recaptcha  *RecaptchaVerifier
	jwtSecret  []byte
	bcryptCost int
	accessTTL  time.Duration
	refreshTTL time.Duration
	logger     *slog.Logger
}

// RefreshToken implements [AuthService].
func (service *authService) RefreshToken(ctx context.Context, refreshToken string) (*LoginResult, error) {
	panic("unimplemented")
}

type Dependencies struct {
	Users     repository.UserRepository
	Sessions  repository.SessionRepository
	Banned    repository.BannedEmailRepository
	OTPs      repository.OTPRepository
	Refresh   repository.RefreshTokenRepository
	Questions repository.SecurityQuestionRepository
	EmailCli  emailpb.EmailServiceClient
	Recaptcha *RecaptchaVerifier
	Logger    *slog.Logger
}

func NewAuthService(deps Dependencies) AuthService {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "JWT_SECRET"
	}

	cost := 12
	if env := os.Getenv("BCRYPT_COST"); env != "" {
		if n, err := strconv.Atoi(env); err == nil && n > bcrypt.MinCost && n <= bcrypt.MaxCost {
			cost = n
		}
	}

	accessTTL := 15 * time.Minute
	if env := os.Getenv("JWT_ACCESS_TTL"); v != "" {
		if dur, err := time.ParseDuration(env); err == nil {
			accessTTL = dur
		}
	}

	refreshTTL := 168 * time.Hour
	if env := os.Getenv("JWT_REFRESH_TTL"); env != "" {
		if dur, err := time.ParseDuration(env); err == nil {
			refreshTTL = dur
		}
	}

	return &authService{
		users:      deps.Users,
		sessions:   deps.Sessions,
		banned:     deps.Banned,
		otps:       deps.OTPs,
		refresh:    deps.Refresh,
		questions:  deps.Questions,
		emailCli: 	deps.EmailCli,
		recaptcha:  deps.Recaptcha,
		jwtSecret:  []byte(secret),
		bcryptCost: cost,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		logger:     deps.Logger,
	}
}

func (service *authService) Register(ctx context.Context, input RegisterInput) (*RegisterResult, error) {
	if service.recaptcha != nil {
		if err := service.recaptcha.Verify(ctx, input.RecaptchaToken); err != nil {
			service.logger.Warn("register recaptcha rejected", "err", err.Error(), "token_len", len(input.RecaptchaToken))
			return nil, ErrRecaptchaFailed
		}
	}

	if !emailRegex.MatchString(input.Email) {
		return nil, ErrInvalidEmail
	}

	if err := validatePassword(input.Password); err != nil {
		return nil, ErrInvalidEmail
	}

	if !nameRegex.MatchString(input.FirstName) || !nameRegex.MatchString(input.LastName) {
		return nil, ErrInvalidName
	}

	if err := validateDOB(input.DOB); err != nil {
		return nil, err
	}

	if input.SecurityQuestionID > 0 {
		if _, err := service.questions.FindByID(ctx, int(input.SecurityQuestionID)); err != nil {
			return nil, ErrInvalidSecQuestion
		}
	}

	if banned, err := service.isBanned(ctx, input.Email); err != nil {
		return nil, err
	} else if banned {
		return nil, ErrEmailBanned
	}

	if existing, err := service.users.FindByEmail(ctx, input.Email); err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	} else if existing != nil {
		return nil, ErrUserAlreadyExists
	}

	pwHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), service.bcryptCost)
	if err != nil {
		return nil, err
	}

	var secQuesAnswerHash string
	if input.SecurityQuestionAnswer != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte((input.SecurityQuestionAnswer)), service.bcryptCost)
		if err != nil {
			return nil, err
		}
		secQuesAnswerHash = string(hash)
	}

	user := &domain.User{
		Email:                      input.Email,
		PasswordHash:               string(pwHash),
		Role:                       "user",
		IsActivated:                false,
		SecurityQuestionID:         int(input.SecurityQuestionID),
		SecurityQuestionAnswerHash: secQuesAnswerHash,
	}

	if err := service.users.Create(ctx, user); err != nil {
		return nil, err
	}

	if service.userCli != nil {
		if _, err := service.userCli.CreateProfile(ctx, &userpb.CreateProfileRequest{
			UserId:                 user.ID,
			Email:                  user.Email,
			FirstName:              input.FirstName,
			LastName:               input.LastName,
			Dob:                    input.DOB,
			Gender:                 input.Gender,
			SubscribedToNewsletter: input.SubscribeNewsletter,
			AvatarDataUrl:          input.AvatarDataURL,
		}); err != nil {
			service.logger.Warn("user-service CreateProfile failed", "err", err, "user_id", user.ID)
		}
	}

	activationExpiry := time.Now().UTC().Add(otpValidity)
	code, codeErr := generateNumericCode(6)
	if codeErr == nil {
		hash, hashErr := bcrypt.GenerateFromPassword([]byte(code), service.bcryptCost)
		if hashErr == nil {
			if err := service.otps.Create(ctx, &domain.OTPCode{
				Email:     user.Email,
				Purpose:   OTPPurposeActivation,
				CodeHash:  string(hash),
				ExpiresAt: activationExpiry,
			}); err != nil {
				service.logger.Warn("persist activation OTP failed", "err", err, "user_id", user.ID)
			}
		} else {
			service.logger.Warn("hash activation OTP failed", "err", hashErr)
		}
	} else {
		service.logger.Warn("generate activation OTP failed", "err", codeErr)
	}

	if service.emailCli != nil {
		if _, err := service.emailCli.SendRegistrationEmail(ctx, &emailpb.SendRegistrationEmailRequest{
			ToEmail: user.Email,
			FirstName: input.FirstName,
			OtpCode: code,
			ExpiresAt: activationExpiry.Unix(),
		}); err != nil {
			service.logger.Warn("email-service SendRegistrationEmail failed", "err", err, "user_id", user.ID)
		}
	}

	return &RegisterResult{UserID: user.ID, Email: user.Email}, nil
}

func (service *authService) Login(ctx context.Context, input LoginInput) (*LoginResult, error) {
	if service.recaptcha != nil {
		if err := service.recaptcha.Verify(ctx, input.RecaptchaToken); err != nil {
			service.logger.Warn("login recaptcha rejected", "err", err.Error(), "token_len", len(input.RecaptchaToken), "email", input.Email)
			return nil, ErrRecaptchaFailed
		}
	}

	failKey := "login:fail:" + input.Email

	if banned, err := service.isBanned(ctx, input.Email); err != nil {
		return nil, err
	} else if banned {
		return nil, ErrEmailBanned
	}

	user, err := service.users.FindByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			service.recordFailure(failKey)
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if user.IsBanned {
		return nil, ErrUserBanned
	}

	if !user.IsActivated {
		return nil, ErrUserNotActivated
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		service.recordFailure(failKey)
		return nil, ErrInvalidCredentials
	}

	if service.cache != nil {
		_ = service.cache.Delete(failKey)
	}

	return service.issueTokenPair(ctx, user)
}

func (service *authService) recordFailure(key string) {
	if service.cache == nil {
		return
	}
	if _, err := service.cache.IncrementWithTTL(key, loginFailWindow); err != nil {
		service.logger.Warn("cache increment failed", "key", key, "err", err)
	}
}

func (service *authService) issueTokenPair(ctx context.Context, user *domain.User) (*LoginResult, error) {
	now := time.Now().UTC()
	accessExp := now.Add(service.accessTTL)
	refreshExp := now.Add(service.refreshTTL)
	jti := uuid.NewString()
	claims := jwt.MapClaims{
		"sub":  user.ID,
		"role": user.Role,
		"jti":  jti,
		"iat":  now.Unix(),
		"exp":  accessExp.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(service.jwtSecret)
	if err != nil {
		return nil, err
	}

	refreshPlain, err := randomToken(32)
	if err != nil {
		return nil, err
	}
	if err := service.refresh.Create(ctx, &domain.RefreshToken{
		UserID:    user.ID,
		TokenHash: hashToken(refreshPlain),
		ExpiresAt: refreshExp,
	}); err != nil {
		return nil, err
	}

	if err := service.sessions.Upsert(ctx, user.ID, jti); err != nil {
		return nil, err
	}

	return &LoginResult{
		AccessToken:      signed,
		RefreshToken:     refreshPlain,
		UserID:           user.ID,
		Role:             user.Role,
		ExpiresAt:        accessExp.Unix(),
		RefreshExpiresAt: refreshExp.Unix(),
	}, nil
}

func (service *authService) Logout(ctx context.Context, userID string) error {
}

func (service *authService) ValidateToken(ctx context.Context, accessToken string) *ValidateResult {
}

func (service *authService) ResfreshToken(ctx context.Context, refreshToken string) (*LoginResult, error) {

}

func (service *authService) RequestOTP(ctx context.Context, email, purpose string) (*OTPResult, error) {
}

func (service *authService) VerifyOTP(ctx context.Context, input VerifyOTPInput) (*VerifyOTPResult, error) {
}
func (service *authService) LoginWithOTP(ctx context.Context, input LoginWithOTPInput) (*LoginResult, error) {
}

func (service *authService) ListSecurityQuestions(ctx context.Context) ([]domain.SecurityQuestion, error) {
}
func (service *authService) LookupSecurityQuestion(ctx context.Context, email string) (*LookupQuestionResult, error) {
}
func (service *authService) ResetPassword(ctx context.Context, input ResetPasswordInput) error {}

func (service *authService) BanUser(ctx context.Context, userID, reason string) error {}
func (service *authService) UnbanUser(ctx context.Context, userID string) error       {}
func (service *authService) SetRole(ctx context.Context, userID, role string) error   {}

func (service *authService) isBanned(ctx context.Context, email string) (bool, error) {
	banned, err := service.banned.IsBanned(ctx, email)

	if err != nil {
		return false, err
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
