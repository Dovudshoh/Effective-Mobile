package repository

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// NewPostgresDB создает подключение к базе
func NewPostgresDB(host, port, user, password, dbname, sslmode string) (*sqlx.DB, error) {
	// Формируем строку подключения (DSN)
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)

	// Открываем соединение
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	// Проверяем, что база реально доступна
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}
