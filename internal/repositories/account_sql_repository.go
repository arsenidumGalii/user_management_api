package repositories

import (
	"context"
	"database/sql"
	"fmt"
)

type AccountSQLRepository struct {
	db *sql.DB
}

func NewAccountSQLRepository(db *sql.DB) *AccountSQLRepository {
	sr := new(AccountSQLRepository)
	sr.db = db
	return sr
}
func (sr *AccountSQLRepository) CreateAccount(ctx context.Context, account Account) error {
	query := `INSERT INTO accounts (id, login, password, can_read, can_write) VALUES ($1, $2, $3, $4, $5)`
	_, err := sr.db.ExecContext(ctx, query, account.ID, account.Login, account.Password, account.CanRead, account.CanWrite)
	if err != nil {
		return fmt.Errorf("failing insert row in database: %w", err)
	}
	return nil
}
func (sr *AccountSQLRepository) Authorize(ctx context.Context, login string, password string) (*Account, error) {
	query := `SELECT id, login, password, can_read, can_write FROM accounts
	WHERE login = $1 AND password = $2`
	res := sr.db.QueryRowContext(ctx, query, login, password)
	account := new(Account)
	err := res.Scan(&account.ID, &account.Login, &account.Password, &account.CanRead, &account.CanWrite)
	if err != nil {
		return nil, fmt.Errorf("failing authoriza: %w", err)
	}
	return account, nil
}
func (sr *AccountSQLRepository) UpdateAccount(ctx context.Context, id int, accountFilter AccountFilter) error {
	query := `UPDATE accounts SET
	login = COALESCE($1, login)
	can_read = COALESCE($2, can_read)
	can_write = COALESCE($3, can_write)
	WHERE id = $4`
	res, err := sr.db.ExecContext(ctx, query, accountFilter.Login, accountFilter.CanRead, accountFilter.CanWrite, id)
	if err != nil {
		return fmt.Errorf("failing update row in database: %w", err)
	}
	if count, _ := res.RowsAffected(); count == 0 {
		return fmt.Errorf("failing delete row in database: %w", ErrEntityNotExist)
	}
	return nil
}

func (sr *AccountSQLRepository) DeleteAccount(ctx context.Context, id int) error {
	query := `DELETE FROM accounts WHERE id = $1`
	res, err := sr.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failing delete row in database: %w", err)
	}
	if count, _ := res.RowsAffected(); count == 0 {
		return fmt.Errorf("failing delete row in database: %w", ErrEntityNotExist)
	}
	return nil
}
