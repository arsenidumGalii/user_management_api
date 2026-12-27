package repositories

import (
	"context"
	"errors"
	"user_managment_api/internal/model"
)

type Entity = model.Entity
type EntityFilter = model.EntityFilter

// описание интерфейса репозитория
type Repository interface {
	InitStorage() error
	CreateRow(ctx context.Context, entity Entity) error
	GetRow(ctx context.Context, id int) (Entity, error)
	DeleteRow(ctx context.Context, id int) error
	UpdateRow(ctx context.Context, entity Entity) error
	FindRow(ctx context.Context, entityFilter model.EntityFilter) ([]Entity, error)
	//ParticlyUpdateRow(entity *Entity) error
}

// ошибки, возникающие при работе с репозиторием
var (
	ErrEntityNotExist  = errors.New("entity is not exist")
	ErrDuplicateEntity = errors.New("duplicate existing entity")
)
