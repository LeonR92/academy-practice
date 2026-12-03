package users

import (
	"errors"

	"gorm.io/gorm"
)

var (
	ErrNotFound   = errors.New("user not found")
	ErrEmailTaken = errors.New("email already in use")
)

func mapErr(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrEmailTaken
	}
	return err
}

func createUser(db *gorm.DB, req CreateUserRequest) (*User, error) {
	user := User{Name: req.Name, Email: req.Email, DOB: req.DOB}
	if err := db.Create(&user).Error; err != nil {
		return nil, mapErr(err)
	}
	return &user, nil
}

func getUser(db *gorm.DB, id uint) (*User, error) {
	var user User
	if err := db.First(&user, id).Error; err != nil {
		return nil, mapErr(err)
	}
	return &user, nil
}

func updateUser(db *gorm.DB, id uint, req UpdateUserRequest) (*User, error) {
	user, err := getUser(db, id)
	if err != nil {
		return nil, err
	}

	// A map (not a struct) so false and "" are written too.
	changes := map[string]any{}
	if req.Name != nil {
		changes["name"] = *req.Name
	}
	if req.Email != nil {
		changes["email"] = *req.Email
	}
	if req.DOB != nil {
		changes["dob"] = *req.DOB
	}
	if req.IsActive != nil {
		changes["is_active"] = *req.IsActive
	}
	if len(changes) == 0 {
		return user, nil
	}

	if err := db.Model(user).Updates(changes).Error; err != nil {
		return nil, mapErr(err)
	}
	return user, nil
}

func getAllUsers(db *gorm.DB) ([]User, error) {
	var users []User
	if err := db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func deleteUser(db *gorm.DB, id uint) error {
	res := db.Delete(&User{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
