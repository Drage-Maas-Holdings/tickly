package api_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"tickly/backend/internal/api"
	"tickly/backend/internal/store"
)

// The requester tokens the handler tests use. Requester A is id 1 and requester B is id 2,
// because the server maps the real token to the test requester, id 1.
const (
	tokenA = "requester-a-token"
	tokenB = "requester-b-token"
	tokenS = "staff-token"
)

func testTokens() api.Tokens {
	return api.Tokens{
		Requesters: map[string]int64{tokenA: 1, tokenB: 2},
		Staff:      map[string]int64{tokenS: 1},
	}
}

func newServer() http.Handler {
	return api.New(store.NewMemory(), slog.New(slog.NewTextHandler(io.Discard, nil)), testTokens())
}

func call(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	return callAs(t, h, "", method, path, body)
}

// callAs sends a request as the holder of token, or with no Authorization header when token
// is empty.
func callAs(t *testing.T, h http.Handler, token, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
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

func TestSubmittingATicketGivesItsReference(t *testing.T) {
	rec := callAs(t, newServer(), tokenA, "POST", "/v1/tickets", `{"subject":"Printer jams","category":"hardware","priority":"high"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	var got struct {
		Reference string `json:"reference"`
		Status    string `json:"status"`
		Team      string `json:"team"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Reference != "TKT-0001" || got.Status != "triaged" || got.Team != "Field support" {
		t.Fatalf("got %+v", got)
	}
}

func TestRefusedTicketsAreProblemDetailsAndStoreNothing(t *testing.T) {
	h := newServer()
	for _, c := range []struct{ name, body string }{
		{"a blank subject", ticketBody(" ", "hardware", "high")},
		{"an unknown category", ticketBody("Printer jams", "printers", "high")},
		{"an unknown priority", ticketBody("Printer jams", "hardware", "urgent")},
	} {
		t.Run(c.name, func(t *testing.T) {
			rec := callAs(t, h, tokenA, "POST", "/v1/tickets", c.body)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status %d, body %s", rec.Code, rec.Body)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Fatalf("content type %q", got)
			}
		})
	}
	rec := callAs(t, h, tokenA, "GET", "/v1/tickets", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status %d, body %s", rec.Code, rec.Body)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Fatalf("the list is %s, want []", got)
	}
}

// ticketBody builds a submit request body.
func ticketBody(subject, category, priority string) string {
	return fmt.Sprintf(`{"subject":%q,"category":%q,"priority":%q}`, subject, category, priority)
}

func TestRequestersSeeOnlyTheirOwnTickets(t *testing.T) {
	h := newServer()
	for _, subject := range []string{"Printer jams", "Cannot sign in"} {
		if rec := callAs(t, h, tokenA, "POST", "/v1/tickets", ticketBody(subject, "hardware", "high")); rec.Code != http.StatusCreated {
			t.Fatalf("submit %q: status %d, body %s", subject, rec.Code, rec.Body)
		}
	}
	if rec := callAs(t, h, tokenB, "POST", "/v1/tickets", ticketBody("Screen flickers", "software", "low")); rec.Code != http.StatusCreated {
		t.Fatalf("submit: status %d, body %s", rec.Code, rec.Body)
	}
	a := listTickets(t, h, tokenA)
	if len(a) != 2 {
		t.Fatalf("requester A sees %d tickets, want 2: %+v", len(a), a)
	}
	for _, ticket := range a {
		if ticket.Reference == "" || ticket.Subject == "" || ticket.Status == "" {
			t.Errorf("a listed ticket is missing a field: %+v", ticket)
		}
	}
	b := listTickets(t, h, tokenB)
	if len(b) != 1 || b[0].Subject != "Screen flickers" {
		t.Fatalf("requester B sees %+v, want one ticket", b)
	}
}

type listedTicket struct {
	Reference string `json:"reference"`
	Subject   string `json:"subject"`
	Status    string `json:"status"`
}

func listTickets(t *testing.T, h http.Handler, token string) []listedTicket {
	t.Helper()
	rec := callAs(t, h, token, "GET", "/v1/tickets", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status %d, body %s", rec.Code, rec.Body)
	}
	var tickets []listedTicket
	if err := json.Unmarshal(rec.Body.Bytes(), &tickets); err != nil {
		t.Fatal(err)
	}
	return tickets
}

func TestATicketShowsItsTeamAndTimeline(t *testing.T) {
	h := newServer()
	rec := callAs(t, h, tokenA, "POST", "/v1/tickets", ticketBody("Printer jams", "hardware", "high"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit: status %d, body %s", rec.Code, rec.Body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/v1/tickets/%d", created.ID)

	rec = callAs(t, h, tokenA, "GET", path, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get: status %d, body %s", rec.Code, rec.Body)
	}
	var got struct {
		Status string `json:"status"`
		Team   string `json:"team"`
		Events []struct {
			Status string    `json:"status"`
			At     time.Time `json:"at"`
		} `json:"events"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != "triaged" || got.Team != "Field support" {
		t.Fatalf("status %q, team %q", got.Status, got.Team)
	}
	if len(got.Events) != 2 || got.Events[0].Status != "submitted" || got.Events[1].Status != "triaged" {
		t.Fatalf("events are %+v, want submitted then triaged", got.Events)
	}
	for i, event := range got.Events {
		if event.At.IsZero() {
			t.Errorf("event %d has no time", i)
		}
	}

	rec = callAs(t, h, tokenB, "GET", path, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("another requester got %d, want 404", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("content type %q", got)
	}
}

func TestStaffMoveATicketToClosed(t *testing.T) {
	h := newServer()
	rec := callAs(t, h, tokenA, "POST", "/v1/tickets", ticketBody("Printer jams", "hardware", "high"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit: status %d, body %s", rec.Code, rec.Body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	staff := fmt.Sprintf("/v1/staff/tickets/%d", created.ID)
	for _, c := range []struct{ name, path, body string }{
		{"assign", staff + "/assign", `{"staff_id":1}`},
		{"in progress", staff + "/transitions", `{"to":"in_progress"}`},
		{"resolved", staff + "/transitions", `{"to":"resolved","note":"Replaced the toner"}`},
		{"closed", staff + "/transitions", `{"to":"closed"}`},
	} {
		rec := callAs(t, h, tokenS, "POST", c.path, c.body)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d, body %s", c.name, rec.Code, rec.Body)
		}
	}

	rec = callAs(t, h, tokenA, "GET", fmt.Sprintf("/v1/tickets/%d", created.ID), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get: status %d, body %s", rec.Code, rec.Body)
	}
	var got struct {
		Status string `json:"status"`
		Events []struct {
			Status string `json:"status"`
		} `json:"events"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != "closed" {
		t.Errorf("status is %q, want closed", got.Status)
	}
	want := []string{"submitted", "triaged", "assigned", "in_progress", "resolved", "closed"}
	if len(got.Events) != len(want) {
		t.Fatalf("events are %+v, want %v", got.Events, want)
	}
	for i, status := range want {
		if got.Events[i].Status != status {
			t.Errorf("event %d is %q, want %q", i, got.Events[i].Status, status)
		}
	}
}

func TestRefusedMovesChangeNothing(t *testing.T) {
	h := newServer()
	create := func() int64 {
		rec := callAs(t, h, tokenA, "POST", "/v1/tickets", ticketBody("Printer jams", "hardware", "high"))
		if rec.Code != http.StatusCreated {
			t.Fatalf("submit: status %d, body %s", rec.Code, rec.Body)
		}
		var created struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
			t.Fatal(err)
		}
		return created.ID
	}
	state := func(id int64) (string, int) {
		rec := callAs(t, h, tokenA, "GET", fmt.Sprintf("/v1/tickets/%d", id), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("get: status %d, body %s", rec.Code, rec.Body)
		}
		var got struct {
			Status string            `json:"status"`
			Events []json.RawMessage `json:"events"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got.Status, len(got.Events)
	}
	mustBeProblem := func(rec *httptest.ResponseRecorder) {
		t.Helper()
		if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
			t.Fatalf("content type %q", got)
		}
	}

	triaged := create()
	rec := callAs(t, h, tokenS, "POST", fmt.Sprintf("/v1/staff/tickets/%d/transitions", triaged), `{"to":"closed"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("triaged to closed: status %d, body %s", rec.Code, rec.Body)
	}
	mustBeProblem(rec)
	if status, events := state(triaged); status != "triaged" || events != 2 {
		t.Errorf("after a refused move the ticket is %q with %d events, want triaged with 2", status, events)
	}

	progress := create()
	staff := fmt.Sprintf("/v1/staff/tickets/%d", progress)
	if rec := callAs(t, h, tokenS, "POST", staff+"/assign", `{"staff_id":1}`); rec.Code != http.StatusOK {
		t.Fatalf("assign: status %d, body %s", rec.Code, rec.Body)
	}
	if rec := callAs(t, h, tokenS, "POST", staff+"/transitions", `{"to":"in_progress"}`); rec.Code != http.StatusOK {
		t.Fatalf("in progress: status %d, body %s", rec.Code, rec.Body)
	}
	for _, c := range []struct {
		name, body string
	}{
		{"no note", `{"to":"resolved"}`},
		{"an unknown status", `{"to":"escalated"}`},
	} {
		rec := callAs(t, h, tokenS, "POST", staff+"/transitions", c.body)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: status %d, body %s", c.name, rec.Code, rec.Body)
		}
		mustBeProblem(rec)
		if status, events := state(progress); status != "in_progress" || events != 4 {
			t.Errorf("%s: the ticket is %q with %d events, want in_progress with 4", c.name, status, events)
		}
	}
}

func TestStaffRoutesNeedTheStaffToken(t *testing.T) {
	h := newServer()
	rec := callAs(t, h, tokenA, "POST", "/v1/tickets", ticketBody("Printer jams", "hardware", "high"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit: status %d, body %s", rec.Code, rec.Body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	staff := fmt.Sprintf("/v1/staff/tickets/%d", created.ID)
	for _, route := range []struct{ name, path, body string }{
		{"assign", staff + "/assign", `{"staff_id":1}`},
		{"transitions", staff + "/transitions", `{"to":"in_progress"}`},
	} {
		for _, c := range []struct {
			name  string
			token string
			want  int
		}{
			{"no token", "", http.StatusUnauthorized},
			{"a requester's token", tokenA, http.StatusForbidden},
		} {
			t.Run(c.name+" "+route.name, func(t *testing.T) {
				rec := callAs(t, h, c.token, "POST", route.path, route.body)
				if rec.Code != c.want {
					t.Fatalf("status %d, want %d, body %s", rec.Code, c.want, rec.Body)
				}
				if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
					t.Fatalf("content type %q", got)
				}
			})
		}
	}
	rec = callAs(t, h, tokenA, "GET", fmt.Sprintf("/v1/tickets/%d", created.ID), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get: status %d, body %s", rec.Code, rec.Body)
	}
	var got struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != "triaged" {
		t.Errorf("status is %q, want triaged", got.Status)
	}
}

func TestRequesterRoutesNeedAToken(t *testing.T) {
	for _, c := range []struct{ name, token string }{
		{"no token", ""},
		{"an unknown token", "wrong"},
	} {
		for _, route := range []struct{ method, path string }{
			{"GET", "/v1/tickets"},
			{"POST", "/v1/tickets"},
			{"GET", "/v1/tickets/1"},
		} {
			t.Run(c.name+" "+route.method+" "+route.path, func(t *testing.T) {
				rec := callAs(t, newServer(), c.token, route.method, route.path, ticketBody("Printer jams", "hardware", "high"))
				if rec.Code != http.StatusUnauthorized {
					t.Fatalf("status %d, want 401", rec.Code)
				}
				if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
					t.Fatalf("content type %q", got)
				}
			})
		}
	}
}

func TestStaffTokenIsRefusedOnRequesterRoutes(t *testing.T) {
	rec := callAs(t, newServer(), tokenS, "GET", "/v1/tickets", "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("content type %q", got)
	}
}
