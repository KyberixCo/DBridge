#!/usr/bin/env bash
# Build a branded desktop app from a skin directory.
#
# Usage: ./scripts/build-skin.sh [skin]     (default: default)
#
# The skin's skin.json drives the frontend build (app name, titles) and the Go
# link-time branding (window title, window background, window theme).
set -euo pipefail

cd "$(dirname "$0")/.."

SKIN="${1:-default}"
CONFIG="frontend/src/skins/$SKIN/skin.json"

if [ ! -f "$CONFIG" ]; then
  echo "build-skin: unknown skin \"$SKIN\" ($CONFIG not found)" >&2
  exit 1
fi

read -r BINARY TITLE BACKGROUND THEME < <(
  node -e '
    const c = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
    const value = (v, fallback) => (v === undefined || v === null || v === "" ? fallback : String(v));
    process.stdout.write([
      value(c.binary, "dbridge"),
      value(c.windowTitle, value(c.appName, "DBridge")),
      value(c.windowBackground, "#050505"),
      value(c.theme, "dark"),
    ].join(" "));
  ' "$CONFIG"
)

VITE_SKIN="$SKIN" wails build -o "$BINARY" \
  -ldflags "-X 'main.appTitle=$TITLE' -X main.appBackground=$BACKGROUND -X main.appTheme=$THEME"
