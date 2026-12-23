package handlers

import (
	"custom_http_api/internal/model"
	"custom_http_api/internal/services"
	"errors"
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
