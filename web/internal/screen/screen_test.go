package screen_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"tickly/web/internal/apiclient"
	"tickly/web/internal/screen"
)

// newScreen returns the screen's handler with a logger that discards its output.
func newScreen(t *testing.T, api screen.API) http.Handler {
	t.Helper()
	return screen.New(api, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func get(t *testing.T, handler http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func ticketOne() screen.Ticket {
	return screen.Ticket{ID: 1, Reference: "TKT-0001", Subject: "Printer jams"}
}

func TestSearchOpensTheTicketPage(t *testing.T) {
	api := &fakeAPI{tickets: []screen.Ticket{ticketOne()}}
	handler := newScreen(t, api)

	for _, ref := range []string{"TKT-0001", "tkt-0001", "1"} {
		t.Run(ref, func(t *testing.T) {
			recorder := get(t, handler, "/search?ref="+ref)
			if recorder.Code != http.StatusSeeOther {
				t.Fatalf("status is %d, want 303", recorder.Code)
			}
			if want := "/tickets/1"; recorder.Header().Get("Location") != want {
				t.Errorf("Location is %q, want %q", recorder.Header().Get("Location"), want)
			}
		})
	}
}

func TestSearchForAMissingTicket(t *testing.T) {
	api := &fakeAPI{tickets: []screen.Ticket{ticketOne()}}
	handler := newScreen(t, api)

	recorder := get(t, handler, "/search?ref=TKT-0099")
	if body := recorder.Body.String(); !strings.Contains(body, "No ticket TKT-0099") {
		t.Errorf("body does not say No ticket TKT-0099:\n%s", body)
	}
}

// TestPagesNeverContainTheStaffToken pins the token to the server side. The screen calls the
// API through apiclient, which is the only thing that knows it, and no page or header repeats
// it back to the browser.
func TestPagesNeverContainTheStaffToken(t *testing.T) {
	const token = "secret-staff-token"
	const one = `{"id":1,"reference":"TKT-0001","subject":"Printer jams","description":"Jams every morning.","category":"hardware","priority":"high","status":"triaged","team":"Field support","created_at":"2026-11-24T10:00:00Z","events":[{"status":"submitted","at":"2026-11-24T10:00:00Z"},{"status":"triaged","at":"2026-11-24T10:00:00Z"}]}`
	var authorised atomic.Bool
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer "+token {
			authorised.Store(true)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/staff/tickets" {
			_, _ = io.WriteString(w, "["+one+"]")
			return
		}
		_, _ = io.WriteString(w, one)
	}))
	defer api.Close()

	handler := screen.New(apiclient.New(api.URL, token), slog.New(slog.NewTextHandler(io.Discard, nil)))
	for _, target := range []string{"/", "/tickets/1", "/search?ref=TKT-0001", "/tickets/1"} {
		recorder := get(t, handler, target)
		if body := recorder.Body.String(); strings.Contains(body, token) {
			t.Errorf("%s: body contains the staff token", target)
		}
		for name, values := range recorder.Header() {
			for _, value := range values {
				if strings.Contains(value, token) {
					t.Errorf("%s: header %s contains the staff token", target, name)
				}
			}
		}
	}
	if body := get(t, handler, "/").Body.String(); !strings.Contains(body, "Printer jams") {
		t.Error("the list page did not render a ticket, so the check saw no real page")
	}
	if !authorised.Load() {
		t.Error("the API never received the staff token")
	}
}
