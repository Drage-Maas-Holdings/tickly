# Tickly design

Tickly is a helpdesk ticketing system. A requester submits tickets from the Android app and follows each one until it is closed. Staff work tickets from a web screen, which calls the API's staff routes. AGENTS.md has the stack and its rules.

## Parts

- `app/` is the Flutter app. It talks to the API only through `ApiClient` (`app/lib/api.dart`), which sends the requester token as `Authorization: Bearer` on every request. The token and the API address come from `--dart-define` (`API_TOKEN`, `API_BASE_URL`), which `make run` and `make apk` fill from `.env`.
- `backend/` is the Go API. `internal/api` holds the routes and the token check. `internal/store` holds the domain types, the move rules and the `Store` interface, with a SQLite adapter for the server and a memory adapter for the handler tests.
- `web/` is the staff web screen, a Go module of its own (`tickly/web`, standard library only) that renders HTML with htmx 2.0.11, vendored in `internal/screen/static/`. `internal/screen` holds the handlers, the templates and the `API` interface it calls; `internal/apiclient` fills that interface over HTTP with `STAFF_TOKEN`, and the tests fill it with an in-memory fake. Being a separate module, it cannot import the API's store, so the API stays the only thing that touches the database. The browser never sees `STAFF_TOKEN`. Its image is `web/Dockerfile`, a static binary on distroless as user 65532, which `make image` pushes to `localhost:5000/tickly-web:dev`.

## Callers and tokens

Sign-in does not exist yet. The API tells callers apart by two secret tokens, `REQUESTER_TOKEN` and `STAFF_TOKEN`. `api.New` takes `api.Tokens`, which maps each token to a requester id or a staff id. The server maps the requester token to requester 1, the test requester, and the staff token to staff user 1. It refuses to start when either token is empty or the two are equal.

The tokens live in `.env`, which git ignores. `make deploy` writes them to the Kubernetes Secret `api-tokens`, and the API's and the web screen's Deployments read them from it. A missing or unknown token gets 401. A token of the wrong kind for a route gets 403.

## Tickets

A ticket has a subject (1 to 200 characters), a description (up to 5000), a category, a priority, a status, a team, an optional assignee and, once resolved, a resolution note. Its reference is `TKT-` and the id padded to four digits. The handler builds the reference, and the database does not store it.

Migrations seed the categories, teams, priorities and staff users:

| Category | Team |
|---|---|
| Access | Service desk |
| Hardware | Field support |
| Software | Applications |
| Other | Service desk |

The priorities are Low, Medium and High. The API stores a priority and returns it, and nothing else uses it yet. The memory adapter holds a copy of all four seed lists, the app holds the category and priority names, and the web screen holds the team, status and priority names. The routing contract test keeps the categories and teams in step with the migration; nothing checks the priorities or the staff user against it.

Requester ids are plain integers until sign-in adds a users table. A requester sees only their own tickets. Another requester's ticket answers 404, the same as a missing one.

## Status and history

The statuses are `submitted`, `triaged`, `assigned`, `in_progress`, `resolved` and `closed`. `store.CheckMove` holds the only allowed moves: triaged to assigned, assigned to in_progress, in_progress to resolved (which needs a resolution note), and resolved to closed. Moves go forward one step at a time.

Creating a ticket routes it by category and writes it as `triaged`, with a `submitted` event and a `triaged` event, in one transaction. Every later status change and its event are also written in one transaction. The transaction checks the current status as it writes (`UPDATE ... WHERE id = ? AND status = ?`), so of two moves at the same moment only one succeeds. `ticket_events` is append-only, and each event records the status and the time in UTC.

## Routes

| Route | Caller | Does |
|---|---|---|
| `GET /v1/tickets` | requester | The caller's tickets, newest first |
| `POST /v1/tickets` | requester | Submit a ticket, 201 with the ticket |
| `GET /v1/tickets/{id}` | requester | One ticket with its events, oldest first |
| `POST /v1/tickets/{id}/close` | requester | Close the caller's own resolved ticket |
| `GET /v1/staff/tickets` | staff | Every ticket, newest first, filtered by `team`, `status`, `priority`, `assignee=me` and `after` (ids above it) |
| `GET /v1/staff/tickets/{id}` | staff | Any ticket with its events |
| `POST /v1/staff/tickets/{id}/assign` | staff | `{"staff_id": 1}`, or `{}` for the caller, triaged to assigned |
| `POST /v1/staff/tickets/{id}/transitions` | staff | `{"to": "...", "note": "..."}`, one step forward |

The ticket JSON returns the id, reference, subject, description, category, priority, status, team, creation time, events, and `assignee_name` and `resolution_note` when they are set.

Errors are problem details: 404 not found, 409 a move the state machine refuses, 422 invalid input, an unknown category, priority, status or staff user, or a missing resolution note.

## Staff web screen

The screen has no sign-in and is reachable only over the tailnet. "Me" is the staff user `STAFF_TOKEN` maps to, and Assign assigns to me. The navbar shows the logo from `static/logo.png` at 28 px before the brand name. Its user block shows the name and role from `STAFF_NAME` and `STAFF_ROLE` (defaults "Demo staff" and "Administrator"), which `screen.New` takes as a `screen.User`, until sign-in replaces them. It refuses cross-site posts with `http.CrossOriginProtection`.

The filters are a form of radio menus in the list's toolbar (`pill` in `partials.html`), which changes the query string through htmx. The board's form leaves out Status. A search miss renders as a dismissable card at the bottom right. The ticket page's timeline comes from `timelineSteps` in `handler.go`, which marks each event done, the latest current unless the ticket is closed, and each later status upcoming.

| Route | Does |
|---|---|
| `GET /` | The list, or the board with `view=board`, with the filters in the query string |
| `GET /rows` | The view's fragment for the 10-second poll, with the "N new" badge inside the view and the API banner out of band |
| `GET /search?ref=` | Opens the ticket page for a reference or a bare number |
| `GET /tickets/{id}` | The ticket page, with a button for the next allowed move only |
| `POST /tickets/{id}/moves` | Makes that move and redraws the ticket, or shows the API's reason |

In k3s it is the `web` Deployment and Service beside the API, calling `http://api`, and it reads `STAFF_TOKEN` from the same `api-tokens` Secret. `deploy/k8s/base/` holds both workloads as plain Kubernetes, each with its own `app.kubernetes.io/name` label and selector; `deploy/k8s/dev/` adds runner's namespace and images. `make dev` serves the screen on its own port from `dev-port` (`STAFF_DEV_PORT`, 8116) beside the API's 8114.

The screen is dark only. `static/style.css` holds every colour, space and radius as custom properties on `:root`, which the list, the board and the ticket page share. `screen.New` takes a clock, which the templates use for relative times ("just now", "5 min ago", "2 h ago", "3 d ago"); the server passes `time.Now` and the tests a fixed time. The only hand-written JavaScript is a small inline script that focuses search on `/` and keeps column scroll and link focus across the poll, which it skips while focus is in the filters or search, and puts focus back on the picked filter after htmx swaps the view.

## App screens

`lib/theme/app_theme.dart` builds the light and dark themes from the seed `#614FEA`, the logo's purple, with the `fidelity` variant. `primary` is overridden to the logo's purple with white text in both brightnesses, and text in the accent colour (text buttons, a focused field's label) keeps the seeded tone, which is lighter in dark mode, and the app follows the system setting. Status and priority colours are the `TicklyColors` theme extension, with the same hues as the staff screen. Status text meets 4.5:1 on its tint, so three shades differ: Closed in dark is `#8E8E96`, In progress in light is `#92400E` and Resolved in light is `#065F46`. The button themes set a 52 dp minimum height and no forced width; a full-width action sets `Size.fromHeight(52)` itself. Shared widgets live in `lib/widgets/`, and `lib/ticket_time.dart` holds the relative and full time formats. `App` takes a clock for relative times, `DateTime.now` by default.

The home screen's top bar shows `assets/logo.png` at 32 dp before "My tickets", from `app/assets/` with 2.0x and 3.0x copies. New ticket is a full-width `FilledButton` in the bottom bar, inset by the safe area, in the theme's primary.

## Tests

- Backend: `go test -race` with `httptest` against `api.New` on the memory store, and the store contract suite in `internal/store/storetest`, which both adapters run. One test: `cd backend && go test -race -run NAME ./internal/store/` (or `./internal/api/`).
- App: `flutter test` with `MockClient` for `ApiClient`, and the scenarios in `app/test/*.feature` as widget tests. `make test-app` sets `TZ=UTC`, so the times the scenarios check are fixed. One test: `cd app && TZ=UTC flutter test test/FILE_test.dart`.
- App readability: `test/accessibility_test.dart` renders each screen at a 130% text scale and checks 48 dp tap targets and 12 sp text with `expectReadable`.
- Web screen: `go test -race` on `internal/screen` with the fake `API` and on `internal/apiclient` against `httptest.Server`. One test: `cd web && go test -race -run NAME ./...`.
- Web end to end: Gherkin scenarios in `web/e2e/features/`, run by pytest-bdd and Playwright against the real API on a temporary SQLite file and the web screen. `test-queue submit heavy 'make test-e2e'`.
- Suites: `test-queue submit heavy 'make lint && make test'`.
