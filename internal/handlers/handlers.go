package handlers

import (
	"errors"
	"user_managment_api/internal/model"
	"user_managment_api/internal/services"
)

type User = model.User
type UserFilter = model.UserFilter
type Account = model.Account
type AccountFilter = model.AccountFilter

// описание главного обработчика
type UserHandler struct {
	userService services.UserService
}

type AccountHandler struct {
	accountService      services.AccountService
	algorithmCodingName string
	typeToken           string
	secret              []byte
}

// описание ошибок, происходящих при обработке эндпоинтов

var (
	ErrWrongRequest    = errors.New("wrong request")
	ErrInvalidToken    = errors.New("invalid token")
	ErrForbiddenAction = errors.New("forbidden action")
	ErrExpiredToken    = errors.New("expired data")
)
