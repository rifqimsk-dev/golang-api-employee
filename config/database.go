package config

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDB() {
	var err error

	DB, err = sql.Open(
		"mysql",
		"root:@tcp(127.0.0.1:3306)/db_employee",
	)
	if err != nil {
		log.Fatal(err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("DB ERROR:", err)
	}

	log.Println("Database connected")
}
