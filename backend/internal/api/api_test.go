package api_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tickly/backend/internal/api"
	"tickly/backend/internal/store"
)

func newServer() http.Handler {
	return api.New(store.NewMemory(), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func call(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthzAnswersOK(t *testing.T) {
	rec := call(t, newServer(), "GET", "/healthz", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestACreatedItemIsListed(t *testing.T) {
	h := newServer()
	rec := call(t, h, "POST", "/v1/items", `{"name": "  milk "}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d, body %s", rec.Code, rec.Body)
	}
	rec = call(t, h, "GET", "/v1/items", "")
	var items []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "milk" {
		t.Fatalf("got %+v", items)
	}
}

func TestAnEmptyListIsAnArrayNotNull(t *testing.T) {
	rec := call(t, newServer(), "GET", "/v1/items", "")
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("got %s", rec.Body)
	}
}

func TestBadInputIsProblemDetails(t *testing.T) {
	cases := []struct {
		name, method, path, body string
		status                   int
	}{
		{"an empty name", "POST", "/v1/items", `{"name": " "}`, http.StatusUnprocessableEntity},
		{"an unknown field", "POST", "/v1/items", `{"name": "a", "colour": "red"}`, http.StatusBadRequest},
		{"not JSON", "POST", "/v1/items", `name=a`, http.StatusBadRequest},
		{"two objects", "POST", "/v1/items", `{"name": "a"} {"name": "b"}`, http.StatusBadRequest},
		{"a large body", "POST", "/v1/items", `{"name": "` + strings.Repeat("a", api.MaxBodyBytes) + `"}`, http.StatusRequestEntityTooLarge},
		{"an unknown route", "GET", "/v2/items", "", http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := call(t, newServer(), c.method, c.path, c.body)
			if rec.Code != c.status {
				t.Fatalf("status %d, want %d", rec.Code, c.status)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Fatalf("content type %q", got)
			}
			var p struct {
				Status int `json:"status"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.Status != c.status {
				t.Fatalf("body %s", rec.Body)
			}
		})
	}
}
