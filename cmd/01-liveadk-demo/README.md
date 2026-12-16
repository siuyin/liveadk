# liveadk-demo

Real-time bidirectional streaming AI agent using Google ADK Go with a web UI for transcription display and session control.

## Build & Run

```bash
go build -o liveadk-demo ./cmd/01-liveadk-demo
go run ./cmd/01-liveadk-demo
# cleanup: rm liveadk-demo
```

## Frontend Structure

The static UI (embedded into the Go binary via `//go:embed static`) lives under `cmd/01-liveadk-demo/static/`.

### `static/js/app.js` — Orchestrator

`app.js` wires together the focused UI modules:

- `ui.js` — DOM rendering (console, messages, bubbles, status)
- `websocket.js` — WebSocket connection management
- `transcription.js` — transcription bubble state
- `audio.js` — AudioWorklet management
- `utils.js` — shared helpers

Entry point: **`connect()`** — called at the bottom of `app.js` to open the WebSocket to `/run_live` and register all event listeners:

```js
connect();
```

Other key functions in `app.js`:

- `handleIncomingMessage(data)` — parses ADK events and dispatches to transcription/message/audio handlers
- `sendMessage(message)` — sends a user text message to the server
- `handleRunConfigChange()` — reconnects the WebSocket when RunConfig checkboxes change
- Camera handling — `openCameraPreview`, `toggleVideoStreaming`, `captureImageFromPreview`, etc.
- File send handling via `sendFileButton`/`fileInput`

### Modules

| File | Responsibility |
|------|----------------|
| `static/js/app.js` | Application orchestration; starts with `connect()` |
| `static/js/ui.js` | DOM rendering helpers |
| `static/js/websocket.js` | WebSocket connection lifecycle |
| `static/js/transcription.js` | Input/output transcription bubble state |
| `static/js/audio.js` | AudioWorklet player/recorder management |
| `static/js/utils.js` | Shared pure helpers |

### Tests

```bash
cd cmd/01-liveadk-demo && npm test
```

## Go ↔ JS Interaction

`main.go` serves the embedded UI and bridges it to the ADK agent:

### Asset serving

All HTML/JS/CSS under `static/` are embedded into the Go binary at build time via `//go:embed static` (`main.go`). The `static/` directory is mounted as the web root so `/` serves `index.html`:

```go
//go:embed static
var staticFiles embed.FS
```

`index.html` loads `js/app.js` as an ES module:

```html
<script src="js/app.js" type="module"></script>
```

### WebSocket bridge (`/run_live`)

`main.go` registers the bidirectional streaming handler at `/run_live` via `registerRunLiveRoute()`. `app.js` opens a WebSocket to `ws://<host>/run_live?appName=...&userId=...&sessionId=...` by calling `connect()` at startup.

Data flows:

1. **Browser → Go**: `app.js` sends JSON (`content`, `blob`) or binary PCM audio frames over the WebSocket.
2. **Go → Browser**: ADK events stream back as JSON over the same WebSocket; `app.js` parses them in `handleIncomingMessage()` and renders transcriptions, messages, and audio.

### Routes

| Path | Handler | Purpose |
|------|---------|---------|
| `/` / `/static/*` | `registerStaticRoutes()` | Serves embedded HTML/JS/CSS |
| `/run_live` | `registerRunLiveRoute()` | Bidirectional ADK streaming WebSocket |

