package services

import (
	"custom_http_api/internal/repositories"
	"errors"
)

// структура сервиса
type Service struct {
	UserRep repositories.Repository
	RoleRep repositories.Repository
}

// ошибки, возникающие при работе с сервисом
var (
	ErrNotNaturalID    = errors.New("id is not natural")
	ErrNotNaturalAge   = errors.New("age is not natural")
	ErrAgeGreaterLimit = errors.New("age greater limit (150)")
)
