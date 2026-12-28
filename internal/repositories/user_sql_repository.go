package repositories

import (
	"context"
	"database/sql"
	"fmt"
)

type UserSQLRepository struct {
	db *sql.DB
}

func NewUserSQLRepository(db *sql.DB) *UserSQLRepository {
	sr := new(UserSQLRepository)
	sr.db = db
	return sr
}

func (sr *UserSQLRepository) CreateUser(ctx context.Context, user User) error {
	query := `INSERT INTO users (id, surname, name, patronym, gender, birthday) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := sr.db.ExecContext(ctx, query, user.ID, user.Surname, user.Name, user.Patronym, user.Gender, user.Birthday)
	if err != nil {
		return fmt.Errorf("failing insert row in database: %w", err)
	}
	return nil
}
func (sr *UserSQLRepository) GetUserById(ctx context.Context, id int) (*User, error) {
	query := `SELECT id, surname, name, patronym, gender, birthday FROM users WHERE id = $1`
	res := sr.db.QueryRowContext(ctx, query, id)
	user := new(User)
	err := res.Scan(&user.ID, &user.Surname, &user.Name, user.Patronym, &user.Gender, &user.Birthday)
	if err != nil {
		return nil, fmt.Errorf("failing select row from database: %w", err)
	}
	return user, nil
}
func (sr *UserSQLRepository) DeleteUser(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id = $1`
	res, err := sr.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failing delete row in database: %w", err)
	}
	if count, _ := res.RowsAffected(); count == 0 {
		return fmt.Errorf("failing delete row in database: %w", ErrEntityNotExist)
	}
	return nil
}
func (sr *UserSQLRepository) UpdateUser(ctx context.Context, id int, userFilter UserFilter) error {
	query := `UPDATE users SET
	surname = COALESCE($1, surname),
	name = COALESCE($2, name),
	patronym = COALESCE($3, patronym),
	gender = COALESCE($4, gender),
	birthday = COALESCE($5, birthday)
	WHERE id = $6`
	res, err := sr.db.ExecContext(ctx, query, userFilter.Surname, userFilter.Name, userFilter.Patronym, userFilter.Gender, userFilter.Birthday, id)
	if err != nil {
		return fmt.Errorf("failing update row in database: %w", err)
	}
	if count, _ := res.RowsAffected(); count == 0 {
		return fmt.Errorf("failing delete row in database: %w", ErrEntityNotExist)
	}
	return nil
}
func (sr *UserSQLRepository) FindUsers(ctx context.Context, userFilter UserFilter) ([]User, error) {
	query := `SELECT id, surname, name, patronym, gender, birthday FROM users
	WHERE ($1 IS NULL OR surname = $1)
	AND ($2 IS NULL OR name = $2)
	AND ($3 IS NULL OR patronym = $3)
	AND ($4 IS NULL OR gender = $4)
	AND ($5 IS NULL OR birthday = $5)`
	rows, err := sr.db.QueryContext(ctx, query, userFilter.Surname, userFilter.Name, userFilter.Patronym, userFilter.Gender, userFilter.Birthday)
	if err != nil {
		return nil, fmt.Errorf("failing select rows from database: %w", err)
	}
	defer rows.Close()
	users := make([]User, 0, 50)
	for rows.Next() {
		user := new(User)
		err = rows.Scan(&user.ID, &user.Surname, &user.Name, &user.Patronym, &user.Gender, &user.Birthday)
		if err != nil {
			return nil, fmt.Errorf("failing scan row from database: %w", err)
		}
		users = append(users, *user)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("row iteration error: %w", rows.Err())
	}
	return users, nil
}
