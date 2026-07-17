#!/usr/bin/env bash
# Builds GitDateEditor for the OS you're currently running on.
#
# IMPORTANT: since the app now embeds a native webview window, it uses CGO
# and links against the OS's own GUI/webview libraries. That means (unlike
# the old pure-Go version) you can no longer cross-compile all platforms
# from one machine with a single script - you build natively on each OS,
# or use the GitHub Actions workflow in .github/workflows/build.yml, which
# builds all three platforms for you automatically on Anthropic^H^H^H GitHub's
# own Windows/macOS/Linux runners.
set -e

mkdir -p dist
export CGO_ENABLED=1

os="$(uname -s)"
case "$os" in
  Linux*)
    echo "Building for Linux (host)..."
    echo "(requires: sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev  -- or the equivalent on your distro)"
    go build -o dist/GitDateEditor-linux-amd64 .
    ;;
  Darwin*)
    arch="$(uname -m)"
    if [ "$arch" = "arm64" ]; then
      echo "Building for macOS (Apple Silicon, host)..."
      go build -o dist/GitDateEditor-macos-arm64 .
    else
      echo "Building for macOS (Intel, host)..."
      go build -o dist/GitDateEditor-macos-amd64 .
    fi
    ;;
  *)
    echo "Unrecognized OS '$os'. Run this on Linux or macOS, or use build.ps1 on Windows."
    exit 1
    ;;
esac

echo "Done. Binary is in ./dist"
