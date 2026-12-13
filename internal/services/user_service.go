package services

import (
	"custom_http_api/internal/model"
	"fmt"
)

type User = model.User

func (serv *Service) CreateUser(user *User) error {

	if user.ID < 0 {
		return fmt.Errorf("invalid id: %w", ErrNotNaturalID)
	}

	if -1 > user.Age {
		return fmt.Errorf("invalid age: %w", ErrNotNaturalAge)
	} else if user.Age > 150 {
		return fmt.Errorf("invalid age: %w", ErrAgeGreaterLimit)
	}

	err := serv.UserRep.CreateRow(user)

	if err != nil {
		return fmt.Errorf("can not create user: %w", err)
	}

	return nil
}

func (serv *Service) UpdateUser(user *User) error {
	err := serv.UserRep.UpdateRow(user)

	if user.ID < 0 {
		return fmt.Errorf("invalid id: %w", ErrNotNaturalID)
	}

	if -1 > user.Age {
		return fmt.Errorf("invalid age: %w", ErrNotNaturalAge)
	} else if user.Age > 150 {
		return fmt.Errorf("invalid age: %w", ErrAgeGreaterLimit)
	}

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
