#!/usr/bin/env bash
# Build a branded desktop app from a skin directory.
#
# Usage: ./scripts/build-skin.sh [skin]     (default: default)
#
# The skin's skin.json drives the frontend build (app name, titles) and the Go
# link-time branding (window title, window background, window theme). The macOS
# bundle name comes from wails.json, so the script swaps it for the build and
# restores the original file afterwards.
set -euo pipefail

cd "$(dirname "$0")/.."

SKIN="${1:-default}"
CONFIG="frontend/src/skins/$SKIN/skin.json"

if [ ! -f "$CONFIG" ]; then
  echo "build-skin: unknown skin \"$SKIN\" ($CONFIG not found)" >&2
  exit 1
fi

field() {
  node -p "(() => { const c = require('./$CONFIG'); const v = c.$1; return v === undefined || v === null || v === '' ? '' : String(v); })()"
}

BINARY="$(field binary)"
TITLE="$(field windowTitle)"
BACKGROUND="$(field windowBackground)"
THEME="$(field theme)"

BINARY="${BINARY:-dbridge}"
if [ -z "$TITLE" ]; then TITLE="$(field appName)"; fi
TITLE="${TITLE:-DBridge}"
BACKGROUND="${BACKGROUND:-#050505}"
THEME="${THEME:-dark}"

ORIGINAL_WAILS="$(mktemp)"
cp wails.json "$ORIGINAL_WAILS"
restore() {
  cp "$ORIGINAL_WAILS" wails.json
  rm -f "$ORIGINAL_WAILS"
}
trap restore EXIT

node -e '
  const fs = require("node:fs");
  const [file, name] = process.argv.slice(1);
  const config = JSON.parse(fs.readFileSync(file, "utf8"));
  config.name = name;
  config.outputfilename = name;
  fs.writeFileSync(file, JSON.stringify(config, null, 2) + "\n");
' wails.json "$BINARY"

VITE_SKIN="$SKIN" wails build -tags gotreesitter_no_copyleft -o "$BINARY" \
  -ldflags "-X 'main.appTitle=$TITLE' -X main.appBackground=$BACKGROUND -X main.appTheme=$THEME"
