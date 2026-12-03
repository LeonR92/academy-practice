package integration

import (
	"fmt"
	"testing"
)

// createUser is a seed helper: it creates a user through the API and returns its id.
func createUser(c *client, name, email string) int {
	c.t.Helper()
	r := c.expect(c.post("/users", map[string]any{"name": name, "email": email}), 201)
	return int(r.Obj()["id"].(float64))
}

func userPath(id int) string { return fmt.Sprintf("/users/%d", id) }

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name string
		body any
		want int
	}{
		{"valid", `{"name":"Ann","email":"ann@x.com","dob":"2000-01-01"}`, 201},
		{"missing email", `{"name":"Ann"}`, 400},
		{"missing name", `{"email":"ann@x.com"}`, 400},
		{"bad json", `{`, 400},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newClient(t)
			c.expect(c.post("/users", tc.body), tc.want)
		})
	}
}

func TestCreateUserResponse(t *testing.T) {
	c := newClient(t)
	u := c.expect(c.post("/users", `{"name":"Ann","email":"ann@x.com","dob":"2000-01-01"}`), 201).Obj()

	if u["name"] != "Ann" || u["email"] != "ann@x.com" || u["dob"] != "2000-01-01" {
		t.Errorf("unexpected body: %v", u)
	}
	if u["is_active"] != true {
		t.Errorf("new user should be active, got %v", u["is_active"])
	}
}

func TestCreateUserDuplicateEmail(t *testing.T) {
	c := newClient(t)
	createUser(c, "Ann", "ann@x.com")
	c.expect(c.post("/users", `{"name":"Other","email":"ann@x.com"}`), 409)
}

func TestListUsers(t *testing.T) {
	c := newClient(t)

	if got := c.expect(c.get("/users"), 200).List(); len(got) != 0 {
		t.Fatalf("empty db: got %d users", len(got))
	}

	createUser(c, "Ann", "ann@x.com")
	createUser(c, "Bob", "bob@x.com")
	if got := c.expect(c.get("/users"), 200).List(); len(got) != 2 {
		t.Fatalf("got %d users, want 2", len(got))
	}
}

func TestUpdateUser(t *testing.T) {
	c := newClient(t)
	id := createUser(c, "Ann", "ann@x.com")

	u := c.expect(c.patch(userPath(id), `{"name":"Ann B"}`), 200).Obj()
	if u["name"] != "Ann B" || u["email"] != "ann@x.com" {
		t.Errorf("partial update should only change name: %v", u)
	}
}

func TestUpdateUserAllFields(t *testing.T) {
	c := newClient(t)
	id := createUser(c, "Ann", "ann@x.com")

	u := c.expect(c.patch(userPath(id), `{"name":"Zed","email":"zed@x.com","dob":"1999-12-31"}`), 200).Obj()
	if u["name"] != "Zed" || u["email"] != "zed@x.com" || u["dob"] != "1999-12-31" {
		t.Errorf("fields not updated: %v", u)
	}

	// An empty patch changes nothing.
	same := c.expect(c.patch(userPath(id), `{}`), 200).Obj()
	if same["name"] != "Zed" || same["dob"] != "1999-12-31" {
		t.Errorf("empty patch altered the user: %v", same)
	}
}

func TestUpdateUserDeactivatePersists(t *testing.T) {
	c := newClient(t)
	id := createUser(c, "Ann", "ann@x.com")

	c.expect(c.patch(userPath(id), `{"is_active":false}`), 200)

	list := c.expect(c.get("/users"), 200).List()
	if list[0].(map[string]any)["is_active"] != false {
		t.Errorf("is_active was not saved: %v", list[0])
	}
}

func TestUpdateUserErrors(t *testing.T) {
	c := newClient(t)
	id := createUser(c, "Ann", "ann@x.com")
	createUser(c, "Bob", "bob@x.com")

	tests := []struct {
		name, path, body string
		want             int
	}{
		{"email taken", userPath(id), `{"email":"bob@x.com"}`, 409},
		{"empty name", userPath(id), `{"name":""}`, 400},
		{"bad json", userPath(id), `{`, 400},
		{"unknown id", userPath(999), `{"name":"Zed"}`, 404},
		{"non-numeric id", "/users/abc", `{}`, 400},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c.expect(c.patch(tc.path, tc.body), tc.want)
		})
	}
}

func TestDeleteUser(t *testing.T) {
	c := newClient(t)
	id := createUser(c, "Ann", "ann@x.com")

	c.expect(c.delete(userPath(id)), 204)
	c.expect(c.delete(userPath(id)), 404) // already gone
	if got := c.expect(c.get("/users"), 200).List(); len(got) != 0 {
		t.Errorf("user still listed after delete: %v", got)
	}
}

func TestDeleteUserBadID(t *testing.T) {
	c := newClient(t)
	c.expect(c.delete("/users/abc"), 400)
}
