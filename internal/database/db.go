package database

import (
	"context"
	"database/sql"
	"fmt"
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

func (db *Database) Ping(ctx context.Context) error {
	return db.Db.PingContext(ctx)
}

func (db *Database) WithTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := db.Db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx err: %v, rb err: %v", err, rbErr)
		}

		return err
	}

	return tx.Commit()
}
