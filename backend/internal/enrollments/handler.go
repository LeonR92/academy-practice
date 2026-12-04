package enrollments

import (
	"backend/shared"
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

// fail writes the HTTP error that matches a service error.
func fail(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		http.Error(w, "user or course does not exist", http.StatusBadRequest)
	case errors.Is(err, gorm.ErrDuplicatedKey):
		http.Error(w, "user is already enrolled in this course", http.StatusConflict)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

// queryID reads an optional numeric query parameter (0 when absent).
func queryID(w http.ResponseWriter, r *http.Request, name string) (uint, bool) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return 0, true
	}
	id, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		http.Error(w, "Invalid "+name, http.StatusBadRequest)
		return 0, false
	}
	return uint(id), true
}

func CreateEnrollmentHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateEnrollmentRequest
		if !shared.Decode(w, r, &req) {
			return
		}
		if req.UserID == 0 || req.CourseID == 0 {
			http.Error(w, "user_id and course_id are required", http.StatusBadRequest)
			return
		}
		enrollment, err := createEnrollment(db, req)
		if err != nil {
			fail(w, err, "Failed to create enrollment")
			return
		}
		shared.JSON(w, http.StatusCreated, toEnrollmentResponse(*enrollment))
	}
}

func GetAllEnrollmentsHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := queryID(w, r, "user_id")
		if !ok {
			return
		}
		courseID, ok := queryID(w, r, "course_id")
		if !ok {
			return
		}
		enrollments, err := getAllEnrollments(db, userID, courseID)
		if err != nil {
			fail(w, err, "Failed to get enrollments")
			return
		}
		response := make([]EnrollmentResponse, 0, len(enrollments))
		for _, enrollment := range enrollments {
			response = append(response, toEnrollmentResponse(enrollment))
		}
		shared.JSON(w, http.StatusOK, response)
	}
}

func DeleteEnrollmentHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := shared.PathID(w, r)
		if !ok {
			return
		}
		if err := deleteEnrollment(db, id); err != nil {
			fail(w, err, "Failed to delete enrollment")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
