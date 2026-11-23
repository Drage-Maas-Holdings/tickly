# Tickly

Tickly is an API-first helpdesk ticketing system. Requesters use a Flutter mobile app to submit tickets and follow them through to resolution. A Go backend validates each ticket, routes it to a support team and records every step of its lifecycle.

## What it does

- Requesters submit a ticket with a subject, description, category, priority and optional attachments, and get a unique reference.
- Requesters list and view their own tickets, with status, comments and an event timeline.
- A server-side state machine validates every status change: Submitted, Triaged, Assigned, In progress, Resolved and Closed, plus Waiting for requester, Escalated and Reopened.
- Category-based rules route tickets to teams.
- An append-only audit history records status changes, assignments, escalations and other key actions.
- Notifications confirm submissions and report status updates, with retries.
- Configurable SLA deadlines flag overdue tickets for escalation.
- A reporting API returns ticket volume, status breakdown, overdue tickets and resolution times.

## Scope

The first release has the requester app and the backend API. There is no staff interface. Staff actions such as assignment and escalation are secured API endpoints, exercised through automated tests and API tooling.

Microservices, real-time chat, intake from Slack, email or Teams, advanced analytics and multi-tenant billing are out of scope for the first release.

## Structure

- `app/` is the Flutter requester app.
- `backend/` is the Go API and background worker, a modular monolith deployed on Kubernetes.
- `resources/` holds the original project brief.

## Licence

[MIT](LICENSE)
