// Package storetest is the contract every Store adapter passes. Each adapter has a test
// that calls Run with a function returning a fresh, empty store.
package storetest

import (
	"context"
	"errors"
	"testing"

	"tickly/backend/internal/store"
)

// Run runs every contract test against stores made by fresh.
func Run(t *testing.T, fresh func(t *testing.T) store.Store) {
	t.Helper()
	ctx := context.Background()

	t.Run("a Hardware ticket is routed to Field support and triaged", func(t *testing.T) {
		s := fresh(t)
		ticket, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "hardware", "high"))
		if err != nil {
			t.Fatal(err)
		}
		if ticket.Team != "Field support" {
			t.Errorf("team is %q, want %q", ticket.Team, "Field support")
		}
		if ticket.Status != store.StatusTriaged {
			t.Errorf("status is %q, want %q", ticket.Status, store.StatusTriaged)
		}
		if len(ticket.Events) != 2 || ticket.Events[0].Status != store.StatusSubmitted || ticket.Events[1].Status != store.StatusTriaged {
			t.Fatalf("events are %+v, want submitted then triaged", ticket.Events)
		}
	})

	t.Run("each category goes to its team", func(t *testing.T) {
		s := fresh(t)
		for _, c := range []struct{ category, team string }{
			{"access", "Service desk"},
			{"hardware", "Field support"},
			{"software", "Applications"},
			{"other", "Service desk"},
		} {
			ticket, err := s.CreateTicket(ctx, 1, ticketIn(t, "A ticket", c.category, "low"))
			if err != nil {
				t.Fatalf("category %q: %v", c.category, err)
			}
			if ticket.Team != c.team {
				t.Errorf("category %q goes to %q, want %q", c.category, ticket.Team, c.team)
			}
		}
	})

	t.Run("an unknown category or priority is refused and nothing is stored", func(t *testing.T) {
		s := fresh(t)
		if _, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "printers", "high")); !errors.Is(err, store.ErrUnknownCategory) {
			t.Errorf("an unknown category gave %v, want ErrUnknownCategory", err)
		}
		if _, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "hardware", "urgent")); !errors.Is(err, store.ErrUnknownPriority) {
			t.Errorf("an unknown priority gave %v, want ErrUnknownPriority", err)
		}
		tickets, err := s.ListTickets(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(tickets) != 0 {
			t.Fatalf("got %d tickets, want 0", len(tickets))
		}
	})

	t.Run("a requester lists only their own tickets", func(t *testing.T) {
		s := fresh(t)
		for _, subject := range []string{"Printer jams", "Cannot sign in"} {
			if _, err := s.CreateTicket(ctx, 1, ticketIn(t, subject, "hardware", "high")); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.CreateTicket(ctx, 2, ticketIn(t, "Screen flickers", "software", "low")); err != nil {
			t.Fatal(err)
		}
		tickets, err := s.ListTickets(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(tickets) != 2 {
			t.Fatalf("got %d tickets, want 2", len(tickets))
		}
		for _, want := range []string{"Printer jams", "Cannot sign in"} {
			found := false
			for _, ticket := range tickets {
				if ticket.Subject == want {
					found = true
				}
			}
			if !found {
				t.Errorf("the list is missing %q: %+v", want, tickets)
			}
		}
	})

	t.Run("another requester's ticket is not found", func(t *testing.T) {
		s := fresh(t)
		theirs, err := s.CreateTicket(ctx, 2, ticketIn(t, "Screen flickers", "software", "low"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.GetTicket(ctx, 1, theirs.ID); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("another requester's ticket gave %v, want ErrNotFound", err)
		}
		if _, err := s.GetTicket(ctx, 1, 999); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("a missing ticket gave %v, want ErrNotFound", err)
		}
	})

	t.Run("a ticket's events are oldest first with times", func(t *testing.T) {
		s := fresh(t)
		made, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "hardware", "high"))
		if err != nil {
			t.Fatal(err)
		}
		ticket, err := s.GetTicket(ctx, 1, made.ID)
		if err != nil {
			t.Fatal(err)
		}
		if len(ticket.Events) != 2 || ticket.Events[0].Status != store.StatusSubmitted || ticket.Events[1].Status != store.StatusTriaged {
			t.Fatalf("events are %+v, want submitted then triaged", ticket.Events)
		}
		for i, event := range ticket.Events {
			if event.At.IsZero() {
				t.Errorf("event %d has no time", i)
			}
		}
		if ticket.Events[0].At.After(ticket.Events[1].At) {
			t.Error("the submitted event is after the triaged one")
		}
	})

	t.Run("a store answers ping", func(t *testing.T) {
		if err := fresh(t).Ping(ctx); err != nil {
			t.Fatal(err)
		}
	})
}

// ticketIn builds a TicketInput, failing the test when NewTicket refuses it.
func ticketIn(t *testing.T, subject, category, priority string) store.TicketInput {
	t.Helper()
	in, err := store.NewTicket(subject, "", category, priority)
	if err != nil {
		t.Fatal(err)
	}
	return in
}
