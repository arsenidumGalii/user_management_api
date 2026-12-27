package services

import (
	"errors"
	"user_managment_api/internal/repositories"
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

// конструктор сервиса
func NewService(typeUserRep repositories.Repository, typeRoleRep repositories.Repository) (serv *Service) {
	serv = new(Service)
	serv.UserRep = typeUserRep
	serv.RoleRep = typeRoleRep
	return
}
