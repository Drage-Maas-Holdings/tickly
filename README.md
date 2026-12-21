<p align="center">
  <img src="docs/logo.png" alt="Tickly logo" width="96" height="96">
</p>

<h1 align="center">Tickly</h1>

<p align="center">An API-first helpdesk ticketing system, with an Android app for people who log support requests and a web screen for the staff who handle them.</p>

## What it does

A requester submits a ticket from the Android app and follows it until it is closed. The Go API validates each ticket, routes it to a support team and records every status change. Staff work the tickets from a web screen.

- A requester submits a ticket with a subject, description, category and priority, and gets a reference such as `TKT-0001`.
- The API routes each ticket by category: Access and Other go to Service desk, Hardware to Field support and Software to Applications.
- A requester lists their own tickets and opens one to see its status, team, priority and timeline.
- A new ticket is Submitted, then Triaged when the API routes it. After that it moves one step at a time through Assigned, In progress, Resolved and Closed, and Resolved needs a resolution note.
- History is append-only, and the app shows each ticket's timeline newest first.
- Staff see every ticket on the web screen as a list or a board, filter by team, status, priority or their own tickets, and search by reference. A ticket's page offers the next move.
- A requester closes a resolved ticket from the app.
- Two secret tokens tell requesters and staff apart until sign-in exists.

## How it fits together

- `app/` is the Flutter requester app for Android. It sends the requester token with every request.
- `backend/` is the Go API. It holds the routes, the token check and the status rules, and stores tickets in SQLite in WAL mode.
- `web/` is the staff web screen, a Go service that renders HTML with htmx. It calls the API with the staff token, which never reaches the browser.
- `deploy/k8s/` holds the Kubernetes manifests for the API and the web screen.
- `resources/` holds the original project brief.

## Run it

Requirements:

- Go 1.27.5
- Flutter on the stable channel, with Dart 3.14.0 or later
- An Android phone or emulator
- An HTTPS address in front of the API, because the app only calls `https://` URLs

Make two different tokens, one for requesters and one for staff. The server refuses to start without both.

```bash
export REQUESTER_TOKEN=$(openssl rand -hex 32)
export STAFF_TOKEN=$(openssl rand -hex 32)
```

Start the API. `DATABASE_PATH` is required, and `LISTEN` sets the address, which defaults to `:8080`. The server applies its migrations when it starts.

```bash
cd backend
mkdir -p data
DATABASE_PATH=data/tickly.db go run ./cmd/server
```

Run the app. `API_BASE_URL` sets the API's address and `API_TOKEN` passes the requester token.

```bash
cd app
flutter pub get
flutter run --dart-define=API_BASE_URL=https://<your dev host>:<port> --dart-define=API_TOKEN=$REQUESTER_TOKEN
```

Start the staff web screen in another terminal, with `STAFF_TOKEN` set to the same value as the API's. `API_URL` is the API's address. The screen listens on `:8080` unless `LISTEN` says otherwise, so give it a second port when the API runs on the same machine.

```bash
cd web
API_URL=http://localhost:8080 LISTEN=:8081 go run ./cmd/web
```

Open `http://localhost:8081`, open a ticket, assign it to yourself and step it forward. Pull down in the app to see each change. The screen has no sign-in, so keep it on a private network.

You can also move a ticket with `curl`. Assign it to staff user 1, then step it forward.

```bash
API=https://<your dev host>:<port>
curl -X POST "$API/v1/staff/tickets/1/assign" -H "Authorization: Bearer $STAFF_TOKEN" -d '{"staff_id": 1}'
curl -X POST "$API/v1/staff/tickets/1/transitions" -H "Authorization: Bearer $STAFF_TOKEN" -d '{"to": "in_progress"}'
curl -X POST "$API/v1/staff/tickets/1/transitions" -H "Authorization: Bearer $STAFF_TOKEN" -d '{"to": "resolved", "note": "Replaced the fuser."}'
curl -X POST "$API/v1/staff/tickets/1/transitions" -H "Authorization: Bearer $STAFF_TOKEN" -d '{"to": "closed"}'
```

## Tests

```bash
make test           # the Go tests with the race detector, the Flutter tests, then the web screen's Go tests
make test-backend   # only the API's Go tests
make test-web       # only the web screen's Go tests
make test-e2e       # the web screen's Playwright scenarios, against a real API
make test-app       # only the Flutter unit, widget and Gherkin scenario tests, in UTC
make lint           # gofmt, go vet, dart format and flutter analyze
make vuln           # govulncheck on the Go code
make features       # regenerate the widget tests after a .feature file changes
```

## Drive the app with an agent

`make run-agent` starts the app on the phone with Flutter Driver's extension on. An agent then reads the widget tree and acts on widgets through the Dart MCP server in `.mcp.json`. It reads `DEV_PORT` and `REQUESTER_TOKEN` from `.env`, as `make run` does.

## Built with

- Flutter and Dart, with `material_ui` and `http`
- Go, using the standard library's `net/http` and `html/template`
- htmx for the staff web screen
- SQLite through `modernc.org/sqlite`
- `bdd_widget_test` for Gherkin scenarios
- Playwright with `pytest-bdd` for the web screen's browser scenarios
- Docker and Kubernetes for the API and the web screen

## Licence

MIT. See [LICENSE](LICENSE).
