package main

import (
	"go-sqlite/db"
	"log"
)

func main() {
	database, err := db.New(db.Config{
		Path: "db/app.db",
	})
	if err != nil {
		log.Fatalln("Database connection error:", err)
	}
	if err := database.Close(); err != nil {
		log.Fatalln("Database close error:", err)
	}
}
