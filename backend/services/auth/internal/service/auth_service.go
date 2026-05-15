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
	"github.com/travelohi/backend/services/auth/internal/cache"
	"github.com/travelohi/backend/services/auth/internal/domain"
	emailpb "github.com/travelohi/backend/services/auth/internal/pb/email"
	userpb "github.com/travelohi/backend/services/auth/internal/pb/user"
	walletpb "github.com/travelohi/backend/services/auth/internal/pb/wallet"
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

type Dependencies struct {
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
	if env := os.Getenv("JWT_ACCESS_TTL"); env != "" {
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
		userCli:    deps.UserCli,
		walletCli:  deps.WalletCli,
		recaptcha:  deps.Recaptcha,
		cache:      deps.Cache,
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

	if service.walletCli != nil {
		if _, err := service.walletCli.GrantInitialBalance(ctx, &walletpb.GrantInitialBalanceRequest{
			UserId: user.ID,
		}); err != nil {
			service.logger.Warn("wallet-service GrantInitialBalance failed", "err", err, "user_id", user.ID)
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
	if err := service.sessions.Delete(ctx, userID); err != nil {
		return err
	}
	return service.refresh.RevokeAllForUser(ctx, userID)
}

func (service *authService) ValidateToken(ctx context.Context, accessToken string) *ValidateResult {
	parsed, err := jwt.Parse(accessToken, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return service.jwtSecret, nil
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
	sess, err := service.sessions.Get(ctx, sub)
	if err != nil {
		return &ValidateResult{Valid: false, Reason: "no_active_session"}
	}
	if sess.JTI != jti {
		return &ValidateResult{Valid: false, Reason: "session_superseded"}
	}
	return &ValidateResult{Valid: true, UserID: sub, Role: role, JTI: jti}
}

func (service *authService) RefreshToken(ctx context.Context, refreshToken string) (*LoginResult, error) {
	if refreshToken == "" {
		return nil, ErrInvalidToken
	}

	rec, err := service.refresh.FindByHash(ctx, hashToken(refreshToken))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}
	user, err := service.users.FindByID(ctx, rec.UserID)
	if err != nil {
		return nil, err
	}
	if user.IsBanned {
		return nil, ErrUserBanned
	}
	if err := service.refresh.Revoke(ctx, rec.ID); err != nil {
		return nil, err
	}
	return service.issueTokenPair(ctx, user)

}

func (service *authService) RequestOTP(ctx context.Context, email, purpose string) (*OTPResult, error) {
	if purpose == "" {
		purpose = OTPPurposePasswordReset
	}
	now := time.Now().UTC()
	expires := now.Add(otpValidity)

	user, err := service.users.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	if user == nil {
		return &OTPResult{Sent: false, ExpiresAt: expires.Unix()}, nil
	}

	code, err := generateNumericCode(6)
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(code), service.bcryptCost)
	if err != nil {
		return nil, err
	}
	if err := service.otps.Create(ctx, &domain.OTPCode{
		Email:     user.Email,
		Purpose:   purpose,
		CodeHash:  string(hash),
		ExpiresAt: expires,
	}); err != nil {
		return nil, err
	}

	if service.emailCli != nil {
		switch purpose {
		case OTPPurposeActivation:
			if _, err := service.emailCli.SendRegistrationEmail(ctx, &emailpb.SendRegistrationEmailRequest{
				ToEmail:   user.Email,
				FirstName: "",
				OtpCode:   code,
				ExpiresAt: expires.Unix(),
			}); err != nil {
				service.logger.Warn("send activation email failed", "err", err, "email", user.Email)
			}
		case OTPPurposeLogin:
			if _, err := service.emailCli.SendLoginOtpEmail(ctx, &emailpb.SendLoginOtpEmailRequest{
				ToEmail:   user.Email,
				FirstName: "",
				OtpCode:   code,
				ExpiresAt: expires.Unix(),
			}); err != nil {
				service.logger.Warn("send login otp email failed", "err", err, "email", user.Email)
			}
		default:
			if _, err := service.emailCli.SendPasswordResetEmail(ctx, &emailpb.SendPasswordResetEmailRequest{
				ToEmail:   user.Email,
				FirstName: "",
				OtpCode:   code,
				ExpiresAt: expires.Unix(),
			}); err != nil {
				service.logger.Warn("send otp email failed", "err", err, "email", user.Email, "purpose", purpose)
			}
		}
	}

	return &OTPResult{Sent: true, ExpiresAt: expires.Unix()}, nil
}

func (service *authService) VerifyOTP(ctx context.Context, input VerifyOTPInput) (*VerifyOTPResult, error) {
	purpose := input.Purpose
	if purpose == "" {
		purpose = OTPPurposePasswordReset
	}
	otp, err := service.otps.FindActive(ctx, input.Email, purpose)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return &VerifyOTPResult{Verified: false}, nil
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(otp.CodeHash), []byte(input.Code)); err != nil {
		return &VerifyOTPResult{Verified: false}, nil
	}
	resetToken := uuid.NewString()
	if err := service.otps.MarkUsedWithToken(ctx, otp.ID, resetToken); err != nil {
		return nil, err
	}

	if purpose == OTPPurposeActivation {
		user, findErr := service.users.FindByEmail(ctx, input.Email)
		if findErr != nil {
			service.logger.Warn("activation: find user failed", "err", findErr, "email", input.Email)
		} else if !user.IsActivated {
			user.IsActivated = true
			if err := service.users.Update(ctx, user); err != nil {
				service.logger.Warn("activation: persist IsActivated=true failed", "err", err, "user_id", user.ID)
			} else if service.emailCli != nil {
				firstName := ""
				if service.userCli != nil {
					if prof, perr := service.userCli.GetProfile(ctx, &userpb.GetProfileRequest{UserId: user.ID}); perr == nil && prof != nil {
						firstName = prof.GetFirstName()
					}
				}
				if _, mErr := service.emailCli.SendAccountActivatedEmail(ctx, &emailpb.SendAccountActivatedEmailRequest{
					ToEmail:   user.Email,
					FirstName: firstName,
				}); mErr != nil {
					service.logger.Warn("send account-activated email failed", "err", mErr, "user_id", user.ID)
				}
			}
		}
	}

	return &VerifyOTPResult{Verified: true, ResetToken: resetToken}, nil
}

func (service *authService) LoginWithOTP(ctx context.Context, input LoginWithOTPInput) (*LoginResult, error) {
	if service.recaptcha != nil {
		if err := service.recaptcha.Verify(ctx, input.RecaptchaToken); err != nil {
			return nil, ErrRecaptchaFailed
		}
	}
	failKey := "login:fail:" + input.Email
	if service.cache != nil {
		if n, ok, _ := service.cache.GetInt(failKey); ok && n >= int64(loginFailLimit) {
			return nil, ErrRateLimited
		}
	}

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

	otp, err := service.otps.FindActive(ctx, user.Email, OTPPurposeLogin)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			service.recordFailure(failKey)
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(otp.CodeHash), []byte(input.Code)); err != nil {
		service.recordFailure(failKey)
		return nil, ErrInvalidCredentials
	}

	if err := service.otps.MarkUsedWithToken(ctx, otp.ID, uuid.NewString()); err != nil {
		return nil, err
	}
	if service.cache != nil {
		_ = service.cache.Delete(failKey)
	}
	return service.issueTokenPair(ctx, user)
}

func (service *authService) ListSecurityQuestions(ctx context.Context) ([]domain.SecurityQuestion, error) {
	return service.questions.List(ctx)
}

func (service *authService) LookupSecurityQuestion(ctx context.Context, email string) (*LookupQuestionResult, error) {
	user, err := service.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return &LookupQuestionResult{Found: false}, nil
		}
		return nil, err
	}
	if user.SecurityQuestionID == 0 {
		return &LookupQuestionResult{Found: false}, nil
	}
	q, err := service.questions.FindByID(ctx, user.SecurityQuestionID)
	if err != nil {
		return nil, err
	}
	return &LookupQuestionResult{Found: true, QuestionID: int32(q.ID), QuestionText: q.Text}, nil
}

func (service *authService) ResetPassword(ctx context.Context, input ResetPasswordInput) error {
	if err := validatePassword(input.NewPassword); err != nil {
		return err
	}
	otp, err := service.otps.FindByResetToken(ctx, input.Email, OTPPurposePasswordReset, input.ResetToken)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrInvalidResetToken
		}
		return err
	}
	if time.Since(otp.CreatedAt) > resetTokenValidity+otpValidity {
		return ErrInvalidResetToken
	}

	user, err := service.users.FindByEmail(ctx, input.Email)
	if err != nil {
		return err
	}
	if user.SecurityQuestionAnswerHash == "" {
		return ErrInvalidSecAnswer
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.SecurityQuestionAnswerHash), []byte(input.SecurityAnswer)); err != nil {
		return ErrInvalidSecAnswer
	}

	if user.PasswordHash != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.NewPassword)); err == nil {
			return ErrSamePassword
		}
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), service.bcryptCost)
	if err != nil {
		return err
	}
	user.PasswordHash = string(newHash)
	if err := service.usersUpdate(ctx, user); err != nil {
		return err
	}
	if err := service.otps.MarkConsumed(ctx, otp.ID); err != nil {
		service.logger.Warn("mark otp consumed failed", "err", err)
	}
	if err := service.refresh.RevokeAllForUser(ctx, user.ID); err != nil {
		service.logger.Warn("revoke refresh tokens failed", "err", err)
	}
	if err := service.sessions.Delete(ctx, user.ID); err != nil {
		service.logger.Warn("delete session failed", "err", err)
	}
	return nil
}

func (service *authService) usersUpdate(ctx context.Context, user *domain.User) error {
	return service.users.Update(ctx, user)
}

func (service *authService) ListUsers(ctx context.Context, emailContains string, page, pageSize int) ([]domain.User, int64, error) {
	return service.users.List(ctx, emailContains, page, pageSize)
}

func (service *authService) BanUser(ctx context.Context, userID, reason string) error {
	if userID == "" {
		return ErrUserNotFound
	}
	if err := service.users.SetBanned(ctx, userID, true); err != nil {
		return err
	}

	_ = service.sessions.Delete(ctx, userID)
	_ = service.refresh.RevokeAllForUser(ctx, userID)
	service.logger.Info("user banned", "user_id", userID, "reason", reason)
	return nil
}

func (service *authService) UnbanUser(ctx context.Context, userID string) error       {
	if userID == "" {
		return ErrUserNotFound
	}
	return service.users.SetBanned(ctx, userID, false)
}

func (service *authService) SetRole(ctx context.Context, userID, role string) error   {
	if userID == "" || role == "" {
		return ErrUserNotFound
	}
	return service.users.SetRole(ctx, userID, role)
}

func (service *authService) isBanned(ctx context.Context, email string) (bool, error) {
	if service.cache != nil {
		if raw, ok, _ := service.cache.Get("banned:" + email); ok {
			return string(raw) == "1", nil
		}
	}

	banned, err := service.banned.IsBanned(ctx, email)

	if err != nil {
		return false, err
	}

	if service.cache != nil {
		val := []byte("0")
		if banned {
			val = []byte("1")
		}
		_ = service.cache.Set("banned:"+email, val, 5*time.Minute)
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
