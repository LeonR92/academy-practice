package main

import (
	"backend/internal/server"
	database "backend/shared"
	"log"
	"net/http"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	if err := db.AutoMigrate(server.Models...); err != nil {
		log.Fatal("Migration failed: ", err)
	}

	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", server.NewRouter(db)); err != nil {
		log.Println(err)
	}
}
