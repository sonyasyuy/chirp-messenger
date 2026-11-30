package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	id           uuid.UUID
	name         string
	surname      string
	sex          Sex
	mobilePhone  string
	email        Email
	dateCreated  time.Time
	passwordHash string
}

type NewUserParams struct {
	Name         string
	Surname      string
	Sex          Sex
	MobilePhone  string
	Email        Email
	PasswordHash string
}

func NewUser(params NewUserParams) *User {
	return &User{
		id:           uuid.New(),
		name:         params.Name,
		surname:      params.Surname,
		sex:          params.Sex,
		mobilePhone:  params.MobilePhone,
		email:        params.Email,
		dateCreated:  time.Now(),
		passwordHash: params.PasswordHash,
	}
}
