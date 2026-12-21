package screen_test

import (
	"context"

	"tickly/web/internal/screen"
)

// fakeAPI is the in-memory second adapter of screen.API. It holds the tickets a test gives
// it and answers a problem for any other id. calls records every method it was asked, so a
// test can show that a refused request reached no API call.
type fakeAPI struct {
	tickets    []screen.Ticket
	listErr    error
	getErr     error
	moveErr    error
	lastFilter screen.Filter
	calls      []string
}

func (f *fakeAPI) record(call string) {
	f.calls = append(f.calls, call)
}

func (f *fakeAPI) ListTickets(ctx context.Context, filter screen.Filter) ([]screen.Ticket, error) {
	f.record("ListTickets")
	f.lastFilter = filter
	if f.listErr != nil {
		return nil, f.listErr
	}
	tickets := make([]screen.Ticket, 0, len(f.tickets))
	for _, ticket := range f.tickets {
		if filter.AfterID > 0 && ticket.ID <= filter.AfterID {
			continue
		}
		if filter.Team != "" && ticket.Team != filter.Team {
			continue
		}
		if filter.Status != "" && ticket.Status != filter.Status {
			continue
		}
		if filter.Priority != "" && ticket.Priority != filter.Priority {
			continue
		}
		if filter.Mine && ticket.AssigneeName == "" {
			continue
		}
		tickets = append(tickets, ticket)
	}
	return tickets, nil
}

func (f *fakeAPI) GetTicket(ctx context.Context, id int64) (screen.Ticket, error) {
	f.record("GetTicket")
	if f.getErr != nil {
		return screen.Ticket{}, f.getErr
	}
	for _, ticket := range f.tickets {
		if ticket.ID == id {
			return ticket, nil
		}
	}
	return screen.Ticket{}, screen.Problem{Status: 404, Title: "Not Found", Detail: "no ticket with that id"}
}

// AssignToMe moves the ticket to assigned, as the API's assign route does.
func (f *fakeAPI) AssignToMe(ctx context.Context, id int64) (screen.Ticket, error) {
	f.record("AssignToMe")
	if f.moveErr != nil {
		return screen.Ticket{}, f.moveErr
	}
	return f.setStatus(id, "assigned")
}

// Move moves the ticket one step forward, as the API's transitions route does.
func (f *fakeAPI) Move(ctx context.Context, id int64, to, note string) (screen.Ticket, error) {
	f.record("Move")
	if f.moveErr != nil {
		return screen.Ticket{}, f.moveErr
	}
	return f.setStatus(id, to)
}

// setStatus stores a new status and returns the ticket as the API would.
func (f *fakeAPI) setStatus(id int64, status string) (screen.Ticket, error) {
	for i, ticket := range f.tickets {
		if ticket.ID == id {
			f.tickets[i].Status = status
			return f.tickets[i], nil
		}
	}
	return screen.Ticket{}, screen.Problem{Status: 404, Title: "Not Found", Detail: "no ticket with that id"}
}
