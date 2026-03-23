package main

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func InitDB() {

	var err error

	db, err = sql.Open(
		"mysql",
		"root:root@tcp(127.0.0.1:3306)/village",
	)

	if err != nil {

		log.Fatal("DB connection error:", err)
	}

	err = db.Ping()

	if err != nil {

		log.Fatal("DB ping error:", err)
	}

	log.Println("DB connected")
}
