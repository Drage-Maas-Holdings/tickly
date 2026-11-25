package screen_test

import (
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"tickly/web/internal/apiclient"
	"tickly/web/internal/screen"
)

// fixedNow is the clock the tests give the screen, so relative times are fixed.
var fixedNow = time.Date(2026, 11, 25, 11, 0, 0, 0, time.UTC)

// demoUser is the staff member the tests' screen shows in its navbar.
var demoUser = screen.User{Name: "Demo staff", Role: "Administrator"}

// newScreen returns the screen's handler with a logger that discards its output, a fixed
// clock and the demo user.
func newScreen(t *testing.T, api screen.API) http.Handler {
	t.Helper()
	return screen.New(api, slog.New(slog.NewTextHandler(io.Discard, nil)), func() time.Time { return fixedNow }, demoUser)
}

// TestNavbarShowsTheUserAndSearchAndTheToolbarThePill checks that every page's navbar has the
// search field and names the user with their role and initials, and that the list's toolbar
// holds the filter pill, marking the filters the address sets.
func TestNavbarShowsTheUserAndSearchAndTheToolbarThePill(t *testing.T) {
	api := &fakeAPI{tickets: []screen.Ticket{
		{ID: 1, Reference: "TKT-0001", Subject: "Printer jams", Team: "Applications", Priority: "high", Status: "triaged"},
	}}
	handler := newScreen(t, api)

	list := get(t, handler, "/?team=Applications&priority=high&mine=1").Body.String()
	ticket := get(t, handler, "/tickets/1").Body.String()
	for page, body := range map[string]string{"list": list, "ticket": ticket} {
		header := body[:strings.Index(body, "</header>")]
		for _, want := range []string{"Demo staff", "Administrator", ">DS<", `name="ref"`} {
			if !strings.Contains(header, want) {
				t.Errorf("the %s page's navbar lacks %s:\n%s", page, want, header)
			}
		}
		if strings.Contains(header, `id="filters"`) {
			t.Errorf("the %s page's navbar holds the filter pill:\n%s", page, header)
		}
	}
	if strings.Contains(ticket, `id="filters"`) {
		t.Errorf("the ticket page shows the filter pill:\n%s", ticket)
	}

	toolbar := list[strings.Index(list, `class="toolbar"`):]
	toolbar = toolbar[:strings.Index(toolbar, `id="loading"`)]
	for _, want := range []string{
		`id="filters"`,
		`name="team" value="Applications" checked`,
		`name="priority" value="high" checked`,
		`name="mine" value="1" checked`,
		`name="status" value="" checked`,
	} {
		if !strings.Contains(toolbar, want) {
			t.Errorf("the toolbar's pill lacks %s:\n%s", want, toolbar)
		}
	}
	if strings.Contains(toolbar, `name="team" value="" checked`) {
		t.Errorf("the pill marks All teams with a team set:\n%s", toolbar)
	}
	if strings.Contains(toolbar, `name="ref"`) {
		t.Errorf("the toolbar still holds the search field:\n%s", toolbar)
	}
}

// TestBoardPillLeavesOutStatus checks that the board's filter pill has no Status menu, since
// the board's columns are the statuses, while the list's pill keeps it.
func TestBoardPillLeavesOutStatus(t *testing.T) {
	handler := newScreen(t, &fakeAPI{})

	if body := get(t, handler, "/?view=board").Body.String(); strings.Contains(body, `name="status"`) {
		t.Errorf("the board's pill has a Status menu:\n%s", body)
	}
	if body := get(t, handler, "/").Body.String(); !strings.Contains(body, `name="status"`) {
		t.Errorf("the list's pill has no Status menu:\n%s", body)
	}
}

func get(t *testing.T, handler http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

// post sends a form the way the ticket page's move form does.
func post(t *testing.T, handler http.Handler, target string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func ticketOne() screen.Ticket {
	return screen.Ticket{ID: 1, Reference: "TKT-0001", Subject: "Printer jams"}
}

// boardColumn returns the part of the board that belongs to one status column.
func boardColumn(t *testing.T, body, status string) string {
	t.Helper()
	marker := `data-column="` + status + `"`
	start := strings.Index(body, marker)
	if start < 0 {
		t.Fatalf("the board has no %s column:\n%s", status, body)
	}
	rest := body[start+len(marker):]
	if end := strings.Index(rest, `data-column="`); end >= 0 {
		rest = rest[:end]
	}
	return rest
}

// listRow returns the table row that holds a reference.
func listRow(t *testing.T, body, reference string) string {
	t.Helper()
	tbody := strings.Index(body, "<tbody")
	if tbody < 0 {
		t.Fatalf("the list has no table body:\n%s", body)
	}
	at := strings.Index(body[tbody:], reference)
	if at < 0 {
		t.Fatalf("the list has no row for %s:\n%s", reference, body)
	}
	at += tbody
	start := strings.LastIndex(body[:at], "<tr")
	end := strings.Index(body[at:], "</tr>")
	if start < 0 || end < 0 {
		t.Fatalf("the list has no complete row for %s:\n%s", reference, body)
	}
	return body[start : at+end+len("</tr>")]
}

// TestListShowsStatusPillsAndPriorityLabels pins every row to a status pill with the
// status's own class and name, and a priority label with the priority's own class and word.
func TestListShowsStatusPillsAndPriorityLabels(t *testing.T) {
	statuses := []struct{ key, name string }{
		{"submitted", "Submitted"},
		{"triaged", "Triaged"},
		{"assigned", "Assigned"},
		{"in_progress", "In progress"},
		{"resolved", "Resolved"},
		{"closed", "Closed"},
	}
	priorities := []struct{ key, name string }{
		{"low", "Low"},
		{"medium", "Medium"},
		{"high", "High"},
	}
	tickets := make([]screen.Ticket, 0, len(statuses))
	for i, status := range statuses {
		tickets = append(tickets, screen.Ticket{
			ID:        int64(i + 1),
			Reference: fmt.Sprintf("TKT-%04d", i+1),
			Subject:   "Ticket " + status.key,
			Status:    status.key,
			Priority:  priorities[i%len(priorities)].key,
		})
	}
	body := get(t, newScreen(t, &fakeAPI{tickets: tickets}), "/").Body.String()

	for i, status := range statuses {
		priority := priorities[i%len(priorities)]
		row := listRow(t, body, fmt.Sprintf("TKT-%04d", i+1))
		if !strings.Contains(row, `class="pill status-`+status.key+`"`) {
			t.Errorf("the %s row has no status pill with class status-%s:\n%s", status.key, status.key, row)
		}
		if !strings.Contains(row, ">"+status.name+"<") {
			t.Errorf("the %s row does not name the status %q:\n%s", status.key, status.name, row)
		}
		if !strings.Contains(row, `class="priority priority-`+priority.key+`"`) {
			t.Errorf("the %s row has no priority label with class priority-%s:\n%s", status.key, priority.key, row)
		}
		if !strings.Contains(row, ">"+priority.name+"<") {
			t.Errorf("the %s row does not name the priority %q:\n%s", status.key, priority.name, row)
		}
	}
}

// TestListShowsRelativeSubmittedTimes pins the list's submitted time to the one relative
// rule both clients use, with the full date in the title.
func TestListShowsRelativeSubmittedTimes(t *testing.T) {
	cases := []struct {
		reference string
		ago       time.Duration
		text      string
		title     string
	}{
		{"TKT-0001", 30 * time.Second, "just now", "25 Nov 2026 10:59"},
		{"TKT-0002", 5 * time.Minute, "5 min ago", "25 Nov 2026 10:55"},
		{"TKT-0003", 2 * time.Hour, "2 h ago", "25 Nov 2026 09:00"},
		{"TKT-0004", 72 * time.Hour, "3 d ago", "22 Nov 2026 11:00"},
	}
	tickets := make([]screen.Ticket, 0, len(cases))
	for i, c := range cases {
		tickets = append(tickets, screen.Ticket{
			ID:        int64(i + 1),
			Reference: c.reference,
			Subject:   "Ticket " + c.reference,
			Status:    "triaged",
			Priority:  "low",
			CreatedAt: fixedNow.Add(-c.ago),
		})
	}
	body := get(t, newScreen(t, &fakeAPI{tickets: tickets}), "/").Body.String()

	for _, c := range cases {
		row := listRow(t, body, c.reference)
		if !strings.Contains(row, ">"+c.text+"<") {
			t.Errorf("the %s row does not read %q:\n%s", c.reference, c.text, row)
		}
		if !strings.Contains(row, `title="`+c.title+`"`) {
			t.Errorf("the %s row has no title with the full date %q:\n%s", c.reference, c.title, row)
		}
	}
}

// TestBoardGroupsOpenTicketsByStatus pins the board to the four open columns, newest first
// inside each, with closed tickets left out and the status filter ignored.
func TestBoardGroupsOpenTicketsByStatus(t *testing.T) {
	tickets := []screen.Ticket{
		{ID: 6, Reference: "TKT-0006", Subject: "Closed ticket", Status: "closed"},
		{ID: 5, Reference: "TKT-0005", Subject: "Resolved ticket", Status: "resolved"},
		{ID: 4, Reference: "TKT-0004", Subject: "In progress ticket", Status: "in_progress"},
		{ID: 3, Reference: "TKT-0003", Subject: "Assigned ticket", Status: "assigned"},
		{ID: 2, Reference: "TKT-0002", Subject: "Triaged ticket", Status: "triaged"},
		{ID: 1, Reference: "TKT-0001", Subject: "Submitted ticket", Status: "submitted"},
	}
	api := &fakeAPI{tickets: tickets}
	handler := newScreen(t, api)

	recorder := get(t, handler, "/?view=board&status=closed")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d, want 200", recorder.Code)
	}
	body := recorder.Body.String()

	want := []struct{ status, subject string }{
		{"triaged", "Triaged ticket"},
		{"assigned", "Assigned ticket"},
		{"in_progress", "In progress ticket"},
		{"resolved", "Resolved ticket"},
	}
	last := -1
	for _, column := range want {
		content := boardColumn(t, body, column.status)
		if got := strings.Count(content, "/tickets/"); got != 1 {
			t.Errorf("the %s column has %d links, want one card link per ticket:\n%s",
				column.status, got, content)
		}
		if !strings.Contains(content, column.subject) {
			t.Errorf("the %s column does not hold %q:\n%s", column.status, column.subject, content)
		}
		at := strings.Index(body, `data-column="`+column.status+`"`)
		if at < last {
			t.Errorf("the %s column is out of order", column.status)
		}
		last = at
	}
	for _, status := range []string{"submitted", "closed"} {
		if strings.Contains(body, `data-column="`+status+`"`) {
			t.Errorf("the board has a %s column", status)
		}
	}
	if strings.Contains(body, "Closed ticket") {
		t.Error("the board shows the closed ticket")
	}
	if api.lastFilter.Status != "" {
		t.Errorf("the API was asked for status %q, want the board to ignore the status filter", api.lastFilter.Status)
	}
}

// TestBoardColumnsShowCountsAndPlaceholders pins each column's header to the status name and
// its count, and an empty column to a "No tickets" placeholder (outcome 12).
func TestBoardColumnsShowCountsAndPlaceholders(t *testing.T) {
	api := &fakeAPI{tickets: []screen.Ticket{
		{ID: 3, Reference: "TKT-0003", Subject: "Cannot sign in", Status: "triaged"},
		{ID: 2, Reference: "TKT-0002", Subject: "Printer jams", Status: "triaged"},
		{ID: 1, Reference: "TKT-0001", Subject: "Old laptop", Status: "assigned"},
	}}
	body := get(t, newScreen(t, api), "/?view=board").Body.String()

	want := []struct {
		status string
		name   string
		count  string
	}{
		{"triaged", "Triaged", "2"},
		{"assigned", "Assigned", "1"},
		{"in_progress", "In progress", "0"},
		{"resolved", "Resolved", "0"},
	}
	for _, c := range want {
		header := columnHead(t, body, c.status)
		if !strings.Contains(header, ">"+c.name+"<") {
			t.Errorf("the %s column header does not name %q:\n%s", c.status, c.name, header)
		}
		if !strings.Contains(header, `class="column-count">`+c.count+"<") {
			t.Errorf("the %s column header does not show the count %s:\n%s", c.status, c.count, header)
		}
	}
	for _, status := range []string{"in_progress", "resolved"} {
		if content := boardColumn(t, body, status); !strings.Contains(content, "No tickets") {
			t.Errorf("the empty %s column does not show No tickets:\n%s", status, content)
		}
	}
}

// TestEachBoardCardHasOneLink pins a board card to one link carrying the ticket's reference,
// priority, subject, team, assignee and relative time (outcome 1).
func TestEachBoardCardHasOneLink(t *testing.T) {
	body := get(t, newScreen(t, &fakeAPI{tickets: []screen.Ticket{{
		ID:           1,
		Reference:    "TKT-0001",
		Subject:      "Printer jams",
		Status:       "triaged",
		Team:         "Field support",
		Priority:     "high",
		AssigneeName: "Demo staff",
		CreatedAt:    fixedNow.Add(-2 * time.Hour),
	}}}), "/?view=board").Body.String()

	column := boardColumn(t, body, "triaged")
	if got := strings.Count(column, "<a "); got != 1 {
		t.Fatalf("the card has %d links, want 1:\n%s", got, column)
	}
	for _, fact := range []string{"TKT-0001", "Printer jams", "Field support", "Demo staff", ">High<", "2 h ago"} {
		if !strings.Contains(column, fact) {
			t.Errorf("the card does not show %q:\n%s", fact, column)
		}
	}
}

// columnHead returns the header of one board column.
func columnHead(t *testing.T, body, status string) string {
	t.Helper()
	content := boardColumn(t, body, status)
	start := strings.Index(content, "<header")
	end := strings.Index(content, "</header>")
	if start < 0 || end < start {
		t.Fatalf("the %s column has no header:\n%s", status, content)
	}
	return content[start : end+len("</header>")]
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

	handler := screen.New(apiclient.New(api.URL, token), slog.New(slog.NewTextHandler(io.Discard, nil)), func() time.Time { return fixedNow }, demoUser)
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

// TestTicketPageOffersOnlyTheNextMove pins one move button to each status, with a note field
// only for resolving, and none for a submitted or closed ticket.
func TestTicketPageOffersOnlyTheNextMove(t *testing.T) {
	cases := []struct {
		status string
		label  string
		to     string
		note   bool
	}{
		{"submitted", "", "", false},
		{"triaged", "Assign to me", "assigned", false},
		{"assigned", "Start work", "in_progress", false},
		{"in_progress", "Resolve", "resolved", true},
		{"resolved", "Close", "closed", false},
		{"closed", "", "", false},
	}
	labels := []string{"Assign to me", "Start work", "Resolve", "Close"}
	for _, c := range cases {
		t.Run(c.status, func(t *testing.T) {
			api := &fakeAPI{tickets: []screen.Ticket{{
				ID:        1,
				Reference: "TKT-0001",
				Subject:   "Printer jams",
				Status:    c.status,
			}}}
			recorder := get(t, newScreen(t, api), "/tickets/1")
			if recorder.Code != http.StatusOK {
				t.Fatalf("status is %d, want 200", recorder.Code)
			}
			body := recorder.Body.String()

			if c.label == "" {
				if strings.Contains(body, "/moves") {
					t.Errorf("a %s ticket offers a move:\n%s", c.status, body)
				}
			} else {
				if got := strings.Count(body, `hx-post="/tickets/1/moves"`); got != 1 {
					t.Errorf("a %s ticket has %d move forms, want 1:\n%s", c.status, got, body)
				}
				if !strings.Contains(body, ">"+c.label+"<") {
					t.Errorf("a %s ticket does not offer %q:\n%s", c.status, c.label, body)
				}
				if !strings.Contains(body, `name="to" value="`+c.to+`"`) {
					t.Errorf("a %s ticket does not move to %q:\n%s", c.status, c.to, body)
				}
			}
			for _, label := range labels {
				if label != c.label && strings.Contains(body, ">"+label+"<") {
					t.Errorf("a %s ticket offers %q as well as %q:\n%s", c.status, label, c.label, body)
				}
			}
			if got := strings.Contains(body, `name="note"`); got != c.note {
				t.Errorf("a %s ticket has a note field: %t, want %t:\n%s", c.status, got, c.note, body)
			}
		})
	}
}

// TestRefusedMoveShowsTheReasonAndCurrentState pins a refused move to the API's reason above
// the ticket as the API now has it.
func TestRefusedMoveShowsTheReasonAndCurrentState(t *testing.T) {
	api := &fakeAPI{
		tickets: []screen.Ticket{{
			ID:        1,
			Reference: "TKT-0001",
			Subject:   "Printer jams",
			Status:    "in_progress",
		}},
		moveErr: screen.Problem{Status: http.StatusConflict, Title: "Conflict", Detail: "the move is not allowed"},
	}
	recorder := post(t, newScreen(t, api), "/tickets/1/moves", url.Values{"to": {"in_progress"}})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d, want 200", recorder.Code)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "Conflict: the move is not allowed") {
		t.Errorf("the answer does not show the API's reason:\n%s", body)
	}
	if !strings.Contains(body, `class="pill status-in_progress">In progress<`) {
		t.Errorf("the answer does not show the ticket's current status:\n%s", body)
	}
	if !strings.Contains(body, ">Resolve<") {
		t.Errorf("the answer does not offer the ticket's next move:\n%s", body)
	}
}

// TestEmptyNoteShowsTheReason pins an empty resolution note to the API's reason, with the
// ticket left where it was.
func TestEmptyNoteShowsTheReason(t *testing.T) {
	api := &fakeAPI{
		tickets: []screen.Ticket{{
			ID:        1,
			Reference: "TKT-0001",
			Subject:   "Printer jams",
			Status:    "in_progress",
		}},
		moveErr: screen.Problem{
			Status: http.StatusUnprocessableEntity,
			Title:  "Unprocessable Content",
			Detail: "a resolution note is required",
		},
	}
	recorder := post(t, newScreen(t, api), "/tickets/1/moves", url.Values{"to": {"resolved"}, "note": {""}})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d, want 200", recorder.Code)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "Unprocessable Content: a resolution note is required") {
		t.Errorf("the answer does not show the API's reason:\n%s", body)
	}
	if !strings.Contains(body, `class="pill status-in_progress">In progress<`) {
		t.Errorf("the answer does not show the ticket's current status:\n%s", body)
	}
}

// TestCrossSitePostIsRefused pins the screen to Go's cross-origin protection, so another
// site's page cannot move a ticket from a staff member's browser.
func TestCrossSitePostIsRefused(t *testing.T) {
	api := &fakeAPI{tickets: []screen.Ticket{{
		ID:        1,
		Reference: "TKT-0001",
		Subject:   "Printer jams",
		Status:    "triaged",
	}}}
	request := httptest.NewRequest(http.MethodPost, "/tickets/1/moves", strings.NewReader("to=assigned"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Sec-Fetch-Site", "cross-site")
	recorder := httptest.NewRecorder()
	newScreen(t, api).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status is %d, want 403", recorder.Code)
	}
	if len(api.calls) != 0 {
		t.Errorf("the API was called %v, want no call", api.calls)
	}
}

// outOfBand returns what an answer swaps out of band into the element with that id.
func outOfBand(t *testing.T, body, tag, id string) string {
	t.Helper()
	pattern := regexp.MustCompile(`(?s)<` + tag + ` id="` + id + `" hx-swap-oob="true">(.*?)</` + tag + `>`)
	match := pattern.FindStringSubmatch(body)
	if match == nil {
		t.Fatalf("the answer has no out-of-band %s:\n%s", id, body)
	}
	return match[1]
}

// TestRowsShowNewTicketBadgeWhateverTheFilters pins the poll to the view's filters while the
// badge counts every ticket submitted since the page opened, whatever the filters.
func TestRowsShowNewTicketBadgeWhateverTheFilters(t *testing.T) {
	api := &fakeAPI{tickets: []screen.Ticket{
		{ID: 3, Reference: "TKT-0003", Subject: "Old laptop", Team: "Service desk"},
		{ID: 2, Reference: "TKT-0002", Subject: "Cannot sign in", Team: "Field support"},
		{ID: 1, Reference: "TKT-0001", Subject: "Printer jams", Team: "Field support"},
	}}
	recorder := get(t, newScreen(t, api), "/rows?since=2&team=Field+support")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d, want 200", recorder.Code)
	}
	body := recorder.Body.String()

	for _, ref := range []string{"TKT-0001", "TKT-0002"} {
		if !strings.Contains(body, ref) {
			t.Errorf("the rows do not hold %s:\n%s", ref, body)
		}
	}
	if strings.Contains(body, "TKT-0003") {
		t.Errorf("the rows hold a ticket from another team:\n%s", body)
	}
	match := regexp.MustCompile(`(?s)<span id="badge">(.*?)</span>`).FindAllStringSubmatch(body, -1)
	if len(match) != 1 {
		t.Fatalf("the answer has %d badge spans, want 1 inside #view:\n%s", len(match), body)
	}
	if !strings.Contains(match[0][1], "1 new") {
		t.Errorf("the badge reads %q, want 1 new:\n%s", match[0][1], body)
	}
}

// TestRowsWhenTheAPIFails pins a failed poll to no swap plus the banner, and the next poll
// that reaches the API to an empty banner.
func TestRowsWhenTheAPIFails(t *testing.T) {
	api := &fakeAPI{
		tickets: []screen.Ticket{ticketOne()},
		listErr: errors.New("connection refused"),
	}
	handler := newScreen(t, api)

	recorder := get(t, handler, "/rows?since=2")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d, want 200, because htmx swaps no 5xx answer", recorder.Code)
	}
	if got := recorder.Header().Get("HX-Reswap"); got != "none" {
		t.Errorf("HX-Reswap is %q, want none, so the rows stay", got)
	}
	body := recorder.Body.String()
	if inner := outOfBand(t, body, "div", "banner"); !strings.Contains(inner, "Cannot reach the API. Retrying.") {
		t.Errorf("the out-of-band banner reads %q, want the API banner:\n%s", inner, body)
	}

	api.listErr = nil
	recorder = get(t, handler, "/rows?since=2")
	if got := recorder.Header().Get("HX-Reswap"); got != "" {
		t.Errorf("HX-Reswap is %q, want no override", got)
	}
	if inner := outOfBand(t, recorder.Body.String(), "div", "banner"); inner != "" {
		t.Errorf("the out-of-band banner reads %q, want it empty", inner)
	}
}

// TestPageShowsTheBannerWhenTheAPIIsDown pins a page load with the API down to the banner and
// no rows, so the staff member sees why the list is empty.
func TestPageShowsTheBannerWhenTheAPIIsDown(t *testing.T) {
	api := &fakeAPI{
		tickets: []screen.Ticket{ticketOne()},
		listErr: errors.New("connection refused"),
	}
	recorder := get(t, newScreen(t, api), "/")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status is %d, want 200", recorder.Code)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "Cannot reach the API. Retrying.") {
		t.Errorf("the page does not show the API banner:\n%s", body)
	}
	if strings.Contains(body, "<tbody") || strings.Contains(body, `href="/tickets/1"`) {
		t.Errorf("the page shows rows although the API is down:\n%s", body)
	}
}

// TestFilterChangePushesAnAddressWithoutSince pins the address bar to the view and filters
// only, so a reload or a shared link restarts the badge's count.
func TestFilterChangePushesAnAddressWithoutSince(t *testing.T) {
	api := &fakeAPI{tickets: []screen.Ticket{
		{ID: 2, Reference: "TKT-0002", Subject: "Cannot sign in", Team: "Field support"},
		{ID: 1, Reference: "TKT-0001", Subject: "Printer jams", Team: "Field support"},
	}}
	request := httptest.NewRequest(http.MethodGet, "/?view=board&team=Field+support&since=2", nil)
	request.Header.Set("HX-Request", "true")
	recorder := httptest.NewRecorder()
	newScreen(t, api).ServeHTTP(recorder, request)

	if got, want := recorder.Header().Get("HX-Push-Url"), "/?team=Field+support&view=board"; got != want {
		t.Errorf("HX-Push-Url is %q, want %q", got, want)
	}
}

// TestListShowsTheCountAndClearFilters pins the toolbar's count to the tickets the current
// view shows, and Clear filters to the filter that is set (outcome 5).
func TestListShowsTheCountAndClearFilters(t *testing.T) {
	api := &fakeAPI{tickets: []screen.Ticket{
		{ID: 2, Reference: "TKT-0002", Subject: "Printer jams", Team: "Field support", Status: "triaged"},
		{ID: 1, Reference: "TKT-0001", Subject: "Cannot sign in", Team: "Service desk", Status: "triaged"},
	}}
	handler := newScreen(t, api)

	body := get(t, handler, "/?team=Field+support").Body.String()
	if !strings.Contains(body, "1 ticket") {
		t.Errorf("the toolbar does not read 1 ticket:\n%s", body)
	}
	if got := strings.Count(body, "Clear filters"); got != 1 {
		t.Errorf("the page has %d Clear filters links, want 1:\n%s", got, body)
	}

	body = get(t, handler, "/").Body.String()
	if !strings.Contains(body, "2 tickets") {
		t.Errorf("the toolbar does not read 2 tickets:\n%s", body)
	}
	if strings.Contains(body, "Clear filters") {
		t.Errorf("the page offers Clear filters with no filter set:\n%s", body)
	}
}

// TestClearFiltersKeepsTheViewAndSince pins Clear filters to the current view and the point
// the page opened at, with every filter dropped (outcome 6).
func TestClearFiltersKeepsTheViewAndSince(t *testing.T) {
	body := get(t, newScreen(t, &fakeAPI{}), "/?view=board&team=Service+desk&priority=high&since=5").Body.String()

	href, err := url.Parse(clearFiltersHref(t, body))
	if err != nil {
		t.Fatalf("Clear filters links to %q: %v", href, err)
	}
	if href.Path != "/" {
		t.Errorf("Clear filters links to path %q, want /", href.Path)
	}
	query := href.Query()
	if got := query.Get("view"); got != "board" {
		t.Errorf("Clear filters keeps view %q, want board", got)
	}
	if got := query.Get("since"); got != "5" {
		t.Errorf("Clear filters keeps since %q, want 5", got)
	}
	for _, dropped := range []string{"team", "status", "priority", "mine"} {
		if query.Has(dropped) {
			t.Errorf("Clear filters keeps %s=%q, want every filter dropped", dropped, query.Get(dropped))
		}
	}
}

// TestEachListRowHasOneLink pins each list row to one link to its ticket (outcome 9).
func TestEachListRowHasOneLink(t *testing.T) {
	body := get(t, newScreen(t, &fakeAPI{tickets: []screen.Ticket{
		{ID: 2, Reference: "TKT-0002", Subject: "Cannot sign in", Status: "triaged"},
		{ID: 1, Reference: "TKT-0001", Subject: "Printer jams", Status: "triaged"},
	}}), "/").Body.String()

	for _, reference := range []string{"TKT-0001", "TKT-0002"} {
		row := listRow(t, body, reference)
		if got := strings.Count(row, "<a "); got != 1 {
			t.Errorf("the %s row has %d links, want 1:\n%s", reference, got, row)
		}
	}
}

// TestEmptyListSaysWhy pins the empty list's message and its Clear filters button to
// whether a filter is set (outcomes 10 and 11).
func TestEmptyListSaysWhy(t *testing.T) {
	cases := []struct {
		name      string
		target    string
		text      string
		wantClear bool
	}{
		{"no filter", "/", "No tickets yet", false},
		{"a filter", "/?priority=high", "No tickets match these filters", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := get(t, newScreen(t, &fakeAPI{}), c.target).Body.String()
			empty := listBody(t, body)
			if !strings.Contains(empty, c.text) {
				t.Errorf("the empty list reads %q, want %q:\n%s", empty, c.text, body)
			}
			if got := strings.Contains(empty, "Clear filters"); got != c.wantClear {
				t.Errorf("the empty list has a Clear filters button: %t, want %t:\n%s", got, c.wantClear, body)
			}
		})
	}
}

// clearFiltersHref returns what the page's first Clear filters link points at, with the HTML
// escapes taken out, as the browser reads it.
func clearFiltersHref(t *testing.T, body string) string {
	t.Helper()
	match := regexp.MustCompile(`href="([^"]+)"[^>]*>(?:<svg.*?</svg>)?(?:<span[^>]*>)?Clear filters<`).FindStringSubmatch(body)
	if match == nil {
		t.Fatalf("the page has no Clear filters link:\n%s", body)
	}
	return html.UnescapeString(match[1])
}

// listBody returns the list's table body, where its rows and empty message show.
func listBody(t *testing.T, body string) string {
	t.Helper()
	start := strings.Index(body, "<tbody")
	end := strings.Index(body, "</tbody>")
	if start < 0 || end < start {
		t.Fatalf("the list has no table body:\n%s", body)
	}
	return body[start:end]
}

// TestTicketPageTimelineMarksDoneCurrentAndUpcomingSteps checks that the timeline shows each
// event as a finished step with its time, the ticket's status as the current step, and the
// statuses still to come as upcoming steps with no time.
func TestTicketPageTimelineMarksDoneCurrentAndUpcomingSteps(t *testing.T) {
	at := time.Date(2026, 11, 25, 9, 0, 0, 0, time.UTC)
	api := &fakeAPI{tickets: []screen.Ticket{{
		ID:        1,
		Reference: "TKT-0001",
		Subject:   "Printer jams",
		Status:    "assigned",
		Events: []screen.Event{
			{Status: "submitted", At: at},
			{Status: "triaged", At: at},
			{Status: "assigned", At: at.Add(90 * time.Minute)},
		},
	}}}
	body := get(t, newScreen(t, api), "/tickets/1").Body.String()
	start := strings.Index(body, `id="timeline"`)
	if start < 0 {
		t.Fatal("page has no timeline")
	}
	timeline := body[start:]
	timeline = timeline[:strings.Index(timeline, "</ol>")]

	steps := regexp.MustCompile(`(?s)<li class="step (\w+)">.*?<span class="step-name">([^<]+)</span>.*?<span class="step-when">([^<]*)</span>`).FindAllStringSubmatch(timeline, -1)
	var got []string
	for _, step := range steps {
		got = append(got, step[1]+" "+step[2]+" "+step[3])
	}
	want := []string{
		"done Submitted 25 Nov 2026 09:00",
		"done Triaged 25 Nov 2026 09:00",
		"current Assigned 25 Nov 2026 10:30",
		"upcoming In progress Not yet",
		"upcoming Resolved Not yet",
		"upcoming Closed Not yet",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("timeline steps are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
