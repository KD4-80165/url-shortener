package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		App.DBUser,
		App.DBPass,
		App.DBHost,
		App.DBPort,
		App.DBName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to open DB connection", err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatal("Failed to ping DB", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)

	DB = db
	fmt.Println("MYSQL connected successfully")
}
