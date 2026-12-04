package users

import (
	"backend/shared"
	"errors"
	"net/http"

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

func CreateUserHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateUserRequest
		if !shared.Decode(w, r, &req) {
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
		id, ok := shared.PathID(w, r)
		if !ok {
			return
		}
		var req UpdateUserRequest
		if !shared.Decode(w, r, &req) {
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
		id, ok := shared.PathID(w, r)
		if !ok {
			return
		}
		if err := deleteUser(db, id); err != nil {
			if errors.Is(err, gorm.ErrForeignKeyViolated) {
				http.Error(w, "user still has enrollments", http.StatusConflict)
				return
			}
			fail(w, err, "Failed to delete user")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
