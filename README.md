# Live ADK Agent Demo

Real-time bidirectional streaming AI agent using Google ADK Go with a simple web UI for transcription display and session control.

## Setup

```bash
go build -o liveadk-demo ./cmd/02-basic-audio-text
```

## Run

```bash
GEMINI_API_KEY=<your-api-key> TAVILY_API_KEY=<your-tavily-key> go run ./cmd/02-basic-audio-text
```

Open `http://localhost:8080` in your browser to access the UI.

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
go build -o liveadk-demo ./cmd/02-basic-audio-text

# Run
go run ./cmd/02-basic-audio-text

# Go tests
go test ./...

# Go vet
go vet ./...

# JavaScript tests
cd assets && npm install && npm test

```

## Testing

### Go tests

Run all Go tests:

```bash
go test ./...
```

### JavaScript tests

JS unit tests live under `assets/test/`, and run with vitest:

```bash
cd assets && npm install && npm test
```

They cover the pure helpers in `utils.js`, plus shared event summarising, config
normalisation, and WebSocket URL building in `assets`.

## Code organization

- Root-level reusable packages:
  - `cfg` - environment config, base-path normalisation, session IDs
  - `inttool` - ADK tools (Tavily search)
  - `svr` - HTTP server, templates, static assets, shared-JS overlay, `run_live`
  - `assets` - embedded shared browser modules and their vitest tests
- `cmd/02-basic-audio-text/` - application entry (`main.go`) and embedded assets (`web/`); basic audio and text mode quick start
- `cmd/01-liveadk-demo/` - application entry (`main.go`) and embedded assets (`static/`); shows the full capabilities of the live models (audio, image, video and text), for more complex use cases
- `cmd/04-flight-booking/` - application entry (`main.go`) and embedded assets (`web/`); flight search and booking demo

See `AGENTS.md` for full project conventions.
