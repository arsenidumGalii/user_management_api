package model

// Entity - абстрактная сущность для работы с базой данных
type Entity interface {
	GetID() int
}
