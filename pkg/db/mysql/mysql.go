package mysql

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/go-sql-driver/mysql"
	"stugo/pkg/db"
)

type GetMysqlConnectionArgs struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
}

func GetMysqlConnection(config GetMysqlConnectionArgs) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		config.User, config.Password, config.Host, config.Port, config.Name,
	)

	return db.GetConnection("mysql", dsn)
}

const (
	MYSQL_ERR_DUP uint16 = 1062
)

func IsDuplicationError(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == MYSQL_ERR_DUP
}
