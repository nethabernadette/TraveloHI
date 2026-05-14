package service

import "context"

type EmailService interface {
	Send (ctx context.Context, templateName, toEmail, subject string, vars any) (string, error)
}

