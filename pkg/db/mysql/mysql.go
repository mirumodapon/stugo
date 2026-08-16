package mysql

import (
	"stugo/pkg/db"
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
)

type GetMysqlConnectionArgs struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
}

func GetMysqlConnection(config GetMysqlConnectionArgs) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		config.User, config.Password, config.Host, config.Port, config.Name,
	)

	return db.GetConnection("mysql", dsn)
}
