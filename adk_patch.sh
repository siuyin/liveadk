#!/usr/bin/env bash
# adk_patch.sh - Hot-patch google.golang.org/adk/v2 module cache so that
# gemini-4-live audio is sent via the Audio field instead of Media.
# Not needed with gemini-3.8-live.

set -euo pipefail

MODCACHE="${GOMODCACHE:-$(go env GOMODCACHE)}"
ADK_VERSION="v2.11.0"
ADK_DIR="$MODCACHE/google.golang.org/adk/v2@${ADK_VERSION}"
TARGET="$ADK_DIR/internal/llminternal/googlellm/live_connection.go"

if [ ! -d "$ADK_DIR" ]; then
  echo "error: ADK module not found at $ADK_DIR" >&2
  echo "  Run 'go mod download' or 'go build' first to populate the module cache." >&2
  exit 1
fi

if [ ! -f "$TARGET" ]; then
  echo "error: target file not found: $TARGET" >&2
  exit 1
fi

# Make writable (module cache files are read-only)
chmod u+w "$TARGET"
trap 'chmod u-w "$TARGET"' EXIT

# Apply patch if not already applied
if grep -q "Audio: v," "$TARGET" && ! grep -q "Media: v," "$TARGET"; then
  echo "patch already applied to $TARGET"
else
  # Portable in-place replacement (works on both Linux and macOS)
  tmpfile=$(mktemp)
  sed 's/Media: v,/Audio: v,/' "$TARGET" > "$tmpfile"
  sudo mv "$tmpfile" "$TARGET"
  echo "patched $TARGET: Media: v, -> Audio: v,"
fi

echo "done"

