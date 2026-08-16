package db

import (
	"database/sql"
	"time"
)

func GetConnection(adapter, dsn string) (*sql.DB, error) {
	db, err := sql.Open(adapter, dsn)

	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
