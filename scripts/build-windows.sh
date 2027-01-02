#!/usr/bin/env bash
# Build the Windows desktop app from a skin directory.
#
# Usage: ./scripts/build-windows.sh [skin] [--arch amd64|arm64] [--nsis]
#
#   skin       default (default) or sdevtool
#   --arch     Windows architecture to target (default: amd64)
#   --nsis     Also generate the NSIS installer (requires makensis in PATH)
#
# Works from macOS, Linux and Git Bash on Windows. The skin's skin.json drives
# the frontend build (VITE_SKIN, app name, titles) and the Go link-time branding
# (window title, window background, window theme). The Windows executable and
# resource metadata take their name from wails.json, so the script swaps it for
# the build and restores the original file afterwards.
set -euo pipefail

cd "$(dirname "$0")/.."

SKIN="default"
ARCH="amd64"
NSIS=0

while [ $# -gt 0 ]; do
  case "$1" in
    default|sdevtool)
      SKIN="$1"
      shift
      ;;
    --arch)
      if [ $# -lt 2 ]; then
        echo "build-windows: --arch needs amd64 or arm64" >&2
        exit 1
      fi
      ARCH="$2"
      shift 2
      ;;
    --nsis|-nsis)
      NSIS=1
      shift
      ;;
    -h|--help)
      sed -n '2,13p' "$0"
      exit 0
      ;;
    *)
      echo "build-windows: unknown argument \"$1\"" >&2
      echo "usage: $0 [default|sdevtool] [--arch amd64|arm64] [--nsis]" >&2
      exit 1
      ;;
  esac
done

case "$ARCH" in
  amd64|arm64) ;;
  *)
    echo "build-windows: unsupported architecture \"$ARCH\" (use amd64 or arm64)" >&2
    exit 1
    ;;
esac

CONFIG="frontend/src/skins/$SKIN/skin.json"
if [ ! -f "$CONFIG" ]; then
  echo "build-windows: unknown skin \"$SKIN\" ($CONFIG not found)" >&2
  exit 1
fi

if [ "$NSIS" = "1" ] && ! command -v makensis >/dev/null 2>&1; then
  echo "build-windows: --nsis requires makensis (NSIS) in PATH" >&2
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

WAILS_ARGS=(
  build
  -platform "windows/$ARCH"
  -skipbindings
  -tags gotreesitter_no_copyleft
  -o "$BINARY.exe"
  -ldflags "-X 'main.appTitle=$TITLE' -X main.appBackground=$BACKGROUND -X main.appTheme=$THEME"
)
if [ "$NSIS" = "1" ]; then
  WAILS_ARGS+=(-nsis)
fi

VITE_SKIN="$SKIN" wails "${WAILS_ARGS[@]}"

OUTPUT="build/bin/$BINARY.exe"
if [ -f "$OUTPUT" ]; then
  echo "build-windows: $SKIN skin -> $OUTPUT"
else
  echo "build-windows: build finished but $OUTPUT was not found" >&2
  exit 1
fi
