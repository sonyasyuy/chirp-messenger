package domain

import "github.com/google/uuid"

type UserRepository interface {
	CheckEmailISVacant(email string) bool
	Create(user User) error
	GetById(id uuid.UUID) (User, error)
}
