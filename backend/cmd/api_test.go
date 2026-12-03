package main

import (
	"backend/shared"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testRouter(t *testing.T) http.Handler {
	t.Helper()
	db, err := shared.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1) // each connection would get its own empty :memory: db
	if err := db.AutoMigrate(models...); err != nil {
		t.Fatal(err)
	}
	return newRouter(db)
}

func TestEndpoints(t *testing.T) {
	srv := httptest.NewServer(testRouter(t))
	defer srv.Close()

	// Paths are written WITHOUT the prefix; it is added in the loop.
	tests := []struct {
		name, method, path, body string
		wantStatus               int
	}{
		{"health", "GET", "/health", "", 200},
		{"create user", "POST", "/users", `{"name":"Ann","email":"ann@x.com","dob":"2000-01-01"}`, 201},
		{"create second user", "POST", "/users", `{"name":"Bob","email":"bob@x.com"}`, 201},
		{"create duplicate email", "POST", "/users", `{"name":"Ann","email":"ann@x.com"}`, 409},
		{"create missing email", "POST", "/users", `{"name":"Cy"}`, 400},
		{"create bad json", "POST", "/users", `{`, 400},
		{"list users", "GET", "/users", "", 200},
		{"update user", "PATCH", "/users/1", `{"name":"Ann B"}`, 200},
		{"deactivate user", "PATCH", "/users/1", `{"is_active":false}`, 200},
		{"update email to taken", "PATCH", "/users/1", `{"email":"bob@x.com"}`, 409},
		{"update empty name", "PATCH", "/users/1", `{"name":""}`, 400},
		{"update unknown user", "PATCH", "/users/99", `{"name":"Zed"}`, 404},
		{"update bad id", "PATCH", "/users/abc", `{}`, 400},
		{"delete user", "DELETE", "/users/1", "", 204},
		{"delete again", "DELETE", "/users/1", "", 404},
		{"delete bad id", "DELETE", "/users/abc", "", 400},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest(tc.method, srv.URL+apiPrefix+tc.path, strings.NewReader(tc.body))
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != tc.wantStatus {
				t.Errorf("got %d, want %d", res.StatusCode, tc.wantStatus)
			}
		})
	}
}

// Nothing may be served outside the prefix.
func TestNothingOutsidePrefix(t *testing.T) {
	h := testRouter(t)
	for _, p := range []string{"/", "/health", "/users"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if rec.Code != 404 {
			t.Errorf("%s: got %d, want 404", p, rec.Code)
		}
	}
}

func TestDeactivatePersists(t *testing.T) {
	srv := httptest.NewServer(testRouter(t))
	defer srv.Close()

	do := func(method, path, body string) *http.Response {
		req, _ := http.NewRequest(method, srv.URL+apiPrefix+path, strings.NewReader(body))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	do("POST", "/users", `{"name":"Ann","email":"ann@x.com"}`).Body.Close()
	do("PATCH", "/users/1", `{"is_active":false}`).Body.Close()

	res := do("GET", "/users", "")
	defer res.Body.Close()
	var list []struct {
		IsActive bool `json:"is_active"`
	}
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].IsActive {
		t.Errorf("want one inactive user, got %+v", list)
	}
}
