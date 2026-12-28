package services

import (
	"context"
	"errors"
	"user_managment_api/internal/model"
)

type User = model.User
type UserFilter = model.UserFilter

type Account = model.Account
type AccountFilter = model.AccountFilter

// структура сервиса
type UserService interface {
	AddUser(ctx context.Context, user User) error
	GetUser(ctx context.Context, id int) (*User, error)
	RedactUser(ctx context.Context, id int, userFilter UserFilter) error
	RemoveUser(ctx context.Context, id int) error
	FindUsers(ctx context.Context, userFilter UserFilter) ([]User, error)
}

type AccountService interface {
	CreateAccount(ctx context.Context, account Account) error
	AuthorizeAccount(ctx context.Context, login string, password string) (*Account, error)
	RedactAccount(ctx context.Context, id int, accountFilter AccountFilter) error
	DeleteAccount(ctx context.Context, id int) error
}

// ошибки, возникающие при работе с сервисом
var (
	ErrNotNaturalID    = errors.New("id is not natural")
	ErrNotNaturalAge   = errors.New("age is not natural")
	ErrAgeGreaterLimit = errors.New("age greater limit (150)")
)
