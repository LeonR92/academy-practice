package users

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	DOB   string `json:"dob"`
}

// UpdateUserRequest: omitted fields are left unchanged.
type UpdateUserRequest struct {
	Name     *string `json:"name"`
	Email    *string `json:"email"`
	DOB      *string `json:"dob"`
	IsActive *bool   `json:"is_active"`
}

type UserResponse struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	DOB      string `json:"dob"`
	IsActive bool   `json:"is_active"`
}

func toResponse(user User) UserResponse {
	return UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		DOB:      user.DOB,
		IsActive: user.IsActive,
	}
}
