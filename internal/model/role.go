package model

// Role - это роль пользователя API, которая определяет возможные действия пользователя
type Role struct {
	ID         int    `json:"id"`
	Login      string `json:"login"`
	Password   string `json:"password"`
	CanReading bool   `json:"reading"`
	CanWriting bool   `json:"writing"`
}

var roleCount int = 1

// getter для ID (необходим для реализации интерфейса)
func (role *Role) GetID() int {
	return role.ID
}

func NewGuest(login string, password string) (g *Role) {
	g = new(Role)
	g.ID = roleCount
	roleCount += 1
	g.Login = login
	g.Password = password
	g.CanReading = true
	g.CanWriting = false
	return
}

func NewAdmin(login string, password string) (a *Role) {
	a = new(Role)
	a.ID = roleCount
	roleCount += 1
	a.Login = login
	a.Password = password
	a.CanReading = true
	a.CanWriting = true
	return
}
