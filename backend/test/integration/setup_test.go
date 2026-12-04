// Package integration holds black-box HTTP tests: they only talk to the
// running router over HTTP and never import handlers or DTOs.
package integration

import (
	"backend/internal/router"
	"backend/migrations"
	"backend/shared"
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// client talks to one isolated test server.
type client struct {
	t    *testing.T
	base string
	db   *sql.DB
}

// newClient starts a server on a fresh in-memory DB. Each test gets its own,
// so tests are independent and can use t.Parallel().
func newClient(t *testing.T) *client {
	t.Helper()
	db, err := shared.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1) // every connection would otherwise get its own empty :memory: DB
	if err := migrations.Up(sqlDB); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(router.NewRouter(db))
	t.Cleanup(func() {
		srv.Close()
		sqlDB.Close()
	})
	return &client{t: t, base: srv.URL, db: sqlDB}
}

// breakDB simulates a database outage: every later query fails.
func (c *client) breakDB() {
	c.t.Helper()
	if err := c.db.Close(); err != nil {
		c.t.Fatal(err)
	}
}

// response is a status code plus the raw body.
type response struct {
	Status int
	Body   []byte
}

// JSON decodes the body into a generic value (map or slice).
func (r response) JSON() any {
	var v any
	if err := json.Unmarshal(r.Body, &v); err != nil {
		panic("response body is not JSON: " + string(r.Body))
	}
	return v
}

// ID returns the "id" field of a JSON object body.
func (r response) ID() int { return int(r.Obj()["id"].(float64)) }

// Obj decodes the body as a JSON object.
func (r response) Obj() map[string]any { return r.JSON().(map[string]any) }

// List decodes the body as a JSON array.
func (r response) List() []any { return r.JSON().([]any) }

// do sends a request to path (relative to the API prefix). body may be a
// string (raw JSON), a map/struct (encoded as JSON) or nil.
func (c *client) do(method, path string, body any) response {
	c.t.Helper()
	return c.doRaw(method, router.APIPrefix+path, body)
}

// doRaw is like do but without adding the API prefix.
func (c *client) doRaw(method, fullPath string, body any) response {
	c.t.Helper()

	var buf bytes.Buffer
	switch b := body.(type) {
	case nil:
	case string:
		buf.WriteString(b)
	default:
		if err := json.NewEncoder(&buf).Encode(b); err != nil {
			c.t.Fatal(err)
		}
	}

	req, err := http.NewRequest(method, c.base+fullPath, &buf)
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	// Auth later: req.Header.Set("Authorization", "Bearer "+c.token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()

	var out bytes.Buffer
	out.ReadFrom(res.Body)
	return response{Status: res.StatusCode, Body: out.Bytes()}
}

func (c *client) get(path string) response          { return c.do("GET", path, nil) }
func (c *client) post(path string, b any) response  { return c.do("POST", path, b) }
func (c *client) patch(path string, b any) response { return c.do("PATCH", path, b) }
func (c *client) delete(path string) response       { return c.do("DELETE", path, nil) }

// create POSTs body to path, expects 201 and returns the new id.
func (c *client) create(path string, body any) int {
	c.t.Helper()
	return c.expect(c.post(path, body), 201).ID()
}

// expect fails the test unless the status matches.
func (c *client) expect(r response, want int) response {
	c.t.Helper()
	if r.Status != want {
		c.t.Fatalf("status = %d, want %d (body: %s)", r.Status, want, r.Body)
	}
	return r
}
