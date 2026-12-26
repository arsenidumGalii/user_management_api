package model

import (
	"fmt"
	"time"
)

// User - клиент, хранящийся в базе данных
type User struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Surname  string    `json:"surname"`
	Age      int       `json:"age"`
	Birthday time.Time `json:"birthday"`
	Gender   string    `json:"gender"`
}

// getter для ID (необходим для реализации интерфейса)
func (user User) GetID() int {
	return user.ID
}

type UserFilter struct {
	Name     string    `json:"name"`
	Surname  string    `json:"surname"`
	Age      int       `json:"age"`
	Birthday time.Time `json:"birthday"`
	Gender   string    `json:"gender"`
}

func (uf *UserFilter) SetFilter(src map[string]any) error {
	var ok bool
	for k, v := range src {
		switch {
		case k == "name":
			uf.Name, ok = v.(string)
		case k == "surname":
			uf.Surname, ok = v.(string)
		case k == "age":
			uf.Age, ok = v.(int)
		case k == "birthday":
			uf.Birthday, ok = v.(time.Time)
		case k == "gender":
			uf.Gender, ok = v.(string)
		}
		if !ok {
			return fmt.Errorf("can not create user filter: %w", ErrTypeAsserionFailed)
		}
	}
	return nil
}

func (uf *UserFilter) CheckByFilter(entity Entity) bool {
	user := entity.(User)
	if uf.Name != "" && user.Name != uf.Name {
		return false
	} else if uf.Surname != "" && user.Surname != uf.Surname {
		return false
	} else if uf.Age != 0 && user.Age != uf.Age {
		return false
	} else if !uf.Birthday.IsZero() && user.Birthday.Format(time.DateOnly) != uf.Birthday.Format(time.DateOnly) {
		return false
	} else if uf.Gender != "" && user.Gender != uf.Gender {
		return false
	}
	return true
}
