package courses

type CreateCourseTypeRequest struct {
	Description string `json:"description"`
}

type UpdateCourseTypeRequest struct {
	Description *string `json:"description"`
}

type CourseTypeResponse struct {
	ID          uint   `json:"id"`
	Description string `json:"description"`
}

func toCourseTypeResponse(courseType CourseType) CourseTypeResponse {
	return CourseTypeResponse{ID: courseType.ID, Description: courseType.Description}
}

// ---- courses ----

type CreateCourseRequest struct {
	Name         string `json:"name"`
	CourseTypeID uint   `json:"course_type_id"`
}

// UpdateCourseRequest: omitted fields are left unchanged.
type UpdateCourseRequest struct {
	Name         *string `json:"name"`
	CourseTypeID *uint   `json:"course_type_id"`
}

type CourseResponse struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	CourseTypeID uint   `json:"course_type_id"`
}

func toCourseResponse(course Course) CourseResponse {
	return CourseResponse{ID: course.ID, Name: course.Name, CourseTypeID: course.CourseTypeID}
}
