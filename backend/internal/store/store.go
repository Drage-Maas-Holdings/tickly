// Package store holds the domain types, the ticket rules and the Store interface that the
// API calls.
//
// The API never names a database. Each backend is an adapter in this package that
// satisfies Store and passes the contract suite in storetest. cmd/server/main.go is the
// only file that picks an adapter.
package store

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// MaxSubjectLength is the longest ticket subject, in characters.
	MaxSubjectLength = 200
	// MaxDescriptionLength is the longest ticket description, in characters.
	MaxDescriptionLength = 5000
)

var (
	// ErrNotFound is returned when a ticket does not exist or belongs to another requester.
	ErrNotFound = errors.New("not found")
	// ErrUnknownCategory is returned when a category is not one of the seeded list.
	ErrUnknownCategory = errors.New("the category is not one of the list")
	// ErrUnknownPriority is returned when a priority is not one of the seeded list.
	ErrUnknownPriority = errors.New("the priority is not one of the list")
	// ErrInvalidSubject is returned for an empty or too long subject.
	ErrInvalidSubject = errors.New("the subject must be 1 to 200 characters")
	// ErrInvalidDescription is returned for a description that is too long.
	ErrInvalidDescription = errors.New("the description must be at most 5000 characters")
)

// Status is where a ticket sits in its life. Only the server sets one, and CheckMove holds
// the moves it allows.
type Status string

// The six statuses. Moves go forward one step at a time.
const (
	StatusSubmitted  Status = "submitted"
	StatusTriaged    Status = "triaged"
	StatusAssigned   Status = "assigned"
	StatusInProgress Status = "in_progress"
	StatusResolved   Status = "resolved"
	StatusClosed     Status = "closed"
)

// Event is one entry in a ticket's history. History is append-only.
type Event struct {
	Status Status
	At     time.Time
}

// TicketInput is a checked subject and description with the category and priority the
// requester chose. Build one with NewTicket.
type TicketInput struct {
	Subject     string
	Description string
	Category    string
	Priority    string
}

// NewTicket trims the subject and checks its length, and checks the description's length.
func NewTicket(subject, description, category, priority string) (TicketInput, error) {
	subject = strings.TrimSpace(subject)
	if !subjectIsValid(subject) {
		return TicketInput{}, ErrInvalidSubject
	}
	if utf8.RuneCountInString(description) > MaxDescriptionLength {
		return TicketInput{}, ErrInvalidDescription
	}
	return TicketInput{Subject: subject, Description: description, Category: category, Priority: priority}, nil
}

// Ticket is one stored ticket. Events is filled by GetTicket and left empty by ListTickets.
type Ticket struct {
	ID             int64
	RequesterID    int64
	Subject        string
	Description    string
	Category       string
	Priority       string
	Status         Status
	Team           string
	Assignee       int64
	ResolutionNote string
	CreatedAt      time.Time
	Events         []Event
}

// Store is every read and write the API needs. Its methods are operations, not queries.
type Store interface {
	// CreateTicket routes the ticket by category and stores it as triaged, with a submitted
	// and a triaged event.
	CreateTicket(ctx context.Context, requesterID int64, in TicketInput) (Ticket, error)
	// ListTickets returns the requester's tickets, newest first, without events.
	ListTickets(ctx context.Context, requesterID int64) ([]Ticket, error)
	// GetTicket returns one of the requester's tickets with its events, oldest first.
	GetTicket(ctx context.Context, requesterID, id int64) (Ticket, error)
	// Ping reports whether the store can serve requests. /healthz calls it.
	Ping(ctx context.Context) error
}

// subjectIsValid reports whether a trimmed subject is 1 to MaxSubjectLength characters.
func subjectIsValid(subject string) bool {
	return subject != "" && utf8.RuneCountInString(subject) <= MaxSubjectLength
}
