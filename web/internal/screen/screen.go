// Package screen renders the staff web screen and asks the API for its data through the API
// interface. The handlers, templates and static files live here; the HTTP adapter is in
// internal/apiclient and the tests use an in-memory fake.
package screen

import (
	"context"
	"time"
)

// Ticket is one ticket as the screen shows it. The API builds the reference from the id.
type Ticket struct {
	ID             int64
	Reference      string
	Subject        string
	Description    string
	Category       string
	Priority       string
	Status         string
	Team           string
	AssigneeName   string
	ResolutionNote string
	CreatedAt      time.Time
	Events         []Event
}

// Event is one entry in a ticket's timeline.
type Event struct {
	Status string
	At     time.Time
}

// Filter narrows the list. An empty field leaves that filter out, Mine keeps only the
// ticket the staff token's user is assigned, and AfterID keeps only tickets newer than that
// id, which is how the screen counts the tickets submitted since the page opened.
type Filter struct {
	Team     string
	Status   string
	Priority string
	Mine     bool
	AfterID  int64
}

// IsSet reports whether the staff member has set a filter, which decides whether the screen
// offers Clear filters and which message an empty list shows. AfterID is not a filter: it is
// the point the badge counts from.
func (f Filter) IsSet() bool {
	return f.Team != "" || f.Status != "" || f.Priority != "" || f.Mine
}

// Problem is the API's RFC 9457 problem details answer.
type Problem struct {
	Status int
	Title  string
	Detail string
}

// Error returns the API's detail, or its title when it gave no detail.
func (p Problem) Error() string {
	if p.Detail != "" {
		return p.Detail
	}
	return p.Title
}

// API is the port the screen needs from the API. ListTickets returns the newest first, and
// GetTicket returns a Problem with status 404 for a ticket that does not exist. AssignToMe
// assigns a triaged ticket to the staff token's user, and Move moves a ticket one step
// forward; both return the ticket with its events, or a Problem when the API refuses.
type API interface {
	ListTickets(ctx context.Context, filter Filter) ([]Ticket, error)
	GetTicket(ctx context.Context, id int64) (Ticket, error)
	AssignToMe(ctx context.Context, id int64) (Ticket, error)
	Move(ctx context.Context, id int64, to, note string) (Ticket, error)
}
