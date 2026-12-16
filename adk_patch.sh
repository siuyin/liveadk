#!/usr/bin/env bash
# adk_patch.sh - Hot-patch google.golang.org/adk/v2 module cache so that
# gemini-4-live audio is sent via the Audio field instead of Media.
#
# ADK v2.9.2 sends PCM audio in genai.LiveRealtimeInput.Media for non-3.x
# models (e.g. gemini-4-live). Gemini Live expects audio in the Audio field,
# so it accepts the connection but ignores the audio and never responds.
#
# This patch changes Media: v -> Audio: v in the module cache copy of
# internal/llminternal/googlellm/live_connection.go.
#
# NOTE: The patch is lost if you run `go clean -modcache` or upgrade ADK.
# Re-run this script after those events.
#
# Runs inside docker (per AGENTS.md) where the Go module cache is mounted.

set -euo pipefail

docker exec nvim bash -lc '
set -euo pipefail

MODCACHE="${GOMODCACHE:-$HOME/go/pkg/mod}"
ADK_DIR="$MODCACHE/google.golang.org/adk/v2@v2.9.2"
TARGET="$ADK_DIR/internal/llminternal/googlellm/live_connection.go"

if [ ! -d "$ADK_DIR" ]; then
  echo "error: ADK module not found at $ADK_DIR" >&2
  echo "  Run '\''go mod download'\'' or '\''go build'\'' first to populate the module cache." >&2
  exit 1
fi

if [ ! -f "$TARGET" ]; then
  echo "error: target file not found: $TARGET" >&2
  exit 1
fi

# Make writable (module cache files are read-only)
chmod u+w "$TARGET"

# Apply patch if not already applied
if grep -q "Audio: v," "$TARGET" && ! grep -q "Media: v," "$TARGET"; then
  echo "patch already applied to $TARGET"
else
  sed -i '\''s/Media: v,/Audio: v,/'\'' "$TARGET"
  echo "patched $TARGET: Media: v, -> Audio: v,"
fi

# Restore read-only
chmod u-w "$TARGET"

echo "done"
'
