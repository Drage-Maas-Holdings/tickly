// Package api holds the routes. Handlers stay thin: they decode the request, build domain
// types from the store package, call Store methods and encode the answer.
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tickly/backend/internal/store"
)

// MaxBodyBytes is the largest request body the API reads.
const MaxBodyBytes = 1 << 20

// Tokens maps each secret token to a requester or a staff id. The server builds it from
// REQUESTER_TOKEN and STAFF_TOKEN.
type Tokens struct {
	Requesters map[string]int64
	Staff      map[string]int64
}

type createTicketRequest struct {
	Subject     string `json:"subject"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Priority    string `json:"priority"`
}

type assignTicketRequest struct {
	StaffID int64 `json:"staff_id"`
}

type transitionTicketRequest struct {
	To   string `json:"to"`
	Note string `json:"note"`
}

type eventJSON struct {
	Status store.Status `json:"status"`
	At     time.Time    `json:"at"`
}

type ticketJSON struct {
	ID             int64        `json:"id"`
	Reference      string       `json:"reference"`
	Subject        string       `json:"subject"`
	Description    string       `json:"description"`
	Category       string       `json:"category"`
	Priority       string       `json:"priority"`
	Status         store.Status `json:"status"`
	Team           string       `json:"team"`
	AssigneeName   string       `json:"assignee_name,omitempty"`
	ResolutionNote string       `json:"resolution_note,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
	Events         []eventJSON  `json:"events,omitempty"`
}

// New returns the API's handler. Everything it offers sits under /v1/, and /healthz sits
// outside it for the Kubernetes probes.
func New(s store.Store, log *slog.Logger, tokens Tokens) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Ping(r.Context()); err != nil {
			log.Error("store ping failed", "err", err)
			writeProblem(w, http.StatusServiceUnavailable, "Service Unavailable", "")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	// The requester routes sit behind the token check.
	requester := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, requireRequester(tokens, handler))
	}
	requester("GET /v1/tickets", func(w http.ResponseWriter, r *http.Request) {
		tickets, err := s.ListTickets(r.Context(), requesterID(r))
		if err != nil {
			storeFailed(w, log, err)
			return
		}
		out := make([]ticketJSON, 0, len(tickets))
		for _, ticket := range tickets {
			out = append(out, toTicketJSON(ticket))
		}
		writeJSON(w, http.StatusOK, out)
	})
	requester("POST /v1/tickets", func(w http.ResponseWriter, r *http.Request) {
		var req createTicketRequest
		if !decode(w, r, &req) {
			return
		}
		in, err := store.NewTicket(req.Subject, req.Description, req.Category, req.Priority)
		if err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Unprocessable Content", err.Error())
			return
		}
		ticket, err := s.CreateTicket(r.Context(), requesterID(r), in)
		if err != nil {
			if errors.Is(err, store.ErrUnknownCategory) || errors.Is(err, store.ErrUnknownPriority) {
				writeProblem(w, http.StatusUnprocessableEntity, "Unprocessable Content", err.Error())
				return
			}
			storeFailed(w, log, err)
			return
		}
		writeJSON(w, http.StatusCreated, toTicketJSON(ticket))
	})
	requester("GET /v1/tickets/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeProblem(w, http.StatusNotFound, "Not Found", "no ticket with that id")
			return
		}
		ticket, err := s.GetTicket(r.Context(), requesterID(r), id)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeProblem(w, http.StatusNotFound, "Not Found", "no ticket with that id")
				return
			}
			storeFailed(w, log, err)
			return
		}
		writeJSON(w, http.StatusOK, toTicketJSON(ticket))
	})
	requester("POST /v1/tickets/{id}/close", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeProblem(w, http.StatusNotFound, "Not Found", "no ticket with that id")
			return
		}
		if _, err := s.GetTicket(r.Context(), requesterID(r), id); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeProblem(w, http.StatusNotFound, "Not Found", "no ticket with that id")
				return
			}
			storeFailed(w, log, err)
			return
		}
		ticket, err := s.MoveTicket(r.Context(), id, store.StatusClosed, "")
		if err != nil {
			moveFailed(w, log, err)
			return
		}
		writeJSON(w, http.StatusOK, toTicketJSON(ticket))
	})
	mux.HandleFunc("GET /v1/staff/tickets", requireStaff(tokens, func(w http.ResponseWriter, r *http.Request) {
		filter, ok := staffFilter(w, r)
		if !ok {
			return
		}
		tickets, err := s.ListAllTickets(r.Context(), filter)
		if err != nil {
			if errors.Is(err, store.ErrUnknownTeam) || errors.Is(err, store.ErrUnknownStatus) || errors.Is(err, store.ErrUnknownPriority) {
				writeProblem(w, http.StatusUnprocessableEntity, "Unprocessable Content", err.Error())
				return
			}
			storeFailed(w, log, err)
			return
		}
		out := make([]ticketJSON, 0, len(tickets))
		for _, ticket := range tickets {
			out = append(out, toTicketJSON(ticket))
		}
		writeJSON(w, http.StatusOK, out)
	}))
	mux.HandleFunc("GET /v1/staff/tickets/{id}", requireStaff(tokens, func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeProblem(w, http.StatusNotFound, "Not Found", "no ticket with that id")
			return
		}
		ticket, err := s.GetAnyTicket(r.Context(), id)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeProblem(w, http.StatusNotFound, "Not Found", "no ticket with that id")
				return
			}
			storeFailed(w, log, err)
			return
		}
		writeJSON(w, http.StatusOK, toTicketJSON(ticket))
	}))
	mux.HandleFunc("POST /v1/staff/tickets/{id}/assign", requireStaff(tokens, func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeProblem(w, http.StatusNotFound, "Not Found", "no ticket with that id")
			return
		}
		var req assignTicketRequest
		if !decode(w, r, &req) {
			return
		}
		staff := req.StaffID
		if staff == 0 {
			staff = staffID(r)
		}
		ticket, err := s.AssignTicket(r.Context(), id, staff)
		if err != nil {
			moveFailed(w, log, err)
			return
		}
		writeJSON(w, http.StatusOK, toTicketJSON(ticket))
	}))
	mux.HandleFunc("POST /v1/staff/tickets/{id}/transitions", requireStaff(tokens, func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeProblem(w, http.StatusNotFound, "Not Found", "no ticket with that id")
			return
		}
		var req transitionTicketRequest
		if !decode(w, r, &req) {
			return
		}
		to := store.Status(req.To)
		if !store.KnownStatus(to) {
			writeProblem(w, http.StatusUnprocessableEntity, "Unprocessable Content", "the status is not one of the list")
			return
		}
		ticket, err := s.MoveTicket(r.Context(), id, to, req.Note)
		if err != nil {
			moveFailed(w, log, err)
			return
		}
		writeJSON(w, http.StatusOK, toTicketJSON(ticket))
	}))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, http.StatusNotFound, "Not Found", "no route for "+r.Method+" "+r.URL.Path)
	})
	return logRequests(log, mux)
}

// toTicketJSON builds the caller's view of a ticket. The reference is built here and never
// stored.
func toTicketJSON(ticket store.Ticket) ticketJSON {
	out := ticketJSON{
		ID:             ticket.ID,
		Reference:      fmt.Sprintf("TKT-%04d", ticket.ID),
		Subject:        ticket.Subject,
		Description:    ticket.Description,
		Category:       ticket.Category,
		Priority:       ticket.Priority,
		Status:         ticket.Status,
		Team:           ticket.Team,
		AssigneeName:   ticket.AssigneeName,
		ResolutionNote: ticket.ResolutionNote,
		CreatedAt:      ticket.CreatedAt,
	}
	for _, event := range ticket.Events {
		out.Events = append(out.Events, eventJSON{Status: event.Status, At: event.At})
	}
	return out
}

// requesterKey carries the caller's requester id from the token check to the handler.
type requesterKey struct{}

// requireRequester answers 401 for a missing or unknown token and 403 for a staff token,
// and otherwise calls next with the requester id in the request context.
func requireRequester(tokens Tokens, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		id, ok := tokenID(token, tokens.Requesters)
		if !ok {
			if _, staff := tokenID(token, tokens.Staff); staff {
				writeProblem(w, http.StatusForbidden, "Forbidden", "this route is for a requester")
				return
			}
			writeProblem(w, http.StatusUnauthorized, "Unauthorized", "a requester token is needed")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), requesterKey{}, id)))
	}
}

// requesterID returns the caller's requester id, which requireRequester reads from the token.
func requesterID(r *http.Request) int64 {
	id, _ := r.Context().Value(requesterKey{}).(int64)
	return id
}

// requireStaff answers 401 for a missing or unknown token and 403 for a requester token,
// and otherwise calls next with the staff id in the request context.
func requireStaff(tokens Tokens, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if id, ok := tokenID(token, tokens.Staff); ok {
			next(w, r.WithContext(context.WithValue(r.Context(), staffKey{}, id)))
			return
		}
		if _, requester := tokenID(token, tokens.Requesters); requester {
			writeProblem(w, http.StatusForbidden, "Forbidden", "this route is for staff")
			return
		}
		writeProblem(w, http.StatusUnauthorized, "Unauthorized", "a staff token is needed")
	}
}

// staffKey carries the caller's staff id from the token check to the handler.
type staffKey struct{}

// staffID returns the caller's staff id, which requireStaff reads from the token.
func staffID(r *http.Request) int64 {
	id, _ := r.Context().Value(staffKey{}).(int64)
	return id
}

// staffFilter reads the staff list's query parameters. It writes the problem and returns
// false when one of them is not understood.
func staffFilter(w http.ResponseWriter, r *http.Request) (store.TicketFilter, bool) {
	q := r.URL.Query()
	filter := store.TicketFilter{Team: q.Get("team"), Status: q.Get("status"), Priority: q.Get("priority")}
	if after := q.Get("after"); after != "" {
		id, err := strconv.ParseInt(after, 10, 64)
		if err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Unprocessable Content", "after must be a whole number")
			return store.TicketFilter{}, false
		}
		filter.AfterID = id
	}
	switch assignee := q.Get("assignee"); assignee {
	case "":
	case "me":
		filter.AssigneeID = staffID(r)
	default:
		writeProblem(w, http.StatusUnprocessableEntity, "Unprocessable Content", "assignee must be me")
		return store.TicketFilter{}, false
	}
	return filter, true
}

// bearerToken returns the token after "Bearer ", or "" when the header is not that.
func bearerToken(r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return ""
	}
	return token
}

// tokenID looks a token up in the map, comparing every entry in constant time.
func tokenID(token string, ids map[string]int64) (int64, bool) {
	var id int64
	found := false
	for known, knownID := range ids {
		if subtle.ConstantTimeCompare([]byte(token), []byte(known)) == 1 {
			id = knownID
			found = true
		}
	}
	return id, found
}

// decode reads one JSON object with no unknown fields. It writes the problem and returns
// false when the body is not that.
func decode(w http.ResponseWriter, r *http.Request, into any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeProblem(w, http.StatusRequestEntityTooLarge, "Content Too Large", "")
			return false
		}
		writeProblem(w, http.StatusBadRequest, "Bad Request", "the body must be one JSON object: "+err.Error())
		return false
	}
	if dec.More() {
		writeProblem(w, http.StatusBadRequest, "Bad Request", "the body must be one JSON object")
		return false
	}
	return true
}

// storeFailed logs the cause and tells the caller nothing about it.
func storeFailed(w http.ResponseWriter, log *slog.Logger, err error) {
	log.Error("store call failed", "err", err)
	writeProblem(w, http.StatusInternalServerError, "Internal Server Error", "")
}

// moveFailed writes the problem for a refused or failed staff move.
func moveFailed(w http.ResponseWriter, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeProblem(w, http.StatusNotFound, "Not Found", "no ticket with that id")
	case errors.Is(err, store.ErrMoveNotAllowed):
		writeProblem(w, http.StatusConflict, "Conflict", err.Error())
	case errors.Is(err, store.ErrNoteRequired), errors.Is(err, store.ErrUnknownStaff):
		writeProblem(w, http.StatusUnprocessableEntity, "Unprocessable Content", err.Error())
	default:
		storeFailed(w, log, err)
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func logRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path == "/healthz" && rec.status == http.StatusOK {
			return // the probes call it every few seconds
		}
		log.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration", time.Since(start))
	})
}
