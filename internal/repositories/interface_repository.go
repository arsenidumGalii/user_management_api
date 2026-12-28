package repositories

import (
	"context"
	"errors"
	"user_managment_api/internal/model"
)

type User = model.User
type UserFilter = model.UserFilter
type Account = model.Account
type AccountFilter = model.AccountFilter

// описание интерфейса репозитория
type UserRepository interface {
	CreateUser(ctx context.Context, user User) error
	GetUserById(ctx context.Context, id int) (*User, error)
	UpdateUser(ctx context.Context, id int, userFilter UserFilter) error
	DeleteUser(ctx context.Context, id int) error
	FindUsers(ctx context.Context, userFilter UserFilter) ([]User, error)
}

// описание интерфейса репозитория
type AccountRepository interface {
	CreateAccount(ctx context.Context, account Account) error
	Authorize(ctx context.Context, login string, password string) (*Account, error)
	UpdateAccount(ctx context.Context, id int, accountFilter AccountFilter) error
	DeleteAccount(ctx context.Context, id int) error
}

// ошибки, возникающие при работе с репозиторием
var (
	ErrEntityNotExist  = errors.New("entity is not exist")
	ErrDuplicateEntity = errors.New("duplicate existing entity")
)
