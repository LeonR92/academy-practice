package users

import (
	"backend/shared"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

// fail writes the HTTP error that matches a service error.
func fail(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrEmailTaken):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

func pathID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return 0, false
	}
	return uint(id), true
}

func CreateUserHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		if req.Name == "" || req.Email == "" {
			http.Error(w, "name and email are required", http.StatusBadRequest)
			return
		}

		user, err := createUser(db, req)
		if err != nil {
			fail(w, err, "Failed to create user")
			return
		}
		shared.JSON(w, http.StatusCreated, toResponse(*user))
	}
}

func GetAllUsersHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users, err := getAllUsers(db)
		if err != nil {
			fail(w, err, "Failed to get users")
			return
		}

		res := make([]UserResponse, 0, len(users))
		for _, u := range users {
			res = append(res, toResponse(u))
		}
		shared.JSON(w, http.StatusOK, res)
	}
}

func UpdateUserHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		var req UpdateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		if (req.Name != nil && *req.Name == "") || (req.Email != nil && *req.Email == "") {
			http.Error(w, "name and email cannot be empty", http.StatusBadRequest)
			return
		}

		user, err := updateUser(db, id, req)
		if err != nil {
			fail(w, err, "Failed to update user")
			return
		}
		shared.JSON(w, http.StatusOK, toResponse(*user))
	}
}

func DeleteUserHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		if err := deleteUser(db, id); err != nil {
			fail(w, err, "Failed to delete user")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
