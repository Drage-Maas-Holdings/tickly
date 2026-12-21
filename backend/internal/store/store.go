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
	// ErrMoveNotAllowed is returned for a status change the state machine refuses.
	ErrMoveNotAllowed = errors.New("the move is not allowed")
	// ErrNoteRequired is returned when a ticket is resolved without a resolution note.
	ErrNoteRequired = errors.New("a resolution note is required")
	// ErrUnknownStaff is returned when a staff user is not one of the seeded list.
	ErrUnknownStaff = errors.New("the staff user is not one of the list")
	// ErrUnknownTeam is returned when a team is not one of the seeded list.
	ErrUnknownTeam = errors.New("the team is not one of the list")
	// ErrUnknownStatus is returned when a status is not one of the six.
	ErrUnknownStatus = errors.New("the status is not one of the list")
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
	AssigneeName   string
	ResolutionNote string
	CreatedAt      time.Time
	Events         []Event
}

// TicketFilter narrows the staff list. An empty field or a zero id leaves that filter out,
// and every field that is set must match. Team is the team's name, Status and Priority are
// their keys.
type TicketFilter struct {
	Team       string
	Status     string
	Priority   string
	AssigneeID int64
	AfterID    int64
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
	// ListAllTickets returns every requester's tickets that match the filter, newest first,
	// without events.
	ListAllTickets(ctx context.Context, filter TicketFilter) ([]Ticket, error)
	// GetAnyTicket returns any requester's ticket with its events, oldest first.
	GetAnyTicket(ctx context.Context, id int64) (Ticket, error)
	// AssignTicket moves a triaged ticket to assigned, names the staff user and records the
	// event, in one transaction. It returns the ticket with its events.
	AssignTicket(ctx context.Context, id, staffID int64) (Ticket, error)
	// MoveTicket moves a ticket one step forward, recording the event in the same
	// transaction. It returns the ticket with its events.
	MoveTicket(ctx context.Context, id int64, to Status, note string) (Ticket, error)
	// Ping reports whether the store can serve requests. /healthz calls it.
	Ping(ctx context.Context) error
}

// allowedMoves holds the only status changes the state machine allows, one step forward.
var allowedMoves = map[Status]Status{
	StatusTriaged:    StatusAssigned,
	StatusAssigned:   StatusInProgress,
	StatusInProgress: StatusResolved,
	StatusResolved:   StatusClosed,
}

// CheckMove reports whether a ticket may move from one status to another. Moves go forward
// one step at a time, and resolving needs a resolution note.
func CheckMove(from, to Status, note string) error {
	if next, ok := allowedMoves[from]; !ok || next != to {
		return ErrMoveNotAllowed
	}
	if to == StatusResolved && strings.TrimSpace(note) == "" {
		return ErrNoteRequired
	}
	return nil
}

// KnownStatus reports whether s is one of the six statuses.
func KnownStatus(s Status) bool {
	switch s {
	case StatusSubmitted, StatusTriaged, StatusAssigned, StatusInProgress, StatusResolved, StatusClosed:
		return true
	}
	return false
}

// subjectIsValid reports whether a trimmed subject is 1 to MaxSubjectLength characters.
func subjectIsValid(subject string) bool {
	return subject != "" && utf8.RuneCountInString(subject) <= MaxSubjectLength
}
