package service

import "errors"

var (
	ErrInvalidEmail        = errors.New("invalid email format")
	ErrEmailBanned         = errors.New("email is banned")
	ErrUserAlreadyExists   = errors.New("user already exists")
	ErrUserNotFound        = errors.New("user not found")
	ErrUserBanned          = errors.New("user is banned")
	ErrUserNotActivated    = errors.New("user not activated")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidToken        = errors.New("invalid token")
	ErrSessionMismatch     = errors.New("session mismatch")
	ErrInvalidSecQuestion  = errors.New("invalid security question")
	ErrInvalidSecAnswer    = errors.New("incorrect security answer")
	ErrInvalidOTP          = errors.New("invalid or expired otp")
	ErrInvalidResetToken   = errors.New("invalid or expired reset token")
	ErrRateLimited         = errors.New("too many attempts; try again later")
	ErrRecaptchaFailed     = errors.New("recaptcha verification failed")
	ErrWeakPassword        = errors.New("password does not meet complexity requirements")
	ErrSamePassword        = errors.New("new password must be different from the current password")
	ErrInvalidName         = errors.New("name must be at least 6 alphabetic characters")
	ErrInvalidDOB          = errors.New("date of birth is invalid")
	ErrUnderage            = errors.New("user must be at least 13 years old")
)
