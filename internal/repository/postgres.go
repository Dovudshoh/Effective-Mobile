package repository

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewPostgresDB(host, port, user, password, dbname, sslmode string) (*sqlx.DB, error) {

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)

	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}


	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}
