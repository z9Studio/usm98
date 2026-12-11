# Changelog

The top entry is the app version — the single place to change it.
Bump with `make bump-version BUMP=patch|minor|major|X.Y.Z`, then fill in the notes.

## [0.2.0] - 2026-11-20

- **Headless server / VPS** (`cmd/server`): the same UI in a browser, pure-Go static
  binary, token sign-in, RPC allowlist + SSE, systemd/Caddy/Docker deploy files
- **`make rename NAME=my-app`**: turn the boilerplate into a new project in one step

- **Spotlight**: ⌘K palette in the app and a floating ⌘⇧Space panel (kora-os UI)
- **System tray**: lives next to the battery; closing the window keeps the app in the tray
- **RAM-first windows**: webviews are destroyed when closed or idle; memory trimmed on blur
- Title bar with language, theme, settings and notifications

## [0.1.0] - 2026-11-20

- Wails 3 + React Router + shadcn/ui + zustand desktop boilerplate
