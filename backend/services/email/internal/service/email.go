package service

import "context"

type EmailService interface {
	Send (ctx context.Context, templateName, toEmail, subject string, vars any) (string, error)
}

type SMTPConfig struct {
	Host 	 string
	Port 	 string
	From 	 string
	User 	 string
	Password string
}