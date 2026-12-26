package repositories

import (
	"fmt"
	"sync"
)

// MapRepository - обеспечивает хранение данных в памяти на время работы сервера
type MapRepository struct {
	mu      sync.RWMutex
	storage map[int]Entity
}

// Инициализирует map для работы
func (mp *MapRepository) InitStorage() {
	mp.storage = make(map[int]Entity, 10)
}

// Добавляет элемент в map, если его там нет
func (mp *MapRepository) CreateRow(entity Entity) error {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	if _, ok := mp.storage[entity.GetID()]; ok {
		return fmt.Errorf("can not create element in map: %w", ErrDuplicateEntity)
	}

	mp.storage[entity.GetID()] = entity

	return nil
}

// Получает элемент из map
func (mp *MapRepository) GetRow(id int) (Entity, error) {
	mp.mu.RLock()
	defer mp.mu.RUnlock()

	entity, ok := mp.storage[id]

	if !ok {
		return nil, fmt.Errorf("can not get element from map: %w", ErrEntityNotExist)
	}

	return entity, nil
}

// Удаляет элемент из map, если он есть в map
func (mp *MapRepository) DeleteRow(id int) error {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	if _, ok := mp.storage[id]; !ok {
		return fmt.Errorf("can not delete element in map: %w", ErrEntityNotExist)
	}

	delete(mp.storage, id)

	return nil
}

// Обновляет элемент в map, если он есть
func (mp *MapRepository) UpdateRow(entity Entity) error {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	if _, ok := mp.storage[entity.GetID()]; !ok {
		return fmt.Errorf("can not update element in map: %w", ErrEntityNotExist)
	}

	mp.storage[entity.GetID()] = entity

	return nil
}

// Поиск по неполному совпадению
func (mp *MapRepository) FindRow(entityFilter EntityFilter) ([]Entity, error) {
	var hasFound bool = false
	var findEntities []Entity = make([]Entity, 5)
	for _, entity := range mp.storage {
		if entityFilter.CheckByFilter(entity) {
			findEntities = append(findEntities, entity)
			hasFound = true
		}
	}
	if hasFound {
		return findEntities, nil
	}
	return nil, ErrEntityNotExist
}
