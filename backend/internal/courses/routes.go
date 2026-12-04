package courses

import (
	"net/http"

	"gorm.io/gorm"
)

func RegisterRoutes(mux *http.ServeMux, prefix string, db *gorm.DB) {
	mux.HandleFunc("POST "+prefix+"/course-types", CreateCourseTypeHandler(db))
	mux.HandleFunc("GET "+prefix+"/course-types", GetAllCourseTypesHandler(db))
	mux.HandleFunc("GET "+prefix+"/course-types/{id}", GetCourseTypeHandler(db))
	mux.HandleFunc("PATCH "+prefix+"/course-types/{id}", UpdateCourseTypeHandler(db))
	mux.HandleFunc("DELETE "+prefix+"/course-types/{id}", DeleteCourseTypeHandler(db))

	mux.HandleFunc("POST "+prefix+"/courses", CreateCourseHandler(db))
	mux.HandleFunc("GET "+prefix+"/courses", GetAllCoursesHandler(db))
	mux.HandleFunc("GET "+prefix+"/courses/{id}", GetCourseHandler(db))
	mux.HandleFunc("PATCH "+prefix+"/courses/{id}", UpdateCourseHandler(db))
	mux.HandleFunc("DELETE "+prefix+"/courses/{id}", DeleteCourseHandler(db))
}
