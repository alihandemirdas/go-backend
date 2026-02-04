package service

import (
	"net/mail"
	"strings"
)

func NormalizeEmail(email string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(email))
	if e == "" {
		return "", ErrValidation
	}
	if _, err := mail.ParseAddress(e); err != nil {
		return "", ErrValidation
	}
	return e, nil
}

func ValidatePassword(password string) error {
	p := strings.TrimSpace(password)
	if len(p) < 8 || len(p) > 128 {
		return ErrValidation
	}
	return nil
}

