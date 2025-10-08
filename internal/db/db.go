package db

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)


// Connect tạo kết nối mới tới database và trả về *sql.DB
func Connect(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("mysql", databaseURL)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
