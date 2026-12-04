package enrollments

import "time"

// Enrollment links a user to a course. It holds IDs only, so this package
// does not import users or courses; the foreign keys check they exist.
type Enrollment struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null"`
	CourseID  uint      `gorm:"not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}
