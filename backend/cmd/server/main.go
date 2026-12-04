package main

import (
	"backend/internal/router"
	"backend/internal/web"
	"backend/migrations"
	database "backend/shared"
	"log"
	"net/http"
	"os"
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

	if err := migrations.Up(sqlDB); err != nil {
		log.Fatal("Migration failed: ", err)
	}

	addr := ":8080"
	if v := os.Getenv("ADDR"); v != "" {
		addr = v
	}

	// API under /api/, everything else is the embedded frontend.
	root := http.NewServeMux()
	root.Handle("/api/", router.NewRouter(db))
	root.Handle("/", web.Handler())

	log.Println("Server running on", addr)
	if err := http.ListenAndServe(addr, root); err != nil {
		log.Println(err)
	}
}
