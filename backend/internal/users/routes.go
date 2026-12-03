package users

import (
	"net/http"

	"gorm.io/gorm"
)

func RegisterRoutes(mux *http.ServeMux, prefix string, db *gorm.DB) {
	mux.HandleFunc("POST "+prefix+"/users", CreateUserHandler(db))
	mux.HandleFunc("GET "+prefix+"/users", GetAllUsersHandler(db))
	mux.HandleFunc("PATCH "+prefix+"/users/{id}", UpdateUserHandler(db))
	mux.HandleFunc("DELETE "+prefix+"/users/{id}", DeleteUserHandler(db))
}
