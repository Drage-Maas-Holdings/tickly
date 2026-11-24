# Tickly

Tickly is an API-first helpdesk ticketing system. Requesters use a Flutter mobile app to submit tickets and follow them through to resolution. A Go backend validates each ticket, routes it to a support team and records every step of its lifecycle.

## What it does

- Requesters submit a ticket with a subject, description, category and priority, and get a reference such as `TKT-0001`.
- The API routes a ticket to a team by its category: Access and Other go to Service desk, Hardware goes to Field support and Software goes to Applications.
- Requesters list their own tickets and open one to see its status, team, priority and timeline.
- A server-side state machine validates every status change: Submitted, Triaged, Assigned, In progress, Resolved and Closed.
- Staff move tickets through secured API endpoints. This release has no staff interface.
- History is append-only. Each status change is stored with its time, and the app shows the timeline oldest first.

## Scope

The first release has the requester app and the backend API, and it follows one ticket from Submitted to Closed. Requesters submit and follow their tickets. Staff actions such as assignment and resolution are secured API endpoints, exercised through tests and API tooling.

Microservices, real-time chat, intake from Slack, email or Teams, advanced analytics and multi-tenant billing are out of scope for the first release.

## Try it

These steps take one ticket from Submitted to Closed against the dev API on runner. The app runs on an Android phone with Tailscale on.

1. Copy `.env.example` to `.env`, then fill `REQUESTER_TOKEN` and `STAFF_TOKEN`, each from `openssl rand -hex 32`.
2. Build the API image and push it to runner's registry through the test queue: `test-queue submit heavy 'make image'`.
3. Deploy it to runner's k3s: `make deploy`.
4. Serve the API over the tailnet until you stop it: `make dev`.
5. Start the app on the phone: `make run`. It builds the API address from `DEV_PORT` and passes `REQUESTER_TOKEN` from `.env` to the app as `API_TOKEN`.
6. Submit a ticket with the subject "Printer jams", a description, the category Hardware and the priority High. The app shows its reference, such as `TKT-0001`, and the list shows the new ticket as Triaged.
7. Open the ticket. It shows its status, its team and its timeline, which starts with Submitted and Triaged.

In a second terminal, load the tokens and set the dev address. Its port is the project's `DEV_PORT`, 8114.

```bash
set -a; . ./.env; set +a
API=https://runner.tail9f6fa3.ts.net:8114
```

8. Assign the ticket to the demo staff user, then pull down on the ticket in the app. It shows Assigned and a new Assigned event.
9. Start work on it, then pull down again. It shows In progress.

```bash
curl -sS -X POST "$API/v1/staff/tickets/1/assign" \
  -H "Authorization: Bearer $STAFF_TOKEN" -H 'Content-Type: application/json' \
  -d '{"staff_id": 1}'
curl -sS -X POST "$API/v1/staff/tickets/1/transitions" \
  -H "Authorization: Bearer $STAFF_TOKEN" -H 'Content-Type: application/json' \
  -d '{"to": "in_progress"}'
```

10. Resolve the ticket with a resolution note, pull down, then close it and pull down once more. The timeline ends with Resolved and Closed.

```bash
curl -sS -X POST "$API/v1/staff/tickets/1/transitions" \
  -H "Authorization: Bearer $STAFF_TOKEN" -H 'Content-Type: application/json' \
  -d '{"to": "resolved", "note": "Replaced the fuser."}'
curl -sS -X POST "$API/v1/staff/tickets/1/transitions" \
  -H "Authorization: Bearer $STAFF_TOKEN" -H 'Content-Type: application/json' \
  -d '{"to": "closed"}'
```

## Structure

- `app/` is the Flutter requester app.
- `backend/` is the Go API and background worker, a modular monolith deployed on Kubernetes.
- `resources/` holds the original project brief.

## Licence

[MIT](LICENSE)
