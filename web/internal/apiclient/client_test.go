package apiclient_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"tickly/web/internal/apiclient"
	"tickly/web/internal/screen"
)

func TestClientSendsStaffTokenAndFilters(t *testing.T) {
	const token = "staff-secret"
	var method, target, authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		target = r.URL.RequestURI()
		authorization = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, "[]")
	}))
	defer server.Close()

	client := apiclient.New(server.URL, token)
	_, err := client.ListTickets(context.Background(), screen.Filter{
		Team:     "Field support",
		Status:   "triaged",
		Priority: "high",
		Mine:     true,
		AfterID:  2,
	})
	if err != nil {
		t.Fatalf("ListTickets: %v", err)
	}
	if method != http.MethodGet {
		t.Errorf("method is %q, want GET", method)
	}
	if want := "/v1/staff/tickets?after=2&assignee=me&priority=high&status=triaged&team=Field+support"; target != want {
		t.Errorf("request is %q, want %q", target, want)
	}
	if want := "Bearer " + token; authorization != want {
		t.Errorf("Authorization is %q, want %q", authorization, want)
	}
}

func TestClientReadsProblemDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusConflict)
		_, _ = io.WriteString(w, `{"type":"about:blank","title":"Conflict","status":409,"detail":"the move is not allowed"}`)
	}))
	defer server.Close()

	client := apiclient.New(server.URL, "staff-secret")
	_, err := client.GetTicket(context.Background(), 1)

	var problem screen.Problem
	if !errors.As(err, &problem) {
		t.Fatalf("error is %v of type %T, want a screen.Problem", err, err)
	}
	if problem.Status != http.StatusConflict {
		t.Errorf("status is %d, want 409", problem.Status)
	}
	if problem.Title != "Conflict" {
		t.Errorf("title is %q, want Conflict", problem.Title)
	}
	if problem.Detail != "the move is not allowed" {
		t.Errorf("detail is %q, want the move is not allowed", problem.Detail)
	}
}
