package handlers

import (
	"errors"
	"user_managment_api/internal/model"
	"user_managment_api/internal/services"
)

type User = model.User

// описание главного обработчика
type MainHandler struct {
	Serv *services.Service
}

// описание ошибок, происходящих при обработке эндпоинтов

var (
	ErrWrongRequest    = errors.New("wrong request")
	ErrInvalidToken    = errors.New("invalid token")
	ErrForbiddenAction = errors.New("forbidden action")
	ErrExpiredToken    = errors.New("expired data")
)

// конструктор главного обработчика
func NewMainHandler(serv *services.Service) (mh *MainHandler) {
	mh = new(MainHandler)
	mh.Serv = serv
	return
}
