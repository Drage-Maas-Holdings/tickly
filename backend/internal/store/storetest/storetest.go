// Package storetest is the contract every Store adapter passes. Each adapter has a test
// that calls Run with a function returning a fresh, empty store.
package storetest

import (
	"context"
	"errors"
	"fmt"
	"sync"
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

	t.Run("assigning a triaged ticket", func(t *testing.T) {
		s := fresh(t)
		made, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "hardware", "high"))
		if err != nil {
			t.Fatal(err)
		}
		ticket, err := s.AssignTicket(ctx, made.ID, 1)
		if err != nil {
			t.Fatal(err)
		}
		if ticket.Status != store.StatusAssigned {
			t.Errorf("status is %q, want %q", ticket.Status, store.StatusAssigned)
		}
		if ticket.Assignee != 1 {
			t.Errorf("assignee is %d, want 1", ticket.Assignee)
		}
		got, err := s.GetTicket(ctx, 1, made.ID)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Events) != 3 || got.Events[2].Status != store.StatusAssigned {
			t.Fatalf("events are %+v, want the last one assigned", got.Events)
		}
	})

	t.Run("assigning to an unknown staff user is refused", func(t *testing.T) {
		s := fresh(t)
		made, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "hardware", "high"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AssignTicket(ctx, made.ID, 99); !errors.Is(err, store.ErrUnknownStaff) {
			t.Errorf("assigning to staff 99 gave %v, want ErrUnknownStaff", err)
		}
		ticket, err := s.GetTicket(ctx, 1, made.ID)
		if err != nil {
			t.Fatal(err)
		}
		if ticket.Status != store.StatusTriaged {
			t.Errorf("status is %q, want %q", ticket.Status, store.StatusTriaged)
		}
		if len(ticket.Events) != 2 {
			t.Errorf("got %d events, want 2", len(ticket.Events))
		}
	})

	t.Run("a ticket moves to closed", func(t *testing.T) {
		s := fresh(t)
		made, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "hardware", "high"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AssignTicket(ctx, made.ID, 1); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			to   store.Status
			note string
		}{
			{store.StatusInProgress, ""},
			{store.StatusResolved, "Replaced the toner"},
			{store.StatusClosed, ""},
		} {
			if _, err := s.MoveTicket(ctx, made.ID, c.to, c.note); err != nil {
				t.Fatalf("moving to %s: %v", c.to, err)
			}
		}
		ticket, err := s.GetTicket(ctx, 1, made.ID)
		if err != nil {
			t.Fatal(err)
		}
		if ticket.Status != store.StatusClosed {
			t.Errorf("status is %q, want %q", ticket.Status, store.StatusClosed)
		}
		if ticket.ResolutionNote != "Replaced the toner" {
			t.Errorf("resolution note is %q, want %q", ticket.ResolutionNote, "Replaced the toner")
		}
		want := []store.Status{
			store.StatusSubmitted, store.StatusTriaged, store.StatusAssigned,
			store.StatusInProgress, store.StatusResolved, store.StatusClosed,
		}
		if len(ticket.Events) != len(want) {
			t.Fatalf("events are %+v, want %v", ticket.Events, want)
		}
		for i, status := range want {
			if ticket.Events[i].Status != status {
				t.Errorf("event %d is %q, want %q", i, ticket.Events[i].Status, status)
			}
		}
	})

	t.Run("a refused move changes nothing", func(t *testing.T) {
		s := fresh(t)
		triaged, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "hardware", "high"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.MoveTicket(ctx, triaged.ID, store.StatusClosed, ""); !errors.Is(err, store.ErrMoveNotAllowed) {
			t.Errorf("triaged to closed gave %v, want ErrMoveNotAllowed", err)
		}
		got, err := s.GetTicket(ctx, 1, triaged.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != store.StatusTriaged || len(got.Events) != 2 {
			t.Errorf("after a refused move the ticket is %q with %d events, want triaged with 2", got.Status, len(got.Events))
		}

		progress, err := s.CreateTicket(ctx, 1, ticketIn(t, "Cannot sign in", "software", "low"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AssignTicket(ctx, progress.ID, 1); err != nil {
			t.Fatal(err)
		}
		if _, err := s.MoveTicket(ctx, progress.ID, store.StatusInProgress, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := s.MoveTicket(ctx, progress.ID, store.StatusResolved, ""); !errors.Is(err, store.ErrNoteRequired) {
			t.Errorf("resolving with no note gave %v, want ErrNoteRequired", err)
		}
		got, err = s.GetTicket(ctx, 1, progress.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != store.StatusInProgress || len(got.Events) != 4 {
			t.Errorf("after a refused move the ticket is %q with %d events, want in_progress with 4", got.Status, len(got.Events))
		}
	})

	t.Run("moving a ticket to assigned is refused", func(t *testing.T) {
		s := fresh(t)
		made, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "hardware", "high"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.MoveTicket(ctx, made.ID, store.StatusAssigned, ""); !errors.Is(err, store.ErrMoveNotAllowed) {
			t.Errorf("moving to assigned gave %v, want ErrMoveNotAllowed", err)
		}
		got, err := s.GetTicket(ctx, 1, made.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != store.StatusTriaged || len(got.Events) != 2 || got.Assignee != 0 {
			t.Errorf("after a refused move the ticket is %q with %d events and assignee %d, want triaged with 2 and 0", got.Status, len(got.Events), got.Assignee)
		}
	})

	t.Run("only one of two simultaneous moves succeeds", func(t *testing.T) {
		s := fresh(t)
		made, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "hardware", "high"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AssignTicket(ctx, made.ID, 1); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		start := make(chan struct{})
		errs := make(chan error, 10)
		for range 10 {
			wg.Go(func() {
				<-start
				_, err := s.MoveTicket(ctx, made.ID, store.StatusInProgress, "")
				errs <- err
			})
		}
		close(start)
		wg.Wait()
		close(errs)
		succeeded := 0
		for err := range errs {
			switch {
			case err == nil:
				succeeded++
			case !errors.Is(err, store.ErrMoveNotAllowed):
				t.Errorf("a simultaneous move gave %v, want nil or ErrMoveNotAllowed", err)
			}
		}
		if succeeded != 1 {
			t.Errorf("%d moves succeeded, want exactly 1", succeeded)
		}
		ticket, err := s.GetTicket(ctx, 1, made.ID)
		if err != nil {
			t.Fatal(err)
		}
		if ticket.Status != store.StatusInProgress {
			t.Errorf("status is %q, want %q", ticket.Status, store.StatusInProgress)
		}
		progress := 0
		for _, event := range ticket.Events {
			if event.Status == store.StatusInProgress {
				progress++
			}
		}
		if progress != 1 {
			t.Errorf("the timeline holds %d in_progress events, want 1", progress)
		}
	})

	t.Run("moving a missing ticket is not found", func(t *testing.T) {
		s := fresh(t)
		if _, err := s.AssignTicket(ctx, 999, 1); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("assigning ticket 999 gave %v, want ErrNotFound", err)
		}
		if _, err := s.MoveTicket(ctx, 999, store.StatusInProgress, ""); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("moving ticket 999 gave %v, want ErrNotFound", err)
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

	t.Run("tickets are listed newest first", func(t *testing.T) {
		s := fresh(t)
		for _, subject := range []string{"Printer jams", "Cannot sign in"} {
			if _, err := s.CreateTicket(ctx, 1, ticketIn(t, subject, "hardware", "high")); err != nil {
				t.Fatal(err)
			}
		}
		tickets, err := s.ListTickets(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(tickets) != 2 || tickets[0].Subject != "Cannot sign in" || tickets[1].Subject != "Printer jams" {
			t.Fatalf("tickets are %+v, want Cannot sign in then Printer jams", tickets)
		}
	})

	t.Run("staff list filters by team, status, priority and assignee, combined", func(t *testing.T) {
		s := fresh(t)
		for _, c := range []struct{ category, priority string }{
			{"hardware", "high"},
			{"hardware", "low"},
			{"access", "high"},
			{"software", "low"},
		} {
			if _, err := s.CreateTicket(ctx, 1, ticketIn(t, "A ticket", c.category, c.priority)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.AssignTicket(ctx, 3, 1); err != nil {
			t.Fatal(err)
		}
		subjects := func(filter store.TicketFilter) []string {
			t.Helper()
			tickets, err := s.ListAllTickets(ctx, filter)
			if err != nil {
				t.Fatal(err)
			}
			var out []string
			for _, ticket := range tickets {
				out = append(out, fmt.Sprintf("%s/%s", ticket.Team, ticket.Priority))
			}
			return out
		}
		if got := subjects(store.TicketFilter{Team: "Field support", Priority: "high"}); len(got) != 1 || got[0] != "Field support/high" {
			t.Errorf("team and priority gave %v, want only Field support/high", got)
		}
		if got := subjects(store.TicketFilter{AssigneeID: 1}); len(got) != 1 || got[0] != "Service desk/high" {
			t.Errorf("assignee 1 gave %v, want only Service desk/high", got)
		}
		if got := subjects(store.TicketFilter{}); len(got) != 4 {
			t.Errorf("no filter gave %v, want all four", got)
		}
	})

	t.Run("staff list is newest first and after returns only newer tickets", func(t *testing.T) {
		s := fresh(t)
		for _, subject := range []string{"Printer jams", "Cannot sign in", "Screen flickers"} {
			if _, err := s.CreateTicket(ctx, 1, ticketIn(t, subject, "hardware", "high")); err != nil {
				t.Fatal(err)
			}
		}
		ids := func(filter store.TicketFilter) []int64 {
			t.Helper()
			tickets, err := s.ListAllTickets(ctx, filter)
			if err != nil {
				t.Fatal(err)
			}
			var out []int64
			for _, ticket := range tickets {
				out = append(out, ticket.ID)
			}
			return out
		}
		if got := ids(store.TicketFilter{}); len(got) != 3 || got[0] != 3 || got[1] != 2 || got[2] != 1 {
			t.Errorf("the list is %v, want 3, 2, 1", got)
		}
		if got := ids(store.TicketFilter{AfterID: 1}); len(got) != 2 || got[0] != 3 || got[1] != 2 {
			t.Errorf("after 1 the list is %v, want 3, 2", got)
		}
	})

	t.Run("an unknown team, status or priority in the staff filter is refused", func(t *testing.T) {
		s := fresh(t)
		if _, err := s.ListAllTickets(ctx, store.TicketFilter{Team: "Nobody"}); !errors.Is(err, store.ErrUnknownTeam) {
			t.Errorf("team Nobody gave %v, want ErrUnknownTeam", err)
		}
		if _, err := s.ListAllTickets(ctx, store.TicketFilter{Status: "lost"}); !errors.Is(err, store.ErrUnknownStatus) {
			t.Errorf("status lost gave %v, want ErrUnknownStatus", err)
		}
		if _, err := s.ListAllTickets(ctx, store.TicketFilter{Priority: "urgent"}); !errors.Is(err, store.ErrUnknownPriority) {
			t.Errorf("priority urgent gave %v, want ErrUnknownPriority", err)
		}
	})

	t.Run("the staff read returns any requester's ticket with its events", func(t *testing.T) {
		s := fresh(t)
		made, err := s.CreateTicket(ctx, 2, ticketIn(t, "Screen flickers", "software", "low"))
		if err != nil {
			t.Fatal(err)
		}
		ticket, err := s.GetAnyTicket(ctx, made.ID)
		if err != nil {
			t.Fatal(err)
		}
		if ticket.RequesterID != 2 {
			t.Errorf("requester is %d, want 2", ticket.RequesterID)
		}
		if len(ticket.Events) != 2 || ticket.Events[0].Status != store.StatusSubmitted || ticket.Events[1].Status != store.StatusTriaged {
			t.Fatalf("events are %+v, want submitted then triaged", ticket.Events)
		}
		if _, err := s.GetAnyTicket(ctx, 999); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("a missing ticket gave %v, want ErrNotFound", err)
		}
	})

	t.Run("a ticket carries its assignee's name and resolution note", func(t *testing.T) {
		s := fresh(t)
		made, err := s.CreateTicket(ctx, 1, ticketIn(t, "Printer jams", "hardware", "high"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AssignTicket(ctx, made.ID, 1); err != nil {
			t.Fatal(err)
		}
		if _, err := s.MoveTicket(ctx, made.ID, store.StatusInProgress, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := s.MoveTicket(ctx, made.ID, store.StatusResolved, "Replaced the fuser."); err != nil {
			t.Fatal(err)
		}
		ticket, err := s.GetAnyTicket(ctx, made.ID)
		if err != nil {
			t.Fatal(err)
		}
		if ticket.AssigneeName != "Demo staff" {
			t.Errorf("assignee name is %q, want %q", ticket.AssigneeName, "Demo staff")
		}
		if ticket.ResolutionNote != "Replaced the fuser." {
			t.Errorf("resolution note is %q, want %q", ticket.ResolutionNote, "Replaced the fuser.")
		}

		unassigned, err := s.CreateTicket(ctx, 1, ticketIn(t, "Cannot sign in", "software", "low"))
		if err != nil {
			t.Fatal(err)
		}
		ticket, err = s.GetAnyTicket(ctx, unassigned.ID)
		if err != nil {
			t.Fatal(err)
		}
		if ticket.AssigneeName != "" || ticket.ResolutionNote != "" {
			t.Errorf("an unassigned ticket has assignee name %q and resolution note %q, want both empty",
				ticket.AssigneeName, ticket.ResolutionNote)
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
