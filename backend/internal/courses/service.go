package courses

import (
	"gorm.io/gorm"
)

// Services return raw errors; handlers decide the HTTP status
// (gorm.ErrRecordNotFound, gorm.ErrForeignKeyViolated, ...).

// ---- course types ----

func createCourseType(db *gorm.DB, req CreateCourseTypeRequest) (*CourseType, error) {
	courseType := CourseType{Description: req.Description}
	if err := db.Create(&courseType).Error; err != nil {
		return nil, err
	}
	return &courseType, nil
}

func getCourseType(db *gorm.DB, id uint) (*CourseType, error) {
	var courseType CourseType
	if err := db.First(&courseType, id).Error; err != nil {
		return nil, err
	}
	return &courseType, nil
}

func getAllCourseTypes(db *gorm.DB) ([]CourseType, error) {
	var courseTypes []CourseType
	if err := db.Find(&courseTypes).Error; err != nil {
		return nil, err
	}
	return courseTypes, nil
}

func updateCourseType(db *gorm.DB, id uint, req UpdateCourseTypeRequest) (*CourseType, error) {
	courseType, err := getCourseType(db, id)
	if err != nil {
		return nil, err
	}
	if req.Description != nil {
		if err := db.Model(courseType).Update("description", *req.Description).Error; err != nil {
			return nil, err
		}
	}
	return courseType, nil
}

func deleteCourseType(db *gorm.DB, id uint) error {
	result := db.Delete(&CourseType{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// ---- courses ----

func createCourse(db *gorm.DB, req CreateCourseRequest) (*Course, error) {
	course := Course{Name: req.Name, CourseTypeID: req.CourseTypeID}
	if err := db.Create(&course).Error; err != nil {
		return nil, err
	}
	return &course, nil
}

func getCourse(db *gorm.DB, id uint) (*Course, error) {
	var course Course
	if err := db.First(&course, id).Error; err != nil {
		return nil, err
	}
	return &course, nil
}

func getAllCourses(db *gorm.DB) ([]Course, error) {
	var courses []Course
	if err := db.Find(&courses).Error; err != nil {
		return nil, err
	}
	return courses, nil
}

func updateCourse(db *gorm.DB, id uint, req UpdateCourseRequest) (*Course, error) {
	course, err := getCourse(db, id)
	if err != nil {
		return nil, err
	}

	changes := map[string]any{}
	if req.Name != nil {
		changes["name"] = *req.Name
	}
	if req.CourseTypeID != nil {
		changes["course_type_id"] = *req.CourseTypeID
	}
	if len(changes) == 0 {
		return course, nil
	}

	if err := db.Model(course).Updates(changes).Error; err != nil {
		return nil, err
	}
	return course, nil
}

func deleteCourse(db *gorm.DB, id uint) error {
	result := db.Delete(&Course{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
