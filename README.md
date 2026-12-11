# Go Boilerplate

Desktop app starter: **Wails 3** (Go) + **React Router 8** (framework mode, SPA) + **shadcn/ui** (Base UI, Tailwind v4).
The same UI also runs **headless on a server / VPS** in a browser (`cmd/server`, see below).

## Requirements

- Go 1.27.4+, Node 22.22+ (`.nvmrc`), pnpm 12 (`packageManager` in `frontend/package.json`)
- `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`

## Start a new project from this one

One command renames everything: Go module path, app name, bundle ID (and so the
data directory), binary/package/Docker names, the update-feed repo URL and the
generated `frontend/bindings/<module>` folder.

```sh
make rename NAME=alo-system DRY=1   # preview the file list
make rename NAME=alo-system         # github.com/luviaGroup/alo-system, "Alo System", com.luvia.alosystem
rm -rf .git && git init             # optional: fresh history
make check
```

Override any derived value: `go run ./scripts/rename -name "Alo" -id io.acme.alo -module github.com/acme/alo alo-system`.
The current names are read from `go.mod` and `build/config.yml`, so it works again
on an already-renamed project. `node_modules`, `dist`, `bin`, `.git` and binary
files are never touched; company/copyright (`companyName` in `build/config.yml`) stays manual.

## Commands

Run `make` to list everything. The usual ones:

| Command                 | What it does                                          |
| ----------------------- | ----------------------------------------------------- |
| `make install`          | Install frontend dependencies                         |
| `make dev`              | Run with hot reload (Go + Vite)                       |
| `make build`            | Production binary in `bin/`                           |
| `make package`          | Platform bundle (`.app`, installer, AppImage), then opens it (`OPEN=0` to skip) |
| `make stop`             | Quit the running app and local server                 |
| `make test`             | Go tests (race detector) + Vitest                     |
| `make check`            | lint + typecheck + tests + vulnerability scans (CI)   |
| `make bindings`         | Regenerate TS bindings after changing a Go service    |
| `make bump-version BUMP=minor` | Bump the version in CHANGELOG.md and sync it everywhere |
| `make sync`             | Re-apply version + brand to all generated files       |
| `make rename NAME=alo-system` | Rename the whole project (see above; `DRY=1` to preview) |
| `make serve`            | Headless server locally (http://127.0.0.1:8088)      |
| `make build-server`     | Static Linux server binary for a VPS (`SERVER_ARCH=arm64`) |
| `make docker`           | Headless server container image                       |
| `make clean`            | Remove build outputs                                  |

Like kora-os, `dev`, `run`, `build`, `package` and `clean` first quit a running
copy of the app (exact process name, SIGTERM then SIGKILL after ~3s), so a new
build never races the old one or hits a locked binary on Windows.

The Makefile only wraps `wails3`, `go` and `pnpm`; the real build pipeline is
`Taskfile.yml` + `build/*/Taskfile.yml` (`wails3 task --list`).

## Layout

```
main.go                       # desktop entry (Wails)
cmd/server/                   # headless entry (VPS): pure Go, no Wails, CGO_ENABLED=0
frontend/assets.go            # embeds frontend/dist/client for both binaries
internal/
  app/                        # Wails wiring: services, window options, config
  web/                        # HTTP server for browsers: auth, /api/rpc allowlist, SSE events, SPA
  headless/                   # server mode: wires the browser-safe services into web, graceful shutdown
  brand/                      # app name/ID (generated), update feed
  system/                     # SystemService.Info()  — app/platform metadata
  settings/                   # SettingsService.Get/Update — JSON file, atomic writes
  desktop/                    # window lifecycles (lazy, idle-destroy), tray/memory natives
frontend/                     # structure mirrors kora-os
  app/
    root.tsx                  # HTML shell; clientLoader primes global stores
    routes.ts                 # remix-flat-routes
    routes/(main)+/
      _layout.tsx             # AppLayout for every page
      _index.tsx              # /
      _404.$.tsx              # unknown URL → /
      settings+/_index.tsx    # /settings
      settings+/_components/  # route-private components
      **/__tests__/           # colocated tests (ignored by the router)
    layouts/                  # AppLayout (sidebar) + TitleBar (language, theme, settings, notifications)
    context/
      wailsBridge.ts          # ONLY place that imports @bindings; picks Wails or HTTP per runtime
      webTransport.ts         # browser mode: fetch /api/rpc + one shared EventSource
      I18nContext.tsx         # zustand i18n store (persisted)
    stores/                   # zustand stores: settings, system, notifications
    components/               # shared components; ui/ = shadcn (generated)
    lib/                      # pure helpers, locales
  bindings/                   # generated by `wails3 generate bindings` — do not edit
  tests/                      # test setup + cross-cutting tests
build/                        # Wails platform assets & Taskfiles (generated)
```

### Frontend data flow

```
component ──selector──▶ zustand store ──action──▶ wailsBridge ──▶ Go service
route clientLoader ──▶ store.load()   (prime before render, no flash)
```

Components never call the bridge or bindings directly, and loaders return
`null` — state is read from stores with selectors.

Notifications: `useNotificationStore.getState().addNotification({ title, body, link? })`
from anywhere; the bell in the title bar shows the unread count.

Libraries (core set from kora-os, unused ones dropped): React Router 8 + remix-flat-routes,
zustand, shadcn (base-nova, Base UI), Tailwind v4, @tabler/icons-react
(direct-import Vite plugin), date-fns, Inter. Add @mantine/form, zod or motion
when a feature needs them.

## Adding a backend feature

1. Write a failing test in `internal/<feature>/service_test.go`, then the service.
2. Register it in `internal/app/app.go` → `Options()`.
3. `wails3 generate bindings -ts` and import from `@bindings/<feature>`.
4. Expose it in `context/wailsBridge.ts`, add a zustand store in `stores/`
   (test it by mocking `@/context/wailsBridge`), and read it from components
   with selectors. Prime it from the route's `clientLoader` if needed.

## Desktop shell (kora-os model, RAM-first)

- **Tray** (`internal/app/shell.go`): Spotlight, Open, Settings, Quit. On macOS
  the icon is pinned next to the battery so notched menu bars don't hide it.
- **Global shortcuts**: `⌘⇧Space` toggles Spotlight, `⌘⇧K` opens the main window.
- **Closing the main window keeps the app in the tray** and destroys the
  webview (its WebContent process is killed). Minimised > 2 min → destroyed;
  unfocused > 45 s → caches trimmed. Dock click / shortcut recreates it.
- **Spotlight** is a floating panel built from `spotlight.html` — a separate,
  router-free bundle. Hidden > 3 min → destroyed. The same palette runs in-app on `⌘K`.
- Window lifecycles live in `internal/desktop` (`Lazy`), unit-tested with a fake
  clock; native memory/tray helpers are in `internal/desktop/*_darwin.go`.
- Go GC is tuned for an idle tray app (`GOGC=35`, soft limit 64 MiB, in `main.go`).

## System integration (from kora-os)

| Feature | Where |
| --- | --- |
| Single instance (second launch shows the app) | `internal/app/app.go` |
| Launch at login, starts hidden in the tray | `internal/startup`, Settings |
| Rebindable global shortcuts (persisted) | `internal/shortcuts`, Settings |
| Update check (GitHub Releases, daily) | `internal/updater`, Settings → Updates |
| Native notifications (background → OS) | `internal/notify`, `components/SystemSync.tsx` |
| macOS: hide Dock icon, unread badge, app menu | `internal/desktop/tray_darwin.go`, Settings |
| Windows: frameless window + caption buttons, WebView2 tuning | `app.go` `MainWindow`, `layouts/WindowControls.tsx` |
| Logs: `<data dir>/logs/app.log` (JSON, 5 MiB rotation) | `internal/logger` |
| Toasts, per-section error boundary, ⌘/ shortcuts sheet | `components/` |
| Profiling: `go build -tags pprof` → `127.0.0.1:6060` | `pprof_debug.go` |

## Security defaults

- Wails makes **every exported method** of a bound value callable from JS, so
  services with Go-only methods are bound through narrow `UI` facades
  (`TestOnlyUIMethodsAreExposedToJS` guards this). Validate every input
  (see `settings.Update`, `desktop.OpenMain`, `notify.Notify`).
- Production builds disable devtools (Wails `production` tag) and ship a strict
  Content-Security-Policy (`frontend/app/lib/csp.ts`): same-origin only, no eval.
- External links (`http(s)`, `mailto`, `tel`) open in the system browser
  (`components/ExternalLinkGuard.tsx`), never inside the app window.
- App data lives in a `0700` per-user directory; startup failures are written to
  `<data dir>/startup.log` (GUI builds have no console).
- Wails "server mode" (HTTP, no auth) tasks were removed on purpose: bound
  services would be reachable over the network. Use `cmd/server` instead
  (authenticated, explicit method allowlist).

## Headless server / VPS (from kora-os)

`cmd/server` serves the same UI to a browser, for a machine with no display.
It never imports Wails, so it is a single static binary (`CGO_ENABLED=0`, ~11 MB,
~13 MB RSS idle) — CI builds it on a bare Ubuntu runner to prove it.

- **Transport**: the frontend detects it is not inside Wails (`lib/runtime.ts`)
  and `wailsBridge` switches to `POST /api/rpc` + Server-Sent Events at
  `/api/events` (same event names as the desktop app). Only the methods listed in
  `internal/headless` are callable: system info, settings, update check.
  Desktop-only features (windows, tray, global shortcuts, launch at login,
  Dock, native notifications) are hidden or inert.
- **Auth**: a 256-bit access token, created on first run in
  `<data dir>/server.token` (0600) and reused across restarts (delete it to
  rotate), or set `APP_TOKEN` (≥ 32 chars). Browsers sign in once at `/login`
  and get an `HttpOnly`, `SameSite=Strict` session cookie (`Secure` behind
  HTTPS) that is derived from — not equal to — the token. Scripts use
  `Authorization: Bearer <token>`. The token is never logged.
- **Hardening**: binds `127.0.0.1` by default and refuses other addresses
  without `-allow-remote`; rejects foreign `Host` headers (DNS rebinding) and
  cross-site requests (CSRF); CSP/`X-Frame-Options`/`nosniff` headers; bounded
  bodies, timeouts and event streams; graceful shutdown on SIGTERM.
- **Config**: flags or env — `-addr`/`APP_ADDR`, `-public-host`/`APP_PUBLIC_HOST`,
  `-allow-remote`/`APP_ALLOW_REMOTE=1`, `-data-dir`/`APP_DATA_DIR`; `APP_TOKEN`
  is env-only. `GET /health` is public (for monitors).

Deploy on a VPS (recommended: loopback + HTTPS reverse proxy):

```sh
make build-server                       # → bin/server-linux-amd64 (SERVER_ARCH=arm64 for ARM)
scp bin/server-linux-amd64 vps:/tmp/ && ssh vps sudo install -m 0755 /tmp/server-linux-amd64 /usr/local/bin/app-server
# deploy/app-server.service: sandboxed systemd unit (set APP_PUBLIC_HOST)
# deploy/Caddyfile:         automatic HTTPS → 127.0.0.1:8088
sudo cat /var/lib/app-server/server.token   # paste on https://app.example.com/login
```

Or with Docker: `make docker`, then
`docker run -d -p 127.0.0.1:8088:8088 -v app-data:/data go-boilerplate-server`
(token: `docker exec <id> cat /data/server.token`).

Developing the browser mode: `make serve` in one terminal and `pnpm --dir frontend dev`
in another, then open `http://127.0.0.1:9245/login` (Vite proxies `/api` and `/login`).

## Versioning

`CHANGELOG.md` is the single source of truth (as in kora-os): its top
`## [X.Y.Z] - date` entry is the app version.

- `make bump-version BUMP=patch|minor|major|X.Y.Z` adds a new entry, then syncs.
- `make sync-version` copies the current version to `build/config.yml`
  (→ Info.plist, Windows metadata, the `-X main.version` ldflag) and
  `frontend/package.json`, then regenerates platform assets.

Never edit the version anywhere else.

## Brand & feature flags

- **Brand**: `productName` / `productIdentifier` in `build/config.yml` `info:`.
  `make sync` regenerates `internal/brand/brand_gen.go` and `frontend/app/lib/brand.ts`.
- **Feature flags**: `internal/features/features.json`. Embedded into both Go binaries
  and imported by the frontend at build time — a shipped app never reads flags
  from its working directory. Use `isEnabled("spotlight")` in TS and
  `features.Default().Enabled("spotlight")` in Go.
