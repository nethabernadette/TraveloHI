package service

import (
	"context"
	"regexp"
	"time"

	"github.com/travelohi/backend/services/auth/internal/domain"
	"github.com/travelohi/backend/services/auth/internal/repository"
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

func validatePassword (pw string) error {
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
	OTPPurposeActivation 	= "activation"
	OTPPurposeLogin 		= "login"

	loginFailLimit 		= 5
	loginFailWindow 	= 5 * time.Minute
	otpValidity			= 10 * time.Minute
	resetTokenValidity 	= 15 * time.Minute
)

type RegisterInput struct {
	Email					string
	Password				string
	FirstName				string
	LastName				string
	DOB 					string
	Gender					string
	SubscribeNewsletter		bool
	SecurityQuestionID		int32
	SecurityQuestionAnswer	string
	RecaptchaToken			string
	AvatarDataURL			string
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
	AccessToken 	 string
	RefreshToken	 string
	UserID 			 string
	Role  			 string
	ExpiresAt		 int64
	RefreshExpiresAt int64
}

type ValidateResult struct {
	Valid 	bool
	UserID 	string
	Role 	string
	JTI 	string
	Reason 	string
}

type OTPResult struct {
	Sent bool
	ExpiresAt int64
}

type VerifyOTPInput struct {
	Email string
	Code  string
	Purpose string
}

type VerifyOTPResult struct {
	Email string
	Code  string
	Purpose string
}

type LoginWithOTPInput struct {
	Email          string
	Code           string
	RecaptchaToken string
}

type ResetPasswordInput struct {
	Email       string
	ResetToken string
	SecurityAnswer string
	NewPassword string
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
	recaptcha  *RecaptchaVerifier
	jwtSecret  []byte
	bcryptCost int
	accessTTL  time.Duration
	refreshTTL time.Duration
}

type Deps struct {
	Users     repository.UserRepository
	Sessions  repository.SessionRepository
	Banned    repository.BannedEmailRepository
	OTPs      repository.OTPRepository
	Refresh   repository.RefreshTokenRepository
	Questions repository.SecurityQuestionRepository
	Recaptcha *RecaptchaVerifier
}

func (s *authService) Register()