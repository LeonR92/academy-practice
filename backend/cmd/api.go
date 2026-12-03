package main

import (
	"backend/internal/users"
	database "backend/shared"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"gorm.io/gorm"
)

const apiPrefix = "/api/academy"

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func newRouter(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()

	route := func(pattern string, h http.HandlerFunc) {
		method, path, _ := strings.Cut(pattern, " ")
		mux.HandleFunc(method+" "+apiPrefix+path, h)
	}

	route("GET /health", healthHandler)
	users.RegisterRoutes(mux, apiPrefix, db)

	return mux
}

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
	if err := db.AutoMigrate(models...); err != nil {
		log.Fatal("Migration failed: ", err)
	}
	log.Println("Database connected")
	log.Println("Server Running")
	if err := http.ListenAndServe(":8080", newRouter(db)); err != nil {
		log.Println(err)
	}
}
