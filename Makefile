# Commands for tickly. On runner, the test, lint and image targets go through test-queue
# (AGENTS.md). OUT is the working folder: a queued job runs in a copy and writes generated
# files back there.
-include .env
export

OUT ?= .
NAMESPACE := tickly
IMAGE := localhost:5000/tickly-api:dev
IMAGE_WEB := localhost:5000/tickly-web:dev
API_URL := https://runner.tail9f6fa3.ts.net:$(DEV_PORT)

.PHONY: test test-backend test-app test-web lint vuln features image deploy dev dev-api dev-staff run run-agent apk check-stack test-e2e

test: test-backend test-app test-web

test-backend:
	cd backend && go test -race ./...

test-app:
	cd app && flutter pub get && TZ=UTC flutter test

test-web:
	cd web && go test -race ./...

# The staff web screen's Playwright scenarios, against a real API on a temporary database.
test-e2e:
	cd web/e2e && uv sync && uv run pytest -q

lint:
	@unformatted=$$(cd backend && gofmt -l .); if [ -n "$$unformatted" ]; then echo "gofmt: $$unformatted"; exit 1; fi
	@unformatted=$$(cd web && gofmt -l .); if [ -n "$$unformatted" ]; then echo "gofmt (web): $$unformatted"; exit 1; fi
	cd backend && go vet ./...
	cd web && go vet ./...
	cd app && flutter pub get && dart format --output=none --set-exit-if-changed lib test test_driver && flutter analyze

vuln:
	cd backend && govulncheck ./...
	cd web && govulncheck ./...

# After changing a .feature file: regenerate its test and add any new step files in test/step/.
features:
	cd app && flutter pub get && dart run build_runner build --delete-conflicting-outputs
	if [ "$(OUT)" != "." ]; then cp app/test/*_test.dart $(OUT)/app/test/ && mkdir -p $(OUT)/app/test/step && cp -n app/test/step/*.dart $(OUT)/app/test/step/; fi

# Build the API and staff web screen images and push them to the registry on runner, where k3s
# pulls them from.
image:
	docker build -t $(IMAGE) backend
	docker push $(IMAGE)
	docker build -t $(IMAGE_WEB) web
	docker push $(IMAGE_WEB)

# Apply the manifests to runner's k3s and roll both workloads onto their newest image. The Secret
# comes from .env, because git holds no token. The namespace goes first, because the Secret
# needs it.
deploy:
	@test -n "$(REQUESTER_TOKEN)" || { echo "REQUESTER_TOKEN is empty in .env" >&2; exit 1; }
	@test -n "$(STAFF_TOKEN)" || { echo "STAFF_TOKEN is empty in .env" >&2; exit 1; }
	kubectl apply -f deploy/k8s/dev/namespace.yaml
	@kubectl -n $(NAMESPACE) create secret generic api-tokens --from-literal=requester-token=$(REQUESTER_TOKEN) --from-literal=staff-token=$(STAFF_TOKEN) --dry-run=client -o yaml | kubectl apply -f -
	kubectl apply -k deploy/k8s/dev
	kubectl -n $(NAMESPACE) rollout restart deployment/api deployment/web
	kubectl -n $(NAMESPACE) rollout status deployment/api --timeout=120s
	kubectl -n $(NAMESPACE) rollout status deployment/web --timeout=120s

# Serve the API and the staff web screen from k3s over tailnet HTTPS until Ctrl-C. Start it again
# after `make deploy`, because a port-forward ends when its pod does.
dev:
	$(MAKE) -j2 dev-api dev-staff

dev-api:
	dev-https $(DEV_PORT) -- kubectl -n $(NAMESPACE) port-forward service/api $(DEV_PORT):80

dev-staff:
	dev-https $(STAFF_DEV_PORT) -- kubectl -n $(NAMESPACE) port-forward service/web $(STAFF_DEV_PORT):80

# Run the app on the connected phone with hot reload. The phone needs Tailscale on. The
# requester token comes from .env, because the API refuses requests without it.
run:
	@cd app && flutter run --dart-define=API_BASE_URL=$(API_URL) --dart-define=API_TOKEN=$(REQUESTER_TOKEN)

# The app on the phone with Flutter Driver's extension on, for an agent to drive through the Dart
# MCP server. It needs no terminal, so an agent can start it in the background. It passes the
# same API values as run, so the API accepts its requests.
run-agent:
	@cd app && flutter run -t test_driver/app.dart --dart-define=API_BASE_URL=$(API_URL) --dart-define=API_TOKEN=$(REQUESTER_TOKEN)

# A debug APK pointed at the dev API, in app/build/app/outputs/flutter-apk/.
apk:
	@cd app && flutter build apk --debug --dart-define=API_BASE_URL=$(API_URL) --dart-define=API_TOKEN=$(REQUESTER_TOKEN)

check-stack:
	python3 -I $(HOME)/.claude/skills/mobile-stack/scripts/check_project.py .
