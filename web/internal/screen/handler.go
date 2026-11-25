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
)

// server holds what every handler needs.
type server struct {
	api API
	log *slog.Logger
}

// listData is what the list page's template shows.
type listData struct {
	Filter     Filter
	Since      int64
	Tickets    []Ticket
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
	PollURL    string
}

// badge is the "N new" link beside the heading, which opens the current view with no
// filters. The poll sends a copy out of band.
type badge struct {
	New int
	URL string
	OOB bool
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
}

// New returns the staff screen's handler. The API it calls is the screen's only source of
// data, and the browser never sees the staff token. Cross-site posts are refused, because
// another site's page must not move a ticket from a staff member's browser.
func New(api API, log *slog.Logger) http.Handler {
	s := &server{api: api, log: log}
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
	filter := filterFrom(r)
	board := r.URL.Query().Get("view") == "board"
	if board {
		filter.Status = ""
	}
	if r.Header.Get("HX-Request") == "true" {
		// The address bar holds the view and filters, never since, so a reload or a shared
		// link restarts the badge's count. This header overrides hx-push-url="true".
		view := ""
		if board {
			view = "board"
		}
		w.Header().Set("HX-Push-Url", viewURL(view, filter, 0))
	}
	data := listData{
		Filter:     filter,
		Board:      board,
		Message:    message,
		Teams:      teamNames,
		Statuses:   statusList(),
		Priorities: priorityNames,
	}
	since, err := s.openedSince(r)
	if err == nil {
		var tickets []Ticket
		if tickets, err = s.api.ListTickets(r.Context(), filter); err == nil {
			fillView(&data, since, tickets)
			s.render(w, status, "list", data)
			return
		}
	}
	s.log.Error("API call failed", "err", err)
	data.Down = true
	data.Banner = banner{Text: apiDownBanner}
	fillView(&data, 0, nil)
	s.render(w, status, "list", data)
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
// stay, and with the badge and the banner out of band. A poll that cannot reach the API
// sends no view and only the banner, so the rows stay as they were.
func (s *server) rows(w http.ResponseWriter, r *http.Request) {
	board := r.URL.Query().Get("view") == "board"
	filter := filterFrom(r)
	if board {
		filter.Status = ""
	}
	since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	tickets, err := s.api.ListTickets(r.Context(), filter)
	if err != nil {
		s.pollFailed(w, err)
		return
	}
	newTickets, err := s.api.ListTickets(r.Context(), Filter{AfterID: since})
	if err != nil {
		s.pollFailed(w, err)
		return
	}
	data := listData{
		Filter:     filter,
		Board:      board,
		Teams:      teamNames,
		Statuses:   statusList(),
		Priorities: priorityNames,
		Badge:      badge{New: len(newTickets), OOB: true},
		Banner:     banner{OOB: true},
	}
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
	view := ""
	if data.Board {
		view = "board"
	}
	data.Since = since
	data.ListURL = viewURL("", data.Filter, since)
	data.BoardURL = viewURL("board", data.Filter, since)
	data.PollURL = rowsURL(view, data.Filter, since)
	data.Badge.URL = viewURL(view, Filter{}, 0)
	if data.Board {
		data.Columns = boardColumns(tickets)
	} else {
		data.Tickets = tickets
	}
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

// viewURL builds a link to the list, or the board when view is "board", that keeps the team,
// priority and My tickets filters and the point the page opened at. The status filter belongs
// to the list only, so neither link carries it.
func viewURL(view string, filter Filter, since int64) string {
	query := url.Values{}
	if view != "" {
		query.Set("view", view)
	}
	if filter.Team != "" {
		query.Set("team", filter.Team)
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
		return "/?" + encoded
	}
	return "/"
}

// rowsURL builds the poll's target: the same view and filters, plus the point the page
// opened at. The list's status filter is the view's own, so the poll keeps it.
func rowsURL(view string, filter Filter, since int64) string {
	query := url.Values{}
	if view != "" {
		query.Set("view", view)
	}
	if filter.Team != "" {
		query.Set("team", filter.Team)
	}
	if filter.Status != "" {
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
		return "/rows?" + encoded
	}
	return "/rows"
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
	s.render(w, http.StatusOK, "ticketPage", newTicketData(ticket, ""))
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
	s.render(w, http.StatusOK, "ticketPage", data)
}

// newTicketData builds the ticket section's data with the next move the ticket's status
// allows, and the reason to show above it when the API refused the last move.
func newTicketData(ticket Ticket, reason string) ticketData {
	data := ticketData{Ticket: ticket, Reason: reason}
	if move, ok := nextMoveFor(ticket.Status); ok {
		data.Move = &move
	}
	return data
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
