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
	Tickets    []Ticket
	Columns    []column
	Board      bool
	Message    string
	Teams      []string
	Statuses   []named
	Priorities []named
	ListURL    string
	BoardURL   string
}

// column is one board column: a status with the tickets that sit in it.
type column struct {
	Status  string
	Name    string
	Tickets []Ticket
}

// ticketData is what the ticket page's template shows.
type ticketData struct {
	Ticket Ticket
}

// New returns the staff screen's handler. The API it calls is the screen's only source of
// data, and the browser never sees the staff token.
func New(api API, log *slog.Logger) http.Handler {
	s := &server{api: api, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /{$}", s.list)
	mux.HandleFunc("GET /search", s.search)
	mux.HandleFunc("GET /tickets/{id}", s.ticket)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFiles))))
	return mux
}

// list shows every ticket the filters match, newest first.
func (s *server) list(w http.ResponseWriter, r *http.Request) {
	s.showList(w, r, http.StatusOK, "")
}

// showList renders the list page or, with view=board, the board, with the filter from the
// query string and an optional message above the rows.
func (s *server) showList(w http.ResponseWriter, r *http.Request, status int, message string) {
	filter := filterFrom(r)
	board := r.URL.Query().Get("view") == "board"
	if board {
		filter.Status = ""
	}
	tickets, err := s.api.ListTickets(r.Context(), filter)
	if err != nil {
		s.apiFailed(w, err)
		return
	}
	data := listData{
		Filter:     filter,
		Board:      board,
		Message:    message,
		Teams:      teamNames,
		Statuses:   statusList(),
		Priorities: priorityNames,
		ListURL:    viewURL("", filter),
		BoardURL:   viewURL("board", filter),
	}
	if board {
		data.Columns = boardColumns(tickets)
	} else {
		data.Tickets = tickets
	}
	s.render(w, status, "list", data)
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
// priority and My tickets filters. The status filter belongs to the list only, so neither
// link carries it.
func viewURL(view string, filter Filter) string {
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
	if encoded := query.Encode(); encoded != "" {
		return "/?" + encoded
	}
	return "/"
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
	s.render(w, http.StatusOK, "ticket", ticketData{Ticket: ticket})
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
