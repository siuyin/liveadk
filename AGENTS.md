# AGENTS.md - Live ADK Agent Demo

## Project Overview

Real-time bidirectional streaming AI agent using Google ADK Go with a simple web UI for transcription display and session control.

## Key Commands

```bash
# Build
go build -o liveadk-demo ./cmd/01-liveadk-demo

# Run
go run ./cmd/01-liveadk-demo

# Go tests
go test ./...

# Go vet
go vet ./...

# JavaScript tests
cd cmd/01-liveadk-demo && npm install && npm test
cd cmd/03-image-response/web/js && npm install && npm test
cd assets && npm install && npm test

# Playwright E2E tests
cd cmd/01-liveadk-demo/playwright && npm install && npx playwright test
```

## Code Organization

### Reusable packages (repo root)

- `cfg/` - Configuration loading via `github.com/siuyin/dflt`, base-path normalisation, session IDs
- `inttool/` - ADK tools (Tavily search, image display)
- `svr/` - HTTP server with embedded assets, WebSocket routing, base path support, shared-JS overlay
- `assets/` - Embedded shared browser modules (`js/`) and vitest tests

### `cmd/01-liveadk-demo/` - Application entry

- `main.go` - Loads config, creates agent and server, starts HTTP listener
- `assets/` - Embedded HTML, CSS, JavaScript (`//go:embed assets`)

### `cmd/03-image-response/` - Image response demo

- `main.go` - Loads config, creates image-capable agent and server, starts HTTP listener
- `web/` - Embedded app-specific HTML, CSS, JavaScript (`//go:embed web`)
- `web/js/tests/` - Vitest tests for the page JS

### `cmd/04-flight-booking/` - Flight Booking demo

- `main.go` - Loads config, creates flight-capable agent with search + confirm tools and server, starts HTTP listener
- `web/` - Embedded app-specific HTML, CSS, JavaScript (`//go:embed web`)
- `web/js/tests/` - Vitest tests for the page JS

## Action Mode

The default action mode is to plan, discuss, or show fix diffs. Do not make code edits unless explicitly approved or directly and explicitly asked to make a fix.

## Conventions

### Go

- Follow [Effective Go](https://go.dev/doc/effective_go)
- No `else` blocks (guard clauses / early returns)
- Package names match directory names
- Exported functions have tests in `*_test.go`
- Error strings: lowercase, no trailing punctuation, wrapped once with `%w`
- Remove any output binary after building it (do not leave `liveadk-demo` or similar artifacts in the repo)

### JavaScript

- ES modules (`type="module"`)
- Split into focused, single-responsibility files:
  - `app.js` - page orchestration
  - `live-client.js` - incoming event dispatch and outgoing messages
  - `events.js` - pure event summarising
  - `websocket.js` - connection management
  - `ui.js` - DOM rendering
  - `transcription.js` - transcription state
  - `audio.js` - AudioWorklet management
  - `utils.js` - shared helpers
- No comments unless necessary

### Assets

- HTML/CSS/JS embedded via `//go:embed assets` in `cmd/01-liveadk-demo/main.go`
- Styling uses [Open Props](https://open-props.style/) CDN links
- CSS variables from open-props (not modernized/custom CSS)

## Reverse Proxy Support

Set `BASE_PATH` env var (default `/`) for deployment behind a proxy.
All routes are prefixed with `BASE_PATH`. WebSocket URL is `BASE_PATH + "run_live"`.

## Initial Prompt

On session start, the client sends "Briefly introduce yourself." to the model.