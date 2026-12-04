package integration

import (
	"fmt"
	"strings"
	"testing"
)

func enroll(c *client, userID, courseID int) int {
	c.t.Helper()
	return c.create("/enrollments", map[string]any{"user_id": userID, "course_id": courseID})
}

// seed creates one user and one course (with its type) and returns their ids.
func seed(c *client) (userID, courseID int) {
	c.t.Helper()
	userID = createUser(c, "Ann", "ann@x.com")
	courseID = createCourse(c, "Go", createCourseType(c, "Workshop"))
	return userID, courseID
}

func TestCreateEnrollment(t *testing.T) {
	c := newClient(t)
	userID, courseID := seed(c)

	r := c.expect(c.post("/enrollments", map[string]any{"user_id": userID, "course_id": courseID}), 201).Obj()
	if int(r["user_id"].(float64)) != userID || int(r["course_id"].(float64)) != courseID {
		t.Errorf("unexpected body: %v", r)
	}
}

func TestCreateEnrollmentErrors(t *testing.T) {
	c := newClient(t)
	userID, courseID := seed(c)
	enroll(c, userID, courseID)

	tests := []struct {
		name string
		body any
		want int
	}{
		{"duplicate", map[string]any{"user_id": userID, "course_id": courseID}, 409},
		{"unknown user", map[string]any{"user_id": 999, "course_id": courseID}, 400},
		{"unknown course", map[string]any{"user_id": userID, "course_id": 999}, 400},
		{"missing user", map[string]any{"course_id": courseID}, 400},
		{"missing course", map[string]any{"user_id": userID}, 400},
		{"bad json", `{`, 400},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c.expect(c.post("/enrollments", tc.body), tc.want)
		})
	}
}

func TestListEnrollmentsFilters(t *testing.T) {
	c := newClient(t)
	ann := createUser(c, "Ann", "ann@x.com")
	bob := createUser(c, "Bob", "bob@x.com")
	typeID := createCourseType(c, "Workshop")
	goCourse := createCourse(c, "Go", typeID)
	rustCourse := createCourse(c, "Rust", typeID)

	enroll(c, ann, goCourse)
	enroll(c, ann, rustCourse)
	enroll(c, bob, goCourse)

	tests := []struct {
		name  string
		query string
		want  int
	}{
		{"all", "", 3},
		{"by user", fmt.Sprintf("?user_id=%d", ann), 2},
		{"by course", fmt.Sprintf("?course_id=%d", goCourse), 2},
		{"by both", fmt.Sprintf("?user_id=%d&course_id=%d", bob, goCourse), 1},
		{"no match", "?user_id=999", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := c.expect(c.get("/enrollments"+tc.query), 200).List(); len(got) != tc.want {
				t.Errorf("got %d enrollments, want %d", len(got), tc.want)
			}
		})
	}

	c.expect(c.get("/enrollments?user_id=abc"), 400)
	c.expect(c.get("/enrollments?course_id=abc"), 400)
}

func TestDeleteEnrollment(t *testing.T) {
	c := newClient(t)
	userID, courseID := seed(c)
	id := enroll(c, userID, courseID)
	path := fmt.Sprintf("/enrollments/%d", id)

	c.expect(c.delete(path), 204)
	c.expect(c.delete(path), 404)
	c.expect(c.delete("/enrollments/abc"), 400)
	enroll(c, userID, courseID) // can enroll again after unenrolling
}

// Deleting a user or course that still has enrollments is refused with 409
// and removes nothing; after unenrolling, the delete goes through.
func TestDeleteBlockedByEnrollment(t *testing.T) {
	c := newClient(t)
	userID, courseID := seed(c)
	enrollmentID := enroll(c, userID, courseID)

	c.expect(c.delete(userPath(userID)), 409)
	c.expect(c.delete(fmt.Sprintf("/courses/%d", courseID)), 409)
	c.expect(c.get(fmt.Sprintf("/courses/%d", courseID)), 200)
	if got := c.expect(c.get("/users"), 200).List(); len(got) != 1 {
		t.Fatalf("user was removed despite 409")
	}

	c.expect(c.delete(fmt.Sprintf("/enrollments/%d", enrollmentID)), 204)
	c.expect(c.delete(userPath(userID)), 204)
	c.expect(c.delete(fmt.Sprintf("/courses/%d", courseID)), 204)
}

// Missing ids fail validation with 400. An unknown id also gives 400 (from the
// foreign key), so check the message to prove validation caught it first.
func TestCreateEnrollmentRequiresBothIDs(t *testing.T) {
	c := newClient(t)
	userID, courseID := seed(c)

	for name, body := range map[string]map[string]any{
		"user missing":   {"course_id": courseID},
		"course missing": {"user_id": userID},
	} {
		t.Run(name, func(t *testing.T) {
			r := c.expect(c.post("/enrollments", body), 400)
			if !strings.Contains(string(r.Body), "required") {
				t.Errorf("want validation error, got: %s", r.Body)
			}
		})
	}
}
