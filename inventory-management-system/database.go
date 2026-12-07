package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() error {
	dsn := os.Getenv("DB_DSN")
if dsn == "" {
    dsn = "root:@tcp(127.0.0.1:3306)/inventory_db?parseTime=true"
}

	var err error

	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		return err
	}

	err = DB.Ping()
	if err != nil {
		return fmt.Errorf("gagal menghubungkan MySQL: %w", err)
	}

	fmt.Println("Berhasil terhubung ke MySQL!")

	return nil
}
