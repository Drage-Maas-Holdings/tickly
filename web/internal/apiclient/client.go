// Package apiclient talks to the API's staff routes over HTTP. Every call carries
// STAFF_TOKEN, so the browser never sees it.
package apiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"tickly/web/internal/screen"
)

// Timeout is how long one call to the API may take.
const Timeout = 10 * time.Second

// maxBodyBytes is the largest answer the client reads.
const maxBodyBytes = 8 << 20

// Client is the HTTP adapter for screen.API.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// New returns a client for the API at baseURL that sends token as its bearer token.
func New(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: Timeout},
	}
}

// ListTickets returns the tickets that match the filter, newest first.
func (c *Client) ListTickets(ctx context.Context, filter screen.Filter) ([]screen.Ticket, error) {
	query := url.Values{}
	if filter.Team != "" {
		query.Set("team", filter.Team)
	}
	if filter.Status != "" {
		query.Set("status", filter.Status)
	}
	if filter.Priority != "" {
		query.Set("priority", filter.Priority)
	}
	if filter.Mine {
		query.Set("assignee", "me")
	}
	if filter.AfterID > 0 {
		query.Set("after", strconv.FormatInt(filter.AfterID, 10))
	}
	path := "/v1/staff/tickets"
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var body []ticketJSON
	if err := c.get(ctx, path, &body); err != nil {
		return nil, err
	}
	tickets := make([]screen.Ticket, 0, len(body))
	for _, ticket := range body {
		tickets = append(tickets, ticket.toTicket())
	}
	return tickets, nil
}

// GetTicket returns one ticket with its timeline.
func (c *Client) GetTicket(ctx context.Context, id int64) (screen.Ticket, error) {
	var body ticketJSON
	if err := c.get(ctx, "/v1/staff/tickets/"+strconv.FormatInt(id, 10), &body); err != nil {
		return screen.Ticket{}, err
	}
	return body.toTicket(), nil
}

// AssignToMe assigns a ticket to the staff token's user.
func (c *Client) AssignToMe(ctx context.Context, id int64) (screen.Ticket, error) {
	var body ticketJSON
	if err := c.post(ctx, "/v1/staff/tickets/"+strconv.FormatInt(id, 10)+"/assign", struct{}{}, &body); err != nil {
		return screen.Ticket{}, err
	}
	return body.toTicket(), nil
}

// Move moves a ticket one step forward, with a resolution note when it resolves.
func (c *Client) Move(ctx context.Context, id int64, to, note string) (screen.Ticket, error) {
	var body ticketJSON
	path := "/v1/staff/tickets/" + strconv.FormatInt(id, 10) + "/transitions"
	if err := c.post(ctx, path, map[string]string{"to": to, "note": note}, &body); err != nil {
		return screen.Ticket{}, err
	}
	return body.toTicket(), nil
}

// get reads one JSON answer, and turns a problem details answer into a screen.Problem.
func (c *Client) get(ctx context.Context, path string, into any) error {
	request, err := c.request(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	return c.do(request, into)
}

// post sends one JSON body and reads the JSON answer, or the problem details refusal.
func (c *Client) post(ctx context.Context, path string, payload, into any) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("build the API's request: %w", err)
	}
	request, err := c.request(ctx, http.MethodPost, path, encoded)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	return c.do(request, into)
}

// request builds one call to the API with the staff token and the JSON accept header.
func (c *Client) request(ctx context.Context, method, path string, body []byte) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Accept", "application/json")
	return request, nil
}

// do sends a request and reads its JSON answer, or its problem details refusal.
func (c *Client) do(request *http.Request, into any) error {
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("call the API: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return problemFrom(response)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxBodyBytes)).Decode(into); err != nil {
		return fmt.Errorf("read the API's answer: %w", err)
	}
	return nil
}

// problemJSON is the API's problem details body.
type problemJSON struct {
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

// problemFrom reads a problem details answer. An answer that is not one becomes a plain
// error, because there is no detail to show.
func problemFrom(response *http.Response) error {
	if !strings.HasPrefix(response.Header.Get("Content-Type"), "application/problem+json") {
		return fmt.Errorf("the API answered %d", response.StatusCode)
	}
	var body problemJSON
	if err := json.NewDecoder(io.LimitReader(response.Body, maxBodyBytes)).Decode(&body); err != nil {
		return fmt.Errorf("read the API's error: %w", err)
	}
	status := body.Status
	if status == 0 {
		status = response.StatusCode
	}
	return screen.Problem{Status: status, Title: body.Title, Detail: body.Detail}
}

// ticketJSON is the API's ticket, with the reference it builds from the id.
type ticketJSON struct {
	ID             int64       `json:"id"`
	Reference      string      `json:"reference"`
	Subject        string      `json:"subject"`
	Description    string      `json:"description"`
	Category       string      `json:"category"`
	Priority       string      `json:"priority"`
	Status         string      `json:"status"`
	Team           string      `json:"team"`
	AssigneeName   string      `json:"assignee_name"`
	ResolutionNote string      `json:"resolution_note"`
	CreatedAt      time.Time   `json:"created_at"`
	Events         []eventJSON `json:"events"`
}

// eventJSON is one entry in the API's ticket timeline.
type eventJSON struct {
	Status string    `json:"status"`
	At     time.Time `json:"at"`
}

func (t ticketJSON) toTicket() screen.Ticket {
	ticket := screen.Ticket{
		ID:             t.ID,
		Reference:      t.Reference,
		Subject:        t.Subject,
		Description:    t.Description,
		Category:       t.Category,
		Priority:       t.Priority,
		Status:         t.Status,
		Team:           t.Team,
		AssigneeName:   t.AssigneeName,
		ResolutionNote: t.ResolutionNote,
		CreatedAt:      t.CreatedAt,
	}
	for _, event := range t.Events {
		ticket.Events = append(ticket.Events, screen.Event{Status: event.Status, At: event.At})
	}
	return ticket
}
