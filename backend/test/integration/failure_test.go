package integration

import (
	"strings"
	"testing"
)

// Failure injection: with the database down, every DB-backed route must
// answer 500 with a generic message, and must not leak driver details.
func TestDatabaseOutage(t *testing.T) {
	tests := []struct {
		name, method, path string
		body               any
	}{
		{"create", "POST", "/users", `{"name":"Ann","email":"ann@x.com"}`},
		{"list", "GET", "/users", nil},
		{"update", "PATCH", "/users/1", `{"name":"Zed"}`},
		{"delete", "DELETE", "/users/1", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := newClient(t)
			createUser(c, "Seed", "seed@x.com") // so id 1 exists before the outage
			c.breakDB()

			r := c.expect(c.do(tc.method, tc.path, tc.body), 500)

			body := strings.ToLower(string(r.Body))
			for _, leak := range []string{"sql", "database is closed", "gorm", "sqlite"} {
				if strings.Contains(body, leak) {
					t.Errorf("500 body leaks %q: %s", leak, r.Body)
				}
			}
		})
	}
}

// Health does not touch the database, so it must stay up during an outage.
func TestHealthSurvivesDatabaseOutage(t *testing.T) {
	c := newClient(t)
	c.breakDB()
	c.expect(c.get("/health"), 200)
}
