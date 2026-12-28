package services

import (
	"context"
	"fmt"
	"user_managment_api/internal/repositories"
)

type ClassicUserService struct {
	userRep repositories.UserRepository
}

func NewClassicUserService(userRep repositories.UserRepository) *ClassicUserService {
	serv := new(ClassicUserService)
	serv.userRep = userRep
	return serv
}

func checkUserValidacy(user User) error {
	if user.ID < 0 {
		return fmt.Errorf("invalid id: %w", ErrNotNaturalID)
	}
	return nil
}

func checkUserFilterValidacy(userFilter UserFilter) error {
	return nil
}

func (serv *ClassicUserService) AddUser(ctx context.Context, user User) error {

	err := checkUserValidacy(user)

	if err != nil {
		return fmt.Errorf("user is not validated: %w", err)
	}

	err = serv.userRep.CreateUser(ctx, user)

	if err != nil {
		return fmt.Errorf("can not create user: %w", err)
	}

	return nil
}

func (serv *ClassicUserService) GetUser(ctx context.Context, id int) (*User, error) {

	if id < 0 {
		return nil, fmt.Errorf("invalid id: %w", ErrNotNaturalID)
	}

	user, err := serv.userRep.GetUserById(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("can not get user by id: %w", err)
	}

	return user, nil
}

func (serv *ClassicUserService) RedactUser(ctx context.Context, id int, userFilter UserFilter) error {

	err := checkUserFilterValidacy(userFilter)

	if err != nil {
		return fmt.Errorf("user filter is not validated: %w", err)
	}

	err = serv.userRep.UpdateUser(ctx, id, userFilter)

	if err != nil {
		return fmt.Errorf("can not update user: %w", err)
	}

	return nil
}

func (serv *ClassicUserService) RemoveUser(ctx context.Context, id int) error {

	if id < 0 {
		return fmt.Errorf("invalid id: %w", ErrNotNaturalID)
	}

	err := serv.userRep.DeleteUser(ctx, id)

	if err != nil {
		return fmt.Errorf("can not delete user: %w", err)
	}

	return nil
}

func (serv *ClassicUserService) FindUsers(ctx context.Context, userFilter UserFilter) ([]User, error) {

	err := checkUserFilterValidacy(userFilter)

	if err != nil {
		return nil, fmt.Errorf("user filter is not validated: %w", err)
	}

	users, err := serv.userRep.FindUsers(ctx, userFilter)

	if err != nil {
		return nil, fmt.Errorf("can not find users: %w", err)
	}

	return users, nil
}
