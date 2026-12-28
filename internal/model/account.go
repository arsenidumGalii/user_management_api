package model

// Account - это роль пользователя API, которая определяет возможные действия пользователя
type Account struct {
	ID       int    `json:"id"`
	Login    string `json:"login"`
	Password string `json:"password"`
	CanRead  bool   `json:"can_read"`
	CanWrite bool   `json:"can_write"`
}

type AccountFilter struct {
	Login    *string
	CanRead  *bool
	CanWrite *bool
}
