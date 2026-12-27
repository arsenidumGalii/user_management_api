package services

import (
	"fmt"
	"user_managment_api/internal/model"
)

type User = model.User

func checkUserValidacy(user *User) (err error) {
	if user.ID < 0 {
		return fmt.Errorf("invalid id: %w", ErrNotNaturalID)
	}

	if user.Age < 0 {
		return fmt.Errorf("invalid age: %w", ErrNotNaturalAge)
	} else if user.Age > 150 {
		return fmt.Errorf("invalid age: %w", ErrAgeGreaterLimit)
	}

	return nil
}

func (serv *Service) CreateUser(user *User) error {

	checkUserValidacy(user)

	err := serv.UserRep.CreateRow(user)

	if err != nil {
		return fmt.Errorf("can not create user: %w", err)
	}

	return nil
}

func (serv *Service) UpdateUser(user *User) error {

	checkUserValidacy(user)

	err := serv.UserRep.UpdateRow(user)

	if err != nil {
		return fmt.Errorf("can not update user: %w", err)
	}

	return nil
}

func (serv *Service) GetUserById(id int) (*User, error) {

	if id < 0 {
		return nil, fmt.Errorf("invalid id: %w", ErrNotNaturalID)
	}

	entity, err := serv.UserRep.GetRow(id)

	if err != nil {
		return nil, fmt.Errorf("can not get user by id: %w", err)
	}

	user := entity.(*User)

	return user, nil
}

func (serv *Service) DeleteUser(id int) error {

	if id < 0 {
		return fmt.Errorf("invalid id: %w", ErrNotNaturalID)
	}

	err := serv.UserRep.DeleteRow(id)

	if err != nil {
		return fmt.Errorf("can not delete user: %w", err)
	}

	return nil
}
