# 03-image-response

Real-time voice assistant with image search. A Go server serves an embedded web UI and
bridges it to an ADK live agent over `/run_live`. The agent can search for images using
Tavily and render them in an Images section side by side with the Transcript.

## Build & Run

```bash
go run ./cmd/03-image-response
```

Open `http://localhost:8080/` (or the URL printed at startup).

## Tests

```bash
go test ./...
cd internal/assets && npm install && npm test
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
| `TAVILY_API_KEY` | (required) | Tavily Search API key (web search tool) |
| `TAVILY_IMAGE_QUERY_PATTERN` | `image|picture|photo|pic|screenshot|diagram|chart` | Regex (case-insensitive) matching queries that should return image links via Tavily |
| `IMAGE_CHECK_TIMEOUT` | `5s` | Max time to wait when validating each image URL with a HEAD request before considering it broken |

## Images section

The UI renders an **Images** section side by side with the **Transcript** on wider screens (≥ 40rem), and stacked on mobile. When the agent calls the `imgDisp` tool, Tavily returns candidate image URLs which are validated with a HEAD request before being sent to the client — only working links (HTTP 2xx) are rendered into the Images section. Invalid URLs are silently dropped. Rendered images are capped at `30vh` height and scrollable within the section.

## Structure

The command embeds only its app-specific assets under `web/` via
`//go:embed web`. Shared Go packages live under `internal/` and shared browser
modules under `internal/assets/js`.

| Path | Responsibility |
|---|---|
| `cmd/02-basic-audio-text/main.go` | Thin wiring: config → ADK model/agent → tools → server |
| `internal/cfg` | Environment config, base-path normalisation, session IDs |
| `internal/inttool` | Tavily search tools (`tavily_search` for general web info, `imgDisp` for image links) |
| `internal/assets` | Shared browser modules embedded via `//go:embed js`; `assets.FS()` passed to `svr` |
| `internal/svr` | Templates, static serving, shared-JS overlay, `run_live` route |
| `web/index.html` | Template; server injects runtime config as `data-*` attributes on `<body>` |
| `web/style.css` | Page styles |
| `web/js/app.js` | Page orchestration: DOM wiring, reconnect, inputs, start/stop |

Shared JS modules (`internal/assets/js/`):

| File | Responsibility |
|---|---|
| `config.js` | Reads runtime config from `window.__LIVE_CONFIG__`, then `<body>` data attributes; `appName` is required |
| `websocket.js` | Pure WebSocket transport (no DOM or UI imports) |
| `ui.js` | DOM rendering helpers driven by elements passed to `initUI()` |
| `transcription.js` | Input/output transcription bubble state |
| `audio.js` | AudioWorklet player/recorder management and audio buffer |
| `audio-recorder.js`, `audio-player.js`, `pcm-*-processor.js` | Worklet setup and PCM processors |
| `events.js` | Pure incoming-event classification/summary for the console |
| `live-client.js` | Incoming event dispatch and outgoing message sending |
| `utils.js` | Shared pure helpers |

`main.go` passes `assets.FS()` to `svr.Options.Shared`; `internal/svr` overlays
the shared `js/` tree on the app's own `web/js/` and serves it under
`<basePath>js/`, so `app.js` can keep relative imports.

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

The shared modules under `internal/assets/js/` can be dropped into another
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
LIVEAGENT_VOICE=Elio go run ./cmd/03-image-response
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
BASE_PATH=/live go run ./cmd/03-image-response
```

See `nginx.conf.example` for a complete nginx config proxying `example.com/live`. Key
points:

- `proxy_pass http://backend;` (no trailing path) so the `/live/` prefix reaches the
  backend unchanged; the backend strips it internally for static files and matches
  routes including the prefix.
- `proxy_pass http://backend/;` (with trailing path) would strip `/live/` and break
  routing, so do not use it.
- WebSocket upgrade headers (`Upgrade`, `Connection`) are required for `/live/run_live`.
- Add `location = /live { return 301 /live/; }` so the no-trailing-slash form works,
  since asset URLs resolve relative to the document URL ending in `/`.

