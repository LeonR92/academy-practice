package enrollments

import "gorm.io/gorm"

// Services return raw errors; handlers decide the HTTP status.

func createEnrollment(db *gorm.DB, req CreateEnrollmentRequest) (*Enrollment, error) {
	enrollment := Enrollment{UserID: req.UserID, CourseID: req.CourseID}
	if err := db.Create(&enrollment).Error; err != nil {
		return nil, err
	}
	return &enrollment, nil
}

// getAllEnrollments lists enrollments; a zero userID or courseID means "any".
func getAllEnrollments(db *gorm.DB, userID, courseID uint) ([]Enrollment, error) {
	query := db
	if userID != 0 {
		query = query.Where("user_id = ?", userID)
	}
	if courseID != 0 {
		query = query.Where("course_id = ?", courseID)
	}

	var enrollments []Enrollment
	if err := query.Find(&enrollments).Error; err != nil {
		return nil, err
	}
	return enrollments, nil
}

func deleteEnrollment(db *gorm.DB, id uint) error {
	result := db.Delete(&Enrollment{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
