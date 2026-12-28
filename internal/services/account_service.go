package services

import (
	"context"
	"fmt"
	"user_managment_api/internal/repositories"
)

type ClassicAccountService struct {
	roleRep repositories.AccountRepository
}

func checkAccountValidacy(account Account) error {
	return nil
}

func checkAccountFilterValidacy(accountFilter AccountFilter) error {
	return nil
}

func (serv *ClassicAccountService) CreateAccount(ctx context.Context, account Account) error {
	err := checkAccountValidacy(account)

	if err != nil {
		return fmt.Errorf("account is not validated: %w", err)
	}

	err = serv.roleRep.CreateAccount(ctx, account)

	if err != nil {
		return fmt.Errorf("can not create account: %w", err)
	}
	return nil
}
func (serv *ClassicAccountService) AuthorizeUser(ctx context.Context, login string, password string) (*Account, error) {
	account, err := serv.roleRep.Authorize(ctx, login, password)

	if err != nil {
		return nil, fmt.Errorf("can not authorize account: %w", err)
	}

	return account, nil
}
func (serv *ClassicAccountService) RedactAccount(ctx context.Context, id int, accountFilter AccountFilter) error {

	err := checkAccountFilterValidacy(accountFilter)

	if err != nil {
		return fmt.Errorf("account filter is not validated: %w", err)
	}

	err = serv.roleRep.UpdateAccount(ctx, id, accountFilter)
	if err != nil {
		return fmt.Errorf("can not redact account: %w", err)
	}

	return nil
}
func (serv *ClassicAccountService) DeleteAccount(ctx context.Context, id int) error {

	err := serv.roleRep.DeleteAccount(ctx, id)
	if err != nil {
		return fmt.Errorf("can not delete account: %w", err)
	}
	return nil
}
