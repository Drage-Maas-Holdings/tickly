# AGENTS.md

tickly is a Mobile stack project: an Android app in Flutter and a Go API that runs on Kubernetes, made with the `mobile-stack` skill on 2026-11-24. The stack's decisions are in the "Mobile stack" section of `~/Code/configs/prompts/default-stack.md`, and the setup and traps in `~/.claude/skills/mobile-stack/reference/stack-setup.md`. Read both before a change that is more than a few lines.

## Versions

- Go 1.27.4, in `backend/go.mod` and the Dockerfile's `golang:1.27.4-trixie`. The backend uses only the standard library.
- Flutter on runner's stable channel, Dart 3.14.0 and up in `app/pubspec.yaml`, with the exact packages in `app/pubspec.lock`.
- For a package's API, read its source at the locked version in `~/.pub-cache/hosted/pub.dev/<package>-<version>/`, not memory. For Go, `go doc` reads the standard library that is installed.

## Rules

- **The app is Android only.** `app/` has no ios, linux, web, macos or windows folder.
- **Material comes from `material_ui`.** Import `package:material_ui/material_ui.dart`. `package:flutter/material.dart` is deprecated since Flutter 3.47.
- **The app talks to the API through `ApiClient` only** (`app/lib/api.dart`). Widgets never build URLs. The address comes from `API_BASE_URL` through `--dart-define`, and it is always https.
- **Storage stays behind `Store`** (`backend/internal/store/store.go`). Handlers call `Store` methods. Only files in `internal/store/` import a database driver, and only `cmd/server/main.go` picks an adapter.
- **The database is SQLite in WAL mode** (`internal/store/sqlite.go`, modernc.org/sqlite), in one file on the `api-data` volume. Change the schema only by adding the next `internal/store/migrations/NNNN_name.sql`, and never edit one that has run. Keep write transactions short. Keep one replica and the `Recreate` strategy. The memory adapter is the reference the handler tests use, so a new `Store` method goes in both. The rules are under "SQLite in WAL mode" in `~/.claude/skills/mobile-stack/reference/stack-setup.md`.
- **Every `Store` method has a contract test** in `internal/store/storetest/`, and every adapter has a test that calls `storetest.Run`.
- **Every API error is problem details** (`application/problem+json`), through `writeProblem`. A store failure logs the cause and tells the caller nothing about it.
- **Routes live under `/v1/`**, on `net/http`'s `ServeMux` with method patterns, and each has a test in `internal/api/api_test.go`. `/healthz` is for the Kubernetes probes.
- **The manifests stay plain Kubernetes.** `deploy/k8s/base/` names no registry and nothing specific to k3s. Runner's namespace and image are in `deploy/k8s/dev/`.
- **UI behaviour gets a Gherkin scenario** in `app/test/*.feature`. `make features` generates its `_test.dart` and new step files in `app/test/step/`, which you then write. Never edit a generated `_test.dart`.
- **Gradle's heap stays at 3 GB** in `app/android/gradle.properties`. runner has 7.6 GB of memory, shared with k3s and other agents.

## Commands

Tests, lint, generated files and image builds run through the heavy test queue, never directly.

```bash
test-queue submit heavy 'make lint && make test'
test-queue submit heavy 'make vuln'                     # known vulnerabilities in the Go code
test-queue submit heavy "make features OUT=$PWD"        # after a .feature change
test-queue submit heavy 'make image'                    # build both images and push them to localhost:5000
make deploy                                             # apply deploy/k8s/dev to runner's k3s and roll out
make dev                                                # serve the API on 8114 and the screen on 8116 until Ctrl-C
make check-stack                                        # reads files only
```

`make run` (the app on the phone, with hot reload) and `make apk` need the user's phone connected over wireless debugging. Ask the user to run `make run`, because it waits for keys. The dev server's ports are 8114 and 8116, from `dev-port`.
