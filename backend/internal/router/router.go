// Package router builds the HTTP router. It lives outside package main
// so that integration tests can import it.
package router

import (
	"backend/internal/courses"
	"backend/internal/enrollments"
	"backend/internal/users"
	"backend/shared"
	"net/http"

	"gorm.io/gorm"
)

// APIPrefix is the single place the URL prefix is defined.
const APIPrefix = "/api/academy"

func healthHandler(w http.ResponseWriter, r *http.Request) {
	shared.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// NewRouter mounts every endpoint under APIPrefix.
func NewRouter(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET "+APIPrefix+"/health", healthHandler)
	users.RegisterRoutes(mux, APIPrefix, db)
	courses.RegisterRoutes(mux, APIPrefix, db)
	enrollments.RegisterRoutes(mux, APIPrefix, db)

	return mux
}
