# Tickly

Tickly is an API-first helpdesk ticketing system. Requesters use a Flutter mobile app to submit tickets and follow them through to resolution. A Go backend validates each ticket, routes it to a support team and records every step of its lifecycle.

## What it does

- Requesters submit a ticket with a subject, description, category and priority, and get a reference such as `TKT-0001`.
- The API routes a ticket to a team by its category: Access and Other go to Service desk, Hardware goes to Field support and Software goes to Applications.
- Requesters list their own tickets and open one to see its status, team, priority and timeline.
- A server-side state machine validates every status change: Submitted, Triaged, Assigned, In progress, Resolved and Closed.
- Staff work every ticket from a staff web screen, with a list, a board, filters and a page per ticket.
- History is append-only. Each status change is stored with its time, and the app shows the timeline oldest first.

## Scope

The first release has the requester app, the backend API and the staff web screen, and it follows one ticket from Submitted to Closed. Requesters submit and follow their tickets. Staff work tickets from the web screen, which calls the API's staff endpoints.

Microservices, real-time chat, intake from Slack, email or Teams, advanced analytics and multi-tenant billing are out of scope for the first release.

## Try it

These steps take one ticket from Submitted to Closed against the dev API and the staff web screen on runner. The app runs on an Android phone with Tailscale on.

1. Copy `.env.example` to `.env`, then fill `REQUESTER_TOKEN` and `STAFF_TOKEN`, each from `openssl rand -hex 32`.
2. Build the API's and the web screen's images and push them to runner's registry through the test queue: `test-queue submit heavy 'make image'`.
3. Deploy both to runner's k3s: `make deploy`.
4. Serve both over the tailnet until you stop it: `make dev`. The API answers on `DEV_PORT`, 8114, and the screen on `STAFF_DEV_PORT`, 8116.
5. Start the app on the phone: `make run`. It builds the API address from `DEV_PORT` and passes `REQUESTER_TOKEN` from `.env` to the app as `API_TOKEN`.
6. Start a new ticket. Step 1 takes the subject "Printer jams" and a description, step 2 the category Hardware and the priority High, and step 3 shows the summary with Send. After sending, a confirmation shows "Ticket sent" and the ticket's reference, such as `TKT-0001`, with View ticket and Done buttons.
7. Open the ticket in the app. It shows its status, its team and its timeline, which starts with Submitted and Triaged.

Open the staff screen at `https://runner.tail9f6fa3.ts.net:8116`. It shows every ticket, newest first, and the ticket is there.

8. Open the ticket on the screen and press Assign to me, then Start work. Pull down on the ticket in the app. It shows Assigned and In progress, each with a new event.
9. On the ticket page, type "Replaced the fuser." in the note and press Resolve. Pull down in the app. It shows Resolved, and the note is under Resolution.
10. In the app, press Close and confirm "Close TKT-0001? You cannot reopen it." It shows Closed, and its timeline ends with Closed.

## Structure

- `app/` is the Flutter requester app.
- `backend/` is the Go API, a modular monolith deployed on Kubernetes.
- `web/` is the staff web screen, a Go service deployed beside the API.
- `resources/` holds the original project brief.

## Licence

[MIT](LICENSE)
