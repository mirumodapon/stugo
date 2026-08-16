package database

import (
	"database/sql"
	"stugo/internal/config"
	"stugo/pkg/db/mysql"
)

type Database struct {
	Db *sql.DB
}

func NewDatabase(cfg *config.DBConfig) (*Database, error) {
	db, err := mysql.GetMysqlConnection(mysql.GetMysqlConnectionArgs{
		Host:     cfg.Host,
		Port:     cfg.Port,
		User:     cfg.User,
		Password: cfg.Password,
		Name:     cfg.Name,
	})

	if err != nil {
		return nil, err
	}

	return &Database{
		Db: db,
	}, nil
}

func (db *Database) Close() error {
	return db.Db.Close()
}

func (db *Database) Ping() error {
	return db.Db.Ping()
}
