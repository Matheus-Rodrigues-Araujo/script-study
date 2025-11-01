package db

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

func NewTransaction(ctx context.Context) (*sql.Tx, error) {
	db, err := sql.Open("postgres", "postgres://postgres:root@localhost/aureon-db?sslmode=disable")
	if err != nil {
		return nil, err
	}
	return db.BeginTx(ctx, nil)
}
