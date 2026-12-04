package courses

import (
	"backend/shared"
	"errors"
	"net/http"

	"gorm.io/gorm"
)

// fail writes the HTTP error that matches a service error.
func fail(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		http.Error(w, "course type does not exist", http.StatusBadRequest)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

// ---- course types ----

func CreateCourseTypeHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateCourseTypeRequest
		if !shared.Decode(w, r, &req) {
			return
		}
		if req.Description == "" {
			http.Error(w, "description is required", http.StatusBadRequest)
			return
		}
		courseType, err := createCourseType(db, req)
		if err != nil {
			fail(w, err, "Failed to create course type")
			return
		}
		shared.JSON(w, http.StatusCreated, toCourseTypeResponse(*courseType))
	}
}

func GetAllCourseTypesHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseTypes, err := getAllCourseTypes(db)
		if err != nil {
			fail(w, err, "Failed to get course types")
			return
		}
		response := make([]CourseTypeResponse, 0, len(courseTypes))
		for _, courseType := range courseTypes {
			response = append(response, toCourseTypeResponse(courseType))
		}
		shared.JSON(w, http.StatusOK, response)
	}
}

func GetCourseTypeHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := shared.PathID(w, r)
		if !ok {
			return
		}
		courseType, err := getCourseType(db, id)
		if err != nil {
			fail(w, err, "Failed to get course type")
			return
		}
		shared.JSON(w, http.StatusOK, toCourseTypeResponse(*courseType))
	}
}

func UpdateCourseTypeHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := shared.PathID(w, r)
		if !ok {
			return
		}
		var req UpdateCourseTypeRequest
		if !shared.Decode(w, r, &req) {
			return
		}
		if req.Description != nil && *req.Description == "" {
			http.Error(w, "description cannot be empty", http.StatusBadRequest)
			return
		}
		courseType, err := updateCourseType(db, id, req)
		if err != nil {
			fail(w, err, "Failed to update course type")
			return
		}
		shared.JSON(w, http.StatusOK, toCourseTypeResponse(*courseType))
	}
}

func DeleteCourseTypeHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := shared.PathID(w, r)
		if !ok {
			return
		}
		if err := deleteCourseType(db, id); err != nil {
			if errors.Is(err, gorm.ErrForeignKeyViolated) {
				http.Error(w, "course type still has courses", http.StatusConflict)
				return
			}
			fail(w, err, "Failed to delete course type")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ---- courses ----

func CreateCourseHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateCourseRequest
		if !shared.Decode(w, r, &req) {
			return
		}
		if req.Name == "" || req.CourseTypeID == 0 {
			http.Error(w, "name and course_type_id are required", http.StatusBadRequest)
			return
		}
		course, err := createCourse(db, req)
		if err != nil {
			fail(w, err, "Failed to create course")
			return
		}
		shared.JSON(w, http.StatusCreated, toCourseResponse(*course))
	}
}

func GetAllCoursesHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courses, err := getAllCourses(db)
		if err != nil {
			fail(w, err, "Failed to get courses")
			return
		}
		response := make([]CourseResponse, 0, len(courses))
		for _, course := range courses {
			response = append(response, toCourseResponse(course))
		}
		shared.JSON(w, http.StatusOK, response)
	}
}

func GetCourseHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := shared.PathID(w, r)
		if !ok {
			return
		}
		course, err := getCourse(db, id)
		if err != nil {
			fail(w, err, "Failed to get course")
			return
		}
		shared.JSON(w, http.StatusOK, toCourseResponse(*course))
	}
}

func UpdateCourseHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := shared.PathID(w, r)
		if !ok {
			return
		}
		var req UpdateCourseRequest
		if !shared.Decode(w, r, &req) {
			return
		}
		if (req.Name != nil && *req.Name == "") || (req.CourseTypeID != nil && *req.CourseTypeID == 0) {
			http.Error(w, "name and course_type_id cannot be empty", http.StatusBadRequest)
			return
		}
		course, err := updateCourse(db, id, req)
		if err != nil {
			fail(w, err, "Failed to update course")
			return
		}
		shared.JSON(w, http.StatusOK, toCourseResponse(*course))
	}
}

func DeleteCourseHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := shared.PathID(w, r)
		if !ok {
			return
		}
		if err := deleteCourse(db, id); err != nil {
			if errors.Is(err, gorm.ErrForeignKeyViolated) {
				http.Error(w, "course still has enrollments", http.StatusConflict)
				return
			}
			fail(w, err, "Failed to delete course")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
