package model

// User - клиент, хранящийся в базе данных
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// getter для ID (необходим для реализации интерфейса)
func (user *User) GetID() int {
	return user.ID
}
