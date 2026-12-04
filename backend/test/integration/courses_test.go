package integration

import (
	"fmt"
	"testing"
)

func createCourseType(c *client, desc string) int {
	c.t.Helper()
	return c.create("/course-types", map[string]any{"description": desc})
}

func createCourse(c *client, name string, typeID int) int {
	c.t.Helper()
	return c.create("/courses", map[string]any{"name": name, "course_type_id": typeID})
}

func TestCourseTypeCRUD(t *testing.T) {
	c := newClient(t)

	c.expect(c.post("/course-types", `{}`), 400)
	id := createCourseType(c, "Workshop")
	path := fmt.Sprintf("/course-types/%d", id)

	if got := c.expect(c.get(path), 200).Obj()["description"]; got != "Workshop" {
		t.Errorf("description = %v", got)
	}
	c.expect(c.patch(path, `{"description":""}`), 400)
	if got := c.expect(c.patch(path, `{"description":"Seminar"}`), 200).Obj()["description"]; got != "Seminar" {
		t.Errorf("description after patch = %v", got)
	}
	if got := c.expect(c.get("/course-types"), 200).List(); len(got) != 1 {
		t.Errorf("list len = %d", len(got))
	}

	c.expect(c.delete(path), 204)
	c.expect(c.get(path), 404)
	c.expect(c.delete(path), 404)
	c.expect(c.get("/course-types/abc"), 400)
}

func TestCourseCRUD(t *testing.T) {
	c := newClient(t)
	typeID := createCourseType(c, "Workshop")

	c.expect(c.post("/courses", `{"name":"Go"}`), 400)
	c.expect(c.post("/courses", map[string]any{"course_type_id": typeID}), 400) // name missing
	c.expect(c.post("/courses", map[string]any{"name": "Go", "course_type_id": 999}), 400)

	id := createCourse(c, "Go", typeID)
	path := fmt.Sprintf("/courses/%d", id)

	got := c.expect(c.get(path), 200).Obj()
	if got["name"] != "Go" || int(got["course_type_id"].(float64)) != typeID {
		t.Errorf("unexpected body: %v", got)
	}

	if got := c.expect(c.patch(path, `{"name":"Rust"}`), 200).Obj()["name"]; got != "Rust" {
		t.Errorf("name after patch = %v", got)
	}
	otherType := createCourseType(c, "Seminar")
	moved := c.expect(c.patch(path, map[string]any{"course_type_id": otherType}), 200).Obj()
	if int(moved["course_type_id"].(float64)) != otherType {
		t.Errorf("course_type_id not updated: %v", moved)
	}
	c.expect(c.patch(path, `{"course_type_id":999}`), 400)
	c.expect(c.patch(path, `{"name":""}`), 400)
	c.expect(c.patch(path, `{"course_type_id":0}`), 400)
	if got := c.expect(c.get(path), 200).Obj()["name"]; got != "Rust" {
		t.Errorf("rejected patches changed the course: name = %v", got)
	}
	c.expect(c.patch("/courses/999", `{"name":"x"}`), 404)

	if got := c.expect(c.get("/courses"), 200).List(); len(got) != 1 {
		t.Errorf("list len = %d", len(got))
	}

	c.expect(c.delete(path), 204)
	c.expect(c.get(path), 404)
}

func TestDeleteCourseTypeInUse(t *testing.T) {
	c := newClient(t)
	typeID := createCourseType(c, "Workshop")
	courseID := createCourse(c, "Go", typeID)

	typePath := fmt.Sprintf("/course-types/%d", typeID)
	c.expect(c.delete(typePath), 409)

	c.expect(c.delete(fmt.Sprintf("/courses/%d", courseID)), 204)
	c.expect(c.delete(typePath), 204)
}
