package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"user_managment_api/internal/model"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgreSQLRepository struct {
	db           *sql.DB
	databasePath string
}

func (psr *PostgreSQLRepository) InitStorage() (err error) {
	psr.db, err = sql.Open("pgx", psr.databasePath)
	if err != nil {
		err = fmt.Errorf("can not open db: %w", ErrEntityNotExist)
	}
	return
}
func CreateRow(ctx context.Context, entity Entity) error {
	return nil
}
func GetRow(ctx context.Context, id int) (Entity, error) {
	return nil, nil
}
func DeleteRow(ctx context.Context, id int) error {
	return nil
}
func UpdateRow(ctx context.Context, entity Entity) error {
	return nil
}
func FindRow(ctx context.Context, entityFilter model.EntityFilter) ([]Entity, error) {
	return nil, nil
}
