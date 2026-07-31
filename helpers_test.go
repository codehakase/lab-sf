package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newAPI(t *testing.T) (http.Handler, *Store) {
	t.Helper()
	store := NewStore()
	return Router(&API{store: store}), store
}

func tokenFor(t *testing.T, store *Store, employeeID string) string {
	t.Helper()
	e, ok := store.EmployeeByID(employeeID)
	if !ok {
		t.Fatalf("no employee %q in the seed data", employeeID)
	}
	token, err := Sign(claimsFor(e))
	if err != nil {
		t.Fatalf("signing a token for %s: %v", employeeID, err)
	}
	return token
}

func call(t *testing.T, h http.Handler, method, path, token, body string) (int, string) {
	t.Helper()

	var payload io.Reader
	if body != "" {
		payload = strings.NewReader(body)
	}

	req := httptest.NewRequest(method, path, payload)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}
