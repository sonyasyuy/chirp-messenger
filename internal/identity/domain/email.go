package domain

import (
	"errors"
	"net/mail"
	"strings"
)

var ErrInvalidEmail = errors.New("invalid email")

type Email struct {
	value string
}

func NewEmail(value string) (Email, error) {
	value = strings.TrimSpace(value)

	_, err := mail.ParseAddress(value)

	if err != nil {
		return Email{}, ErrInvalidEmail
	}
	return Email{value: value}, nil
}

func Get(email Email) string {
	return email.value
}
