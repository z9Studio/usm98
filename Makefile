# Thin, discoverable front door. Build logic lives in Taskfile.yml / build/*.yml
# (Wails 3); targets here only call wails3, go and pnpm.

WAILS       ?= $(shell command -v wails3 2>/dev/null || echo $(HOME)/go/bin/wails3)
FE          := frontend
PNPM        := pnpm --dir $(FE)
GOLANGCI    := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.10.0
# Same single source as Taskfile.yml: info.version in build/config.yml (synced from CHANGELOG.md).
VERSION     := $(shell awk '/^info:/{f=1; next} f && /^[^[:space:]\#]/{f=0} f && /^[[:space:]]+version:/{v=$$2; gsub(/["\x27]/,"",v); print v; found=1; exit} END{if(!found) print "dev"}' build/config.yml)
# Process / binary name (APP_NAME in Taskfile.yml; CFBundleExecutable on macOS).
APP_NAME    := $(shell awk -F'"' '/^[[:space:]]+APP_NAME:/{print $$2; exit}' Taskfile.yml)
SERVER_BIN  := $(APP_NAME)-server
# Headless server target (VPS): make build-server SERVER_OS=linux SERVER_ARCH=arm64
SERVER_OS   ?= linux
SERVER_ARCH ?= amd64
IMAGE       ?= $(SERVER_BIN)
# Windows cross-compile: make build-windows ARCH=arm64
ARCH        ?= amd64
# make package opens the fresh build when done; OPEN=0 to skip.
OPEN        ?= 1

# $(call quit,name): stop a running process by its exact name (like kora-os before
# dev/build/package) so the new build never races a running copy or a locked
# binary. Exact match only: `pkill -f` would also hit anything whose command line
# contains the repo path (shells, Vite, gopls). SIGTERM first, SIGKILL after ~3s.
ifeq ($(OS),Windows_NT)
open_app = cmd //c start "" "bin\\$(APP_NAME).exe"
quit = taskkill //F //IM "$(1).exe" >/dev/null 2>&1 || true
else ifeq ($(shell uname -s),Darwin)
open_app = open "bin/$(APP_NAME).app"
else
open_app = nohup "./bin/$(APP_NAME)" >/dev/null 2>&1 &
endif
ifneq ($(OS),Windows_NT)
quit = if pkill -x "$(1)" 2>/dev/null; then \
	  for _ in 1 2 3 4 5 6 7 8 9 10; do pgrep -x "$(1)" >/dev/null || break; sleep 0.3; done; \
	  pkill -9 -x "$(1)" 2>/dev/null; echo "stopped running $(1)"; fi; true
endif

.DEFAULT_GOAL := help
.PHONY: help install stop dev build build-windows package run bindings doctor ui serve headless build-server docker \
        test test-go test-fe typecheck lint vuln check sync sync-version bump-version rename clean

help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install frontend dependencies
	$(PNPM) install

stop: ## Quit the running app and local headless server
	@$(call quit,$(APP_NAME))
	@$(call quit,$(SERVER_BIN))

dev: ## Run the app with hot reload (Go + Vite); quits a running copy first
	@$(call quit,$(APP_NAME))
	$(WAILS) dev -config ./build/config.yml

build: ## Production binary for this OS in bin/; quits the running app first
	@$(call quit,$(APP_NAME))
	$(WAILS) build

build-windows: ## Cross-compile the Windows .exe (ARCH=amd64|arm64)
	$(WAILS) task windows:build ARCH=$(ARCH)

package: ## Platform bundle (.app / installer / AppImage); quits the running app, opens the new one (OPEN=0 to skip)
	@$(call quit,$(APP_NAME))
	$(WAILS) package
	@if [ "$(OPEN)" = "1" ]; then $(open_app); fi

run: ## Build and run the binary; quits the running app first
	@$(call quit,$(APP_NAME))
	$(WAILS) task run

bindings: ## Regenerate TypeScript bindings for Go services
	$(WAILS) generate bindings -ts -clean=true

doctor: ## Check the local Wails toolchain
	$(WAILS) doctor

ui: ## Build the frontend bundle (embedded by both binaries)
	$(PNPM) build

serve: ui ## Run the headless server locally (http://127.0.0.1:8088)
	@$(call quit,$(SERVER_BIN))
	go build -ldflags "-X main.version=$(VERSION)" -o bin/$(SERVER_BIN) ./cmd/server
	./bin/$(SERVER_BIN)

headless: serve ## Alias of serve (kora-os name)

build-server: ui ## Static headless server for a VPS → bin/server-$(SERVER_OS)-$(SERVER_ARCH)
	CGO_ENABLED=0 GOOS=$(SERVER_OS) GOARCH=$(SERVER_ARCH) go build -trimpath -buildvcs=false \
		-ldflags "-s -w -X main.version=$(VERSION)" -o bin/server-$(SERVER_OS)-$(SERVER_ARCH) ./cmd/server

docker: ## Headless server container image ($(IMAGE))
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE):$(VERSION) -t $(IMAGE):latest .

test: test-go test-fe ## Run all tests

test-go: ## Go tests with the race detector
	go test -race -count=1 ./internal/... ./cmd/... ./scripts/...

test-fe: ## Frontend tests (Vitest)
	$(PNPM) test

typecheck: ## Route typegen + tsc
	$(PNPM) typecheck

lint: ## golangci-lint (vet, staticcheck, errcheck, gosec, …) — same as CI
	go run $(GOLANGCI) run ./...

vuln: ## Known-vulnerability scan (Go + npm prod deps)
	go run $(GOVULNCHECK) ./...
	$(PNPM) audit --prod

check: lint typecheck test vuln ## Everything CI should run

sync: ## Propagate version (CHANGELOG.md) and brand (build/config.yml info:) everywhere
	go run ./scripts/sync-version
	$(WAILS) task common:update:build-assets

sync-version: sync ## Alias of sync

rename: ## Rename the project: make rename NAME=alo-system [DRY=1]
	@test -n "$(NAME)" || { echo "usage: make rename NAME=alo-system [DRY=1]"; exit 1; }
	go run ./scripts/rename $(if $(DRY),-dry-run) $(NAME)

bump-version: ## Bump the version: make bump-version BUMP=patch|minor|major|X.Y.Z
	@test -n "$(BUMP)" || { echo "usage: make bump-version BUMP=patch|minor|major|X.Y.Z"; exit 1; }
	go run ./scripts/sync-version $(BUMP)
	$(WAILS) task common:update:build-assets

clean: ## Remove build outputs (keeps frontend/dist/client/.gitkeep)
	@$(call quit,$(APP_NAME))
	rm -rf bin $(FE)/dist/server $(FE)/.react-router
	find $(FE)/dist/client -mindepth 1 ! -name .gitkeep -exec rm -rf {} +
