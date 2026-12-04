package enrollments

import (
	"net/http"

	"gorm.io/gorm"
)

func RegisterRoutes(mux *http.ServeMux, prefix string, db *gorm.DB) {
	mux.HandleFunc("POST "+prefix+"/enrollments", CreateEnrollmentHandler(db))
	mux.HandleFunc("GET "+prefix+"/enrollments", GetAllEnrollmentsHandler(db))
	mux.HandleFunc("DELETE "+prefix+"/enrollments/{id}", DeleteEnrollmentHandler(db))
}
