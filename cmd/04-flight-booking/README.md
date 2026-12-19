# 04-flight-booking

Real-time voice assistant with flight search and booking. A Go server serves an embedded web UI and
bridges it to an ADK live agent over `/run_live`. The agent can search for available flights between
Singapore, London and New York using `flightBookingTool`, and confirm a specific flight using
`confirmFlightBookingTool`.

## Build & Run

```bash
go run ./cmd/04-flight-booking
```

Open `http://localhost:8080/` (or the URL printed at startup).

## Tests

```bash
go test ./...
cd cmd/04-flight-booking && npm install && npm test
```

## Environment

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP listen port |
| `MODEL_NAME` | `gemini-4-live` | Gemini model used by the agent |
| `BASE_PATH` | `/` | URL prefix for all routes, for reverse proxies (e.g. `/live/`) |
| `USER_ID` | `demo-user` | User id sent to the live agent |
| `LIVEAGENT_VOICE` | `Elio` | Prebuilt voice name for agent speech output |
| `GEMINI_API_KEY` | (required) | Google Generative AI API key |

## Tools

| Tool | Purpose | Inputs |
|---|---|---|
| `flightBookingTool` | Search available flights between Singapore, London and New York | `origin`, `destination`, `passengers`, `date` |
| `confirmFlightBookingTool` | Confirm or book a specific flight | `flight_number`, `passengers` |

## Structure

The command embeds only its app-specific assets under `web/` via
`//go:embed web`. Shared Go packages live under `cfg/`, `inttool/`, `svr/`
and `assets/` at the repo root.

| Path | Responsibility |
|---|---|
| `cmd/04-flight-booking/main.go` | Thin wiring: config → ADK model/agent → tools (search + confirm) → server |
| `cfg/` | Environment config, base-path normalisation, session IDs |
| `inttool/` | ADK tools: `flightBookingTool` (search dummy flight data), `confirmFlightBookingTool` (confirm booking with confirmation code) |
| `svr/` | Templates, static serving, shared-JS overlay, `run_live` route |
| `assets/` | Shared browser modules embedded via `//go:embed js`; `assets.FS()` passed to `svr` |
| `web/index.html` | Template; server injects runtime config as `data-*` attributes on `<body>` |
| `web/style.css` | Page styles |
| `web/js/app.js` | Page orchestration: DOM wiring, reconnect, inputs, start/stop |
| `web/js/tests/app.test.js` | Vitest tests for `handleFlightDetailsResponse` (search + confirm) |

`main.go` passes `assets.FS()` to `svr.Options.Shared`; `svr` overlays
the shared `js/` tree on the app's own `web/js/` and serves it under
`<basePath>js/`, so `app.js` can keep relative imports.

### Runtime config and app identity

The agent name is defined once in `main.go` (`const appName = "flight-booking"`)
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

The shared modules under `assets/js/` can be dropped into another
page or app:

1. Add the required element IDs and call `initUI()`.
2. Provide config via `data-*` attributes or `window.__LIVE_CONFIG__`.
3. Import `connectWebsocket`, `getWebSocketUrl`, `sendJson`, and `sendBinary`
   from `websocket.js`; transport does not touch the DOM.
4. Use `createLiveClient()` from `live-client.js` to dispatch events and send
   text, or reuse `web/js/app.js` as a reference orchestrator.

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

## Voice

The agent's prebuilt output voice is set via the `LIVEAGENT_VOICE` environment
variable, defaulting to `Elio`. It is passed to the Gemini Live API through
`SpeechConfig.VoiceConfig.PrebuiltVoiceConfig.VoiceName`:

```bash
LIVEAGENT_VOICE=Elio go run ./cmd/04-flight-booking
```

Supported voice names are Gemini Live prebuilt voices (e.g. `Aoede`, `Charon`,
`Fenrir`, `Kore`, `Puck`, `Zephyr`, `Elio`). Set `LIVEAGENT_VOICE=` to use the
Gemini default voice.

## Reverse Proxy (nginx)

The server is already base-path aware: routes, static assets, and the WebSocket URL
are all relative to `BASE_PATH`. The client reads `basePath` from the `data-base-path`
attribute injected into `<body>`, so no JS changes are needed.

Run the backend with `BASE_PATH=/live`:

```bash
BASE_PATH=/live go run ./cmd/04-flight-booking
```
