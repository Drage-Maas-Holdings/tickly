package store

import (
	"context"
	"sync"
	"time"
)

// Memory keeps tickets in memory. The handler tests use it, and it is the reference the
// contract suite checks SQLite against. The server never uses it.
type Memory struct {
	mu      sync.Mutex
	tickets []Ticket
	nextID  int64
	now     func() time.Time
}

// NewMemory returns an empty store.
func NewMemory() *Memory {
	return &Memory{nextID: 1, now: func() time.Time { return time.Now().UTC() }}
}

// categoryTeams is the memory copy of the categories and their teams that migration 0002
// seeds. The routing contract test keeps the two in step.
var categoryTeams = map[string]string{
	"access":   "Service desk",
	"hardware": "Field support",
	"software": "Applications",
	"other":    "Service desk",
}

// knownPriorities is the memory copy of the priorities that migration 0002 seeds.
var knownPriorities = map[string]bool{"low": true, "medium": true, "high": true}

// knownStaff is the memory copy of the staff users that migration 0002 seeds.
var knownStaff = map[int64]bool{1: true}

// CreateTicket stores a new ticket.
func (m *Memory) CreateTicket(_ context.Context, requesterID int64, in TicketInput) (Ticket, error) {
	team, ok := categoryTeams[in.Category]
	if !ok {
		return Ticket{}, ErrUnknownCategory
	}
	if !knownPriorities[in.Priority] {
		return Ticket{}, ErrUnknownPriority
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	ticket := Ticket{
		ID:          m.nextID,
		RequesterID: requesterID,
		Subject:     in.Subject,
		Description: in.Description,
		Category:    in.Category,
		Priority:    in.Priority,
		Status:      StatusTriaged,
		Team:        team,
		CreatedAt:   now,
		Events: []Event{
			{Status: StatusSubmitted, At: now},
			{Status: StatusTriaged, At: now},
		},
	}
	m.nextID++
	m.tickets = append(m.tickets, ticket)
	return ticket, nil
}

// ListTickets returns the requester's tickets, newest first.
func (m *Memory) ListTickets(_ context.Context, requesterID int64) ([]Ticket, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	tickets := []Ticket{}
	for i := len(m.tickets) - 1; i >= 0; i-- {
		ticket := m.tickets[i]
		if ticket.RequesterID != requesterID {
			continue
		}
		ticket.Events = nil
		tickets = append(tickets, ticket)
	}
	return tickets, nil
}

// GetTicket returns one of the requester's tickets with its events.
func (m *Memory) GetTicket(_ context.Context, requesterID, id int64) (Ticket, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ticket := range m.tickets {
		if ticket.ID == id && ticket.RequesterID == requesterID {
			ticket.Events = append([]Event(nil), ticket.Events...)
			return ticket, nil
		}
	}
	return Ticket{}, ErrNotFound
}

// Ping always succeeds.
func (m *Memory) Ping(_ context.Context) error { return nil }

// AssignTicket moves a triaged ticket to assigned.
func (m *Memory) AssignTicket(_ context.Context, id, staffID int64) (Ticket, error) {
	return m.move(id, StatusAssigned, "", true, staffID)
}

// MoveTicket moves a ticket one step forward.
func (m *Memory) MoveTicket(_ context.Context, id int64, to Status, note string) (Ticket, error) {
	return m.move(id, to, note, false, 0)
}

// move is the one move of a ticket, under the mutex. With assign set, it also names staffID
// as the assignee. Without it, a move to assigned is refused.
func (m *Memory) move(id int64, to Status, note string, assign bool, staffID int64) (Ticket, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.tickets {
		ticket := m.tickets[i]
		if ticket.ID != id {
			continue
		}
		if assign {
			if !knownStaff[staffID] {
				return Ticket{}, ErrUnknownStaff
			}
		} else if to == StatusAssigned {
			return Ticket{}, ErrMoveNotAllowed
		}
		if err := CheckMove(ticket.Status, to, note); err != nil {
			return Ticket{}, err
		}
		ticket.Status = to
		if assign {
			ticket.Assignee = staffID
		}
		if to == StatusResolved {
			ticket.ResolutionNote = note
		}
		ticket.Events = append(ticket.Events, Event{Status: to, At: m.now()})
		m.tickets[i] = ticket
		ticket.Events = append([]Event(nil), ticket.Events...)
		return ticket, nil
	}
	return Ticket{}, ErrNotFound
}
