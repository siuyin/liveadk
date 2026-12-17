# 02-basic-audio-text

Minimal real-time audio + text demo. A Go server serves an embedded web UI and
bridges it to an ADK live agent over `/run_live`.

## Build & Run

```bash
go run ./cmd/02-basic-audio-text
```

Open `http://localhost:8080/` (or the URL printed at startup).

## Environment

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP listen port |
| `MODEL_NAME` | `gemini-4-live` | Gemini model used by the agent |
| `BASE_PATH` | `/` | URL prefix for all routes, for reverse proxies |
| `USER_ID` | `demo-user` | User id sent to the live agent |
| `GEMINI_API_KEY` | (required) | Google Generative AI API key |
| `TAVILY_API_KEY` | (required) | Tavily Search API key (web search tool) |

## Frontend Structure

All assets live under `web/` and are embedded via `//go:embed web`:

| File | Responsibility |
|---|---|
| `web/index.html` | Template; server injects runtime config as `data-*` attributes on `<body>` |
| `web/js/config.js` | Reads runtime config from `window.__LIVE_CONFIG__`, then `<body>` data attributes; `appName` is required |
| `web/js/app.js` | App orchestration; wires DOM, WebSocket, transcription, and audio |
| `web/js/websocket.js` | Pure WebSocket transport (no DOM or UI imports) |
| `web/js/ui.js` | DOM rendering helpers driven by elements passed to `initUI()` |
| `web/js/transcription.js` | Input/output transcription bubble state |
| `web/js/audio.js` | AudioWorklet player/recorder management and audio buffer |
| `web/js/utils.js` | Shared pure helpers |

### Runtime config and app identity

The agent name is defined once in `main.go` (`const appName = "basic-audio-text"`)
and injected into `index.html`; `config.js` picks it up along with `basePath`,
`userId`, and a server-generated `sessionId`. There are no hardcoded app names
or `/run_live` paths in the JS.

To override config without the server, set `window.__LIVE_CONFIG__` before the
module loads, or set `data-app-name`, `data-base-path`, `data-user-id`, and
`data-session-id` on `<body>`.

### DOM contract

`ui.js` no longer queries IDs at import time. `app.js` calls:

```js
initUI({
  messages: document.getElementById("messages"),
  badge: document.getElementById("badge"),
  consoleContent: document.getElementById("consoleContent"), // optional
  showAudioEvents: document.getElementById("showAudioEvents"), // optional
});
```

`messages` and `badge` are optional too; when an element is missing, its render
helper is a no-op. This page omits the event console, so console entries are
silently skipped. Provide `consoleContent` (and `showAudioEvents` if desired) to
enable it.

### Reusing the JS modules

The modules under `web/js/` can be dropped into another page or app:

1. Add the required element IDs and call `initUI()`.
2. Provide config via `data-*` attributes or `window.__LIVE_CONFIG__`.
3. Import `connectWebsocket`, `getWebSocketUrl`, `sendJson`, and `sendBinary`
   from `websocket.js`; transport does not touch the DOM.
4. If you want the full demo, reuse `app.js` as a reference orchestrator.

### WebSocket bridge

The client connects to:

```
ws(s)://<host><basePath>run_live?appName=...&userId=...&sessionId=...
```

`getWebSocketUrl(extraParams)` accepts optional query parameters. Audio is sent
as binary 16-bit PCM (16 kHz capture, 24 kHz playback); text and events are JSON.

## Routes

| Path | Purpose |
|---|---|
| `<basePath>` / `<basePath>index.html` | Rendered UI with injected config |
| `<basePath>*` | Embedded static assets (`js/`, `style.css`) |
| `<basePath>run_live` | Bidirectional ADK streaming WebSocket |
