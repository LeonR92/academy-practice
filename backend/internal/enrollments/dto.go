package enrollments

type CreateEnrollmentRequest struct {
	UserID   uint `json:"user_id"`
	CourseID uint `json:"course_id"`
}

type EnrollmentResponse struct {
	ID       uint `json:"id"`
	UserID   uint `json:"user_id"`
	CourseID uint `json:"course_id"`
}

func toEnrollmentResponse(enrollment Enrollment) EnrollmentResponse {
	return EnrollmentResponse{ID: enrollment.ID, UserID: enrollment.UserID, CourseID: enrollment.CourseID}
}
