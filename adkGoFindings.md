# ADK Go v2.9.2 Live Session Incompatibilities with gemini-4-live

## Executive Summary

The `google.golang.org/adk/v2` package's `RunLiveHandler` and related internals have several incompatibilities with `gemini-4-live` on the v1beta API that prevent real-time bidirectional audio streaming from working correctly. These issues manifest as: audio input reaches the server but no audio response is generated/played back.

---

## Root Cause Analysis

### 1. Missing `RealtimeInputConfig` in `RunLive` call
**Location:** `server/adkrest/controllers/runtime.go:609-614` (`RunLiveHandler`)

**Issue:** The `RunLive` call hardcodes `agent.LiveRunConfig` without setting `RealtimeInputConfig`. This means `AutomaticActivityDetection` is nil/disabled by default.

**Impact:** Gemini's server-side VAD never triggers, so the model never detects when the user finishes speaking and never generates a response.

**Fix Required:** Add `RealtimeInputConfig` with `AutomaticActivityDetection.Disabled = false` to `LiveRunConfig`.

```go
RealtimeInputConfig: &genai.RealtimeInputConfig{
    AutomaticActivityDetection: &genai.AutomaticActivityDetection{
        Disabled: false,
    },
    TurnCoverage: genai.TurnCoverageTurnIncludesAllInput,
}
```

---

### 2. Audio field mismatch: `Media:` vs `Audio:` in `SendRealtimeInput`
**Location:** `internal/llminternal/googlellm/live_connection.go:207-208`

**Issue:** For non-3.x Live models (including `gemini-4-live`), ADK sends audio via the `Media` field of `genai.LiveRealtimeInput`, but `gemini-4-live` expects audio in the `Audio` field.

```go
// Current ADK code (non-3.x models):
return c.sdkSession.SendRealtimeInput(genai.LiveRealtimeInput{
    Media: v,  // WRONG for gemini-4-live
})

// Working implementation pattern:
return c.sdkSession.SendRealtimeInput(genai.LiveRealtimeInput{
    Audio: v,  // CORRECT for gemini-4-live
})
```

**Impact:** Gemini receives audio bytes in the wrong field, accepts the connection, but ignores the audio payload and never generates a response.

---

### 3. Missing `ProactiveAudio` configuration
**Location:** `LiveRunConfig` in handler initialization

**Issue:** `gemini-4-live` requires `Proactivity.ProactiveAudio = true` to generate audio responses. Without this, the model accepts audio input but never produces audio output.

**Required Config:**
```go
Proactivity: &genai.ProactivityConfig{
    ProactiveAudio: new(true),
}
```

---

### 4. Event serialization format mismatch
**Location:** Custom handler in `main.go` (bypassing `RunLiveHandler`)

**Issue:** The custom WebSocket handler used `json.Marshal(event)` on the raw `session.Event` struct, producing JSON with Go field names (`LLMResponse.Content`, `LLMResponse.TurnComplete`) instead of the REST API format (`content`, `turnComplete`) expected by the client UI.

**Client expects:**
```json
{
  "content": {"parts": [{"inlineData": {"mimeType": "...", "data": "..."}}]},
  "turnComplete": true
}
```

**ADK produced (raw struct):**
```json
{
  "LLMResponse": {
    "Content": {"parts": [{"inlineData": {"mime_type": "...", "data": "..."}}]},
    "TurnComplete": true
  }
}
```

**Fix:** Implemented `adkEventFromSessionEvent()` to convert `session.Event` to the REST API format with correct field names.

---

### 5. JSON field name mismatch in `inlineData`
**Location:** `genai.Blob` JSON tags vs client parser

**Issue:** `genai.Blob` uses snake_case JSON tags (`mime_type`, `data`), but the client JavaScript parser expects camelCase (`mimeType`, `data`).

**Server produces:** `{"inlineData": {"mime_type": "...", "data": "..."}}`
**Client expects:** `{"inlineData": {"mimeType": "...", "data": "..."}}`

**Fix applied:** Changed client parser at `app.js:726` from `part.inlineData.mimeType` to `part.inlineData.mime_type` to match server output.

---

### 6. Missing `RealtimeInputConfig` in ADK Controller Config
**Location:** `RuntimeAPIControllerConfig` struct

**Issue:** The `RuntimeAPIControllerConfig` struct has no field for `RealtimeInputConfig` or `LiveRunConfig` options, making it impossible to configure `AutomaticActivityDetection` or other live session parameters through the controller API.

---

### 7. MIME type mismatch
**Client sends:** `audio/pcm;rate=16000`  
**Working impl uses:** `audio/l16;rate=16000`

The genai library may not recognize `audio/pcm` as valid audio input. The working implementation uses `audio/l16;rate=16000`.

---

### 8. Client-side AudioContext suspension
**Location:** `static/js/audio-player.js`

**Issue:** `AudioContext` created in `startAudioPlayerWorklet()` was not being resumed after async worklet loading. Browsers keep AudioContext in `suspended` state until explicitly resumed after a user gesture. The async `addModule()` call consumed the user gesture before `resume()` could be called.

**Fix applied:** Added `await audioContext.resume()` after `AudioContext` creation.

---

### 9. AudioContext sample rate mismatch risk
**Client sends:** 16kHz (`audio/pcm;rate=16000`)  
**Model returns:** 24kHz (`audio/pcm;rate=24000`)  
**Player AudioContext:** 24kHz  

This actually matches correctly for playback, but the recorder uses 16kHz while the player uses 24kHz - both are correct for their respective directions.

---

### 10. Client-side VAD conflicting with server-side VAD
The client-side VAD (`VAD` object in `app.js`) sends `activityStart`/`activityEnd` messages which may conflict with server-side `AutomaticActivityDetection`. With server-side VAD enabled, client-side activity signals may be redundant or conflicting.

---

## Summary of Required Changes

### ADK Library Patches Required (in module cache or vendor):

1. **`internal/llminternal/googlellm/live_connection.go`**: Change `Media: v` -> `Audio: v` for non-3.x models (line ~212)

2. **`server/adkrest/controllers/runtime.go`**: Add `RealtimeInputConfig` to `RunLive` call in `RunLiveHandler`

3. **`server/adkrest/controllers/runtime.go`**: Add `Proactivity` support to `RuntimeAPIControllerConfig` and `LiveRunConfig`

### Application-Level Fixes Applied:

1. Custom WebSocket handler with `RealtimeInputConfig` and `Proactivity.ProactiveAudio = true`
2. `adkEventFromSessionEvent()` conversion function for proper REST API event format
3. Client parser fix: `mimeType` -> `mime_type` in `app.js`
4. `audioContext.resume()` in `startAudioPlayerWorklet()`
5. MIME type change consideration: `audio/l16;rate=16000` instead of `audio/pcm;rate=16000`

---

## Reversion Plan

The current codebase has been modified from the original "bidi reference" (ADK bidi demo reference implementation). To revert:

1. **Restore original `go.mod`** - Remove `google.golang.org/genai` direct dependency, restore `github.com/siuyin/dflt`
2. **Revert `main.go`** to use `controllers.NewRuntimeAPIController` and `controller.RunLiveHandler` 
3. **Remove custom handler** and `adkEventFromSessionEvent` function
4. **Revert `app.js`** - revert `mime_type` -> `mimeType`, remove VAD code, remove `[AUDIO PLAYER]` debug logging
5. **Revert `audio-player.js`** - remove `audioContext.resume()`
6. **Delete** `package.json`, `vitest.config.js`, `app.test.js`, `adk_patch.sh`
7. **Remove** `liveadk-demo` binary, `go.sum`, `node_modules`

---

## Files Modified from Original State

### Modified:
- `go.mod` - changed dependencies
- `cmd/01-liveadk-demo/main.go` - completely rewritten with custom handler
- `cmd/01-liveadk-demo/static/js/app.js` - added VAD, mime_type fix, debug logging
- `cmd/01-liveadk-demo/static/js/audio-player.js` - added AudioContext resume

### Added:
- `cmd/01-liveadk-demo/package.json`
- `cmd/01-liveadk-demo/vitest.config.js`
- `cmd/01-liveadk-demo/static/js/app.test.js`
- `adk_patch.sh` (new - hot-patch script for ADK module cache)
- `adkGoFindings.md` (this file - keep)
- `liveadk-demo` binary, `go.sum`, `node_modules/`

### Module Cache Patch (temporary):
- `~/.go/pkg/mod/google.golang.org/adk/v2@v2.9.2/internal/llminternal/googlellm/live_connection.go` - `Media:` -> `Audio:` (reverts on `go clean -modcache`)

---

## Recommended Long-term Fix

Instead of patching the module cache, vendor the ADK dependency:

```bash
go mod vendor
# Edit vendor/google.golang.org/adk/v2/internal/llminternal/googlellm/live_connection.go
# Edit vendor/google.golang.org/adk/v2/server/adkrest/controllers/runtime.go
go build -mod=vendor ./cmd/01-liveadk-demo
```

Or maintain a fork of ADK with the required fixes and use a `replace` directive in `go.mod`.
