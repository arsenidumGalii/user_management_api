package repositories

import (
	"custom_http_api/internal/model"
	"errors"
)

type Entity = model.Entity
type EntityFilter = model.EntityFilter

// описание интерфейса репозитория
type Repository interface {
	CreateRow(entity Entity) error
	GetRow(id int) (Entity, error)
	DeleteRow(id int) error
	UpdateRow(entity Entity) error
	FindRow(entityFilter model.EntityFilter) ([]Entity, error)
	//ParticlyUpdateRow(entity *Entity) error
	InitStorage()
}

// ошибки, возникающие при работе с репозиторием
var (
	ErrEntityNotExist  = errors.New("entity is not exist")
	ErrDuplicateEntity = errors.New("duplicate existing entity")
)
