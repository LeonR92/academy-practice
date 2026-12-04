package courses

import "time"

type CourseType struct {
	ID          uint     `gorm:"primaryKey"`
	Description string   `gorm:"not null"`
	Courses     []Course `gorm:"foreignKey:CourseTypeID"`
}

type Course struct {
	ID           uint       `gorm:"primaryKey"`
	Name         string     `gorm:"not null"`
	CourseTypeID uint       `gorm:"not null"`
	CourseType   CourseType `gorm:"foreignKey:CourseTypeID"`
	CreatedAt    time.Time  `gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime"`
}
