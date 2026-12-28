package model

import (
	"time"
)

// User - клиент, хранящийся в базе данных
type User struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Surname  string    `json:"surname"`
	Patronym *string   `json:"patronym,omitempty"`
	Birthday time.Time `json:"birthday"`
	Gender   string    `json:"gender"`
}

type UserFilter struct {
	Name     *string
	Surname  *string
	Patronym *string
	Birthday *time.Time
	Gender   *string
}
