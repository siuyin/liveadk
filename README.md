# Live ADK Agent Demo

Real-time bidirectional streaming AI agent using Google ADK Go with a simple web UI for transcription display and session control.

## Setup

```bash
go build -o liveadk-demo ./cmd/01-liveadk-demo
```

## Run

```bash
GEMINI_API_KEY=<your-api-key> go run ./cmd/01-liveadk-demo
```

Open `http://localhost:8081` in your browser to access the UI.

## Configuration

| Environment variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server listen port |
| `MODEL_NAME` | `gemini-4-live` | Gemini model name |
| `GEMINI_API_KEY` | (required) | Google Generative AI API key |
| `TAVILY_API_KEY` | (required) | Tavily Search API key |
| `BASE_PATH` | `/` | Base path for routes behind a reverse proxy |

### Working model name

The tested working model  is `gemini-3.1-flash-live-preview`. Override with `MODEL_NAME` if needed.

## Commands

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

# Playwright E2E tests
cd cmd/01-liveadk-demo/playwright && npm install && npx playwright test

```

## Testing

### Go tests

Run all Go tests:

```bash
go test ./...
```

Run Go tests for the demo package only:

```bash
go test ./cmd/01-liveadk-demo/... -v
```

### JavaScript tests

JS unit tests live under `cmd/01-liveadk-demo/utils.test.js` and
`internal/webui/test/`, and run with vitest:

```bash
cd cmd/01-liveadk-demo && npm install && npm test
cd internal/webui && npm install && npm test
```

They cover the pure helpers in `utils.js`, plus shared event summarising, config
normalisation, and WebSocket URL building in `internal/webui`.

## Code organization

- `internal/` - reusable packages:
  - `cfg` - environment config, base-path normalisation, session IDs
  - `agt` - Gemini model and live agent creation
  - `inttool` - ADK tools (Tavily search)
  - `svr` - HTTP server, templates, static assets, shared-JS overlay, `run_live`
  - `webui` - embedded shared browser modules and their vitest tests
- `cmd/01-liveadk-demo/` - application entry (`main.go`) and embedded assets (`static/`)
- `cmd/02-basic-audio-text/` - application entry (`main.go`) and embedded assets (`web/`)

See `AGENTS.md` for full project conventions.
