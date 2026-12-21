// Package screen holds the staff web screen's handlers, templates and static files.
package screen

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// server holds what every handler needs.
type server struct {
	api  API
	log  *slog.Logger
	now  func() time.Time
	user User
}

// User is the staff member the navbar names. It comes from the server's config, because
// there is no sign-in yet.
type User struct {
	Name string
	Role string
}

// listData is what the list page's template shows.
type listData struct {
	Now        time.Time
	Filter     Filter
	Since      int64
	Tickets    []Ticket
	Count      int
	Columns    []column
	Board      bool
	Down       bool
	Badge      badge
	Banner     banner
	Message    string
	Teams      []string
	Statuses   []named
	Priorities []named
	ListURL    string
	BoardURL   string
	ClearURL   string
	PollURL    string
	Nav        navData
}

// navData is what the navbar shows: the user, and the search's message about a reference
// with no ticket.
type navData struct {
	User    User
	Message string
}

// badge is the "N new" link beside the heading, which opens the current view with no
// filters. It sits inside #view, so every poll and filter answer swaps it.
type badge struct {
	New int
	URL string
}

// banner is the page's message about the API. It reads the retry line while the API cannot
// be reached, and the poll sends it out of band, empty while the API answers.
type banner struct {
	Text string
	OOB  bool
}

// column is one board column: a status with the tickets that sit in it.
type column struct {
	Status  string
	Name    string
	Tickets []Ticket
}

// ticketData is what the ticket page's template shows: the ticket, the next move it offers,
// and the API's reason when it refused the last one.
type ticketData struct {
	Ticket Ticket
	Move   *nextMove
	Reason string
	Steps  []timelineStep
	Nav    navData
}

// timelineStep is one dot on the ticket's timeline. State is "done" for a status the ticket
// has passed, "current" for the one it is in, and "upcoming" for one still to come.
type timelineStep struct {
	State string
	Name  string
	When  string
}

// New returns the staff screen's handler. The API it calls is the screen's only source of
// data, and the browser never sees the staff token. Cross-site posts are refused, because
// another site's page must not move a ticket from a staff member's browser.
func New(api API, log *slog.Logger, now func() time.Time, user User) http.Handler {
	s := &server{api: api, log: log, now: now, user: user}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /{$}", s.list)
	mux.HandleFunc("GET /rows", s.rows)
	mux.HandleFunc("GET /search", s.search)
	mux.HandleFunc("GET /tickets/{id}", s.ticket)
	mux.HandleFunc("POST /tickets/{id}/moves", s.move)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFiles))))
	return http.NewCrossOriginProtection().Handler(mux)
}

// list shows every ticket the filters match, newest first.
func (s *server) list(w http.ResponseWriter, r *http.Request) {
	s.showList(w, r, http.StatusOK, "")
}

// showList renders the list page or, with view=board, the board, with the filter from the
// query string and an optional message above the rows. A page that cannot reach the API
// still renders, with the banner and without rows, so the staff member sees what happened.
func (s *server) showList(w http.ResponseWriter, r *http.Request, status int, message string) {
	data := s.baseData(r)
	if r.Header.Get("HX-Request") == "true" {
		// The address bar holds the view and filters, never since, so a reload or a shared
		// link restarts the badge's count. This header overrides hx-push-url="true".
		w.Header().Set("HX-Push-Url", queryURL("/", data.view(), data.Filter, 0, true))
	}
	data.Message = message
	since, err := s.openedSince(r)
	if err == nil {
		var tickets []Ticket
		if tickets, err = s.api.ListTickets(r.Context(), data.Filter); err == nil {
			fillView(&data, since, tickets)
			data.Nav = s.listNav(data)
			s.render(w, status, "list", data)
			return
		}
	}
	s.log.Error("API call failed", "err", err)
	data.Down = true
	data.Banner = banner{Text: apiDownBanner}
	fillView(&data, 0, nil)
	data.Nav = s.listNav(data)
	s.render(w, status, "list", data)
}

// baseData reads the view and the filter from the request, with the status cleared on the
// board, and returns the listData both the page and the poll start from.
func (s *server) baseData(r *http.Request) listData {
	filter := filterFrom(r)
	board := r.URL.Query().Get("view") == "board"
	if board {
		filter.Status = ""
	}
	return listData{
		Now:        s.now(),
		Filter:     filter,
		Board:      board,
		Teams:      teamNames,
		Statuses:   statusList(),
		Priorities: priorityNames,
	}
}

// view names the view in a query string: "board", or "" for the list.
func (d listData) view() string {
	if d.Board {
		return "board"
	}
	return ""
}

// openedSince returns the highest ticket id on a page load, which is where the badge starts
// counting. A page that was given since in its query keeps the point it opened at, so
// changing a filter or the view does not reset the count.
func (s *server) openedSince(r *http.Request) (int64, error) {
	if since, err := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64); err == nil && since > 0 {
		return since, nil
	}
	tickets, err := s.api.ListTickets(r.Context(), Filter{})
	if err != nil {
		return 0, err
	}
	newest := int64(0)
	for _, ticket := range tickets {
		if ticket.ID > newest {
			newest = ticket.ID
		}
	}
	return newest, nil
}

// rows answers the 10-second poll with the view fragment, so the current view and filters
// stay, and with the banner out of band. A poll that cannot reach the API
// sends no view and only the banner, so the rows stay as they were.
func (s *server) rows(w http.ResponseWriter, r *http.Request) {
	data := s.baseData(r)
	since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	tickets, err := s.api.ListTickets(r.Context(), data.Filter)
	if err != nil {
		s.pollFailed(w, err)
		return
	}
	newTickets, err := s.api.ListTickets(r.Context(), Filter{AfterID: since})
	if err != nil {
		s.pollFailed(w, err)
		return
	}
	data.Badge = badge{New: len(newTickets)}
	data.Banner = banner{OOB: true}
	fillView(&data, since, tickets)
	s.render(w, http.StatusOK, "rowsResponse", data)
}

// pollFailed answers a failed poll with no swap and only the banner out of band, so the last
// rows stay and the badge keeps its count. htmx swaps no 4xx or 5xx answer, so this is a 200
// with HX-Reswap: none.
func (s *server) pollFailed(w http.ResponseWriter, err error) {
	s.log.Error("API call failed", "err", err)
	w.Header().Set("HX-Reswap", "none")
	s.render(w, http.StatusOK, "pollFailed", listData{
		Banner: banner{Text: apiDownBanner, OOB: true},
	})
}

// fillView fills the view's links, rows and poll from the filter, the point the page opened
// at, and the tickets the API answered.
func fillView(data *listData, since int64, tickets []Ticket) {
	view := data.view()
	data.Since = since
	data.ListURL = queryURL("/", "", data.Filter, since, false)
	data.BoardURL = queryURL("/", "board", data.Filter, since, false)
	data.PollURL = queryURL("/rows", view, data.Filter, since, true)
	data.Badge.URL = queryURL("/", view, Filter{}, 0, false)
	data.ClearURL = queryURL("/", view, Filter{}, since, false)
	if data.Board {
		data.Columns = boardColumns(tickets)
		data.Count = 0
		for _, column := range data.Columns {
			data.Count += len(column.Tickets)
		}
	} else {
		data.Tickets = tickets
		data.Count = len(tickets)
	}
}

// listNav is the navbar for the list page, with the search's message if there is one.
func (s *server) listNav(data listData) navData {
	return navData{User: s.user, Message: data.Message}
}

// ticketNav is the navbar for a ticket page.
func (s *server) ticketNav() navData {
	return navData{User: s.user}
}

// boardColumns groups the tickets into the four open columns, in life order, and keeps the
// API's newest-first order inside each. Submitted and closed tickets have no column.
func boardColumns(tickets []Ticket) []column {
	columns := make([]column, 0, len(boardStatuses))
	at := make(map[string]int, len(boardStatuses))
	for _, status := range boardStatuses {
		at[status] = len(columns)
		columns = append(columns, column{Status: status, Name: statusName(status)})
	}
	for _, ticket := range tickets {
		if i, ok := at[ticket.Status]; ok {
			columns[i].Tickets = append(columns[i].Tickets, ticket)
		}
	}
	return columns
}

// queryURL builds a link to path with the view, the team, priority and My tickets filters
// and the point the page opened at. The status filter is the list's own, so only a caller
// that stays on the list passes keepStatus.
func queryURL(path, view string, filter Filter, since int64, keepStatus bool) string {
	query := url.Values{}
	if view != "" {
		query.Set("view", view)
	}
	if filter.Team != "" {
		query.Set("team", filter.Team)
	}
	if keepStatus && filter.Status != "" {
		query.Set("status", filter.Status)
	}
	if filter.Priority != "" {
		query.Set("priority", filter.Priority)
	}
	if filter.Mine {
		query.Set("mine", "1")
	}
	if since > 0 {
		query.Set("since", strconv.FormatInt(since, 10))
	}
	if encoded := query.Encode(); encoded != "" {
		return path + "?" + encoded
	}
	return path
}

// ticket shows one ticket with its description, timeline, assignee and resolution note.
func (s *server) ticket(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.showList(w, r, http.StatusNotFound, "No ticket "+r.PathValue("id"))
		return
	}
	ticket, err := s.api.GetTicket(r.Context(), id)
	if err != nil {
		var problem Problem
		if errors.As(err, &problem) && problem.Status == http.StatusNotFound {
			s.showList(w, r, http.StatusNotFound, fmt.Sprintf("No ticket TKT-%04d", id))
			return
		}
		s.apiFailed(w, err)
		return
	}
	data := newTicketData(ticket, "")
	data.Nav = s.ticketNav()
	s.render(w, http.StatusOK, "ticketPage", data)
}

// move makes the ticket page's move and answers with the ticket as it stands, or with the
// API's reason when it refuses the move. It answers 200 either way, so htmx swaps the ticket
// section in place.
func (s *server) move(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "No ticket "+r.PathValue("id"), http.StatusNotFound)
		return
	}
	to := r.PostFormValue("to")
	var ticket Ticket
	if to == "assigned" {
		ticket, err = s.api.AssignToMe(r.Context(), id)
	} else {
		ticket, err = s.api.Move(r.Context(), id, to, r.PostFormValue("note"))
	}
	reason := ""
	if err != nil {
		var problem Problem
		if !errors.As(err, &problem) {
			s.apiFailed(w, err)
			return
		}
		reason = problemReason(problem)
		// Read the ticket again, so the page shows its current state beside the reason.
		ticket, err = s.api.GetTicket(r.Context(), id)
		if err != nil {
			s.apiFailed(w, err)
			return
		}
	}
	data := newTicketData(ticket, reason)
	if r.Header.Get("HX-Request") == "true" {
		s.render(w, http.StatusOK, "ticket", data)
		return
	}
	data.Nav = s.ticketNav()
	s.render(w, http.StatusOK, "ticketPage", data)
}

// newTicketData builds the ticket section's data with the next move the ticket's status
// allows, and the reason to show above it when the API refused the last move.
func newTicketData(ticket Ticket, reason string) ticketData {
	data := ticketData{Ticket: ticket, Reason: reason, Steps: timelineSteps(ticket)}
	if move, ok := nextMoveFor(ticket.Status); ok {
		data.Move = &move
	}
	return data
}

// timelineSteps lists the ticket's events in order as finished steps, with the last as the
// current one, then the statuses it has still to reach, in life order. A closed ticket has
// no current step, because nothing comes after closed.
func timelineSteps(ticket Ticket) []timelineStep {
	steps := make([]timelineStep, 0, len(statusOrder))
	for _, event := range ticket.Events {
		steps = append(steps, timelineStep{State: "done", Name: statusName(event.Status), When: event.At.Format("2 Jan 2006 15:04")})
	}
	if len(steps) > 0 && ticket.Status != "closed" {
		steps[len(steps)-1].State = "current"
	}
	for i, status := range statusOrder {
		if status != ticket.Status {
			continue
		}
		for _, next := range statusOrder[i+1:] {
			steps = append(steps, timelineStep{State: "upcoming", Name: statusName(next), When: "Not yet"})
		}
	}
	return steps
}

// search opens the ticket page for a reference such as TKT-0001, in any case, or for a bare
// number such as 1. A reference with no ticket shows the list page and says so.
func (s *server) search(w http.ResponseWriter, r *http.Request) {
	ref := strings.TrimSpace(r.URL.Query().Get("ref"))
	if ref == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	id, ok := referenceID(ref)
	if !ok {
		s.showList(w, r, http.StatusNotFound, "No ticket "+strings.ToUpper(ref))
		return
	}
	if _, err := s.api.GetTicket(r.Context(), id); err != nil {
		var problem Problem
		if errors.As(err, &problem) && problem.Status == http.StatusNotFound {
			s.showList(w, r, http.StatusNotFound, fmt.Sprintf("No ticket TKT-%04d", id))
			return
		}
		s.apiFailed(w, err)
		return
	}
	http.Redirect(w, r, "/tickets/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// apiFailed logs the cause and tells the browser only that the API could not be reached.
func (s *server) apiFailed(w http.ResponseWriter, err error) {
	s.log.Error("API call failed", "err", err)
	http.Error(w, "Cannot reach the API.", http.StatusBadGateway)
}

// filterFrom reads the filter from the list's query string. Values the API rejects make it
// answer a problem, which shows as the API's reason.
func filterFrom(r *http.Request) Filter {
	query := r.URL.Query()
	mine := query.Get("mine")
	return Filter{
		Team:     query.Get("team"),
		Status:   query.Get("status"),
		Priority: query.Get("priority"),
		Mine:     mine == "1" || mine == "on",
	}
}

// referenceID reads the ticket id out of a reference. "TKT-" is optional and the digits may
// be in any case; nothing else is a reference.
func referenceID(ref string) (int64, bool) {
	digits := strings.TrimPrefix(strings.ToUpper(ref), "TKT-")
	id, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
