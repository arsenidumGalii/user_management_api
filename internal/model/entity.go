package model

import "errors"

// Entity - абстрактная сущность для работы с базой данных
type Entity interface {
	GetID() int
}

type EntityFilter interface {
	SetFilter(map[string]any) error
	CheckByFilter(entity Entity) bool
}

var (
	ErrTypeAsserionFailed error = errors.New("assertion failed")
)
