package screen_test

import (
	"context"

	"tickly/web/internal/screen"
)

// fakeAPI is the in-memory second adapter of screen.API. It holds the tickets a test gives
// it and answers a problem for any other id.
type fakeAPI struct {
	tickets    []screen.Ticket
	listErr    error
	getErr     error
	lastFilter screen.Filter
}

func (f *fakeAPI) ListTickets(ctx context.Context, filter screen.Filter) ([]screen.Ticket, error) {
	f.lastFilter = filter
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.tickets, nil
}

func (f *fakeAPI) GetTicket(ctx context.Context, id int64) (screen.Ticket, error) {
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
