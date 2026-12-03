package integration

import "testing"

func TestHealth(t *testing.T) {
	c := newClient(t)
	r := c.expect(c.get("/health"), 200)
	if got := r.Obj()["status"]; got != "ok" {
		t.Errorf("status = %v, want ok", got)
	}
}

// Every route must live under /api/academy; nothing is served outside it.
func TestNothingOutsidePrefix(t *testing.T) {
	c := newClient(t)
	for _, p := range []string{"/", "/health", "/users"} {
		c.expect(c.doRaw("GET", p, nil), 404)
	}
}
