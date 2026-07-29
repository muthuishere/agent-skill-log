#!/bin/sh
# install.sh — fetch the latest logrepo release binary for this OS/arch.
# Usage: curl -fsSL https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/install.sh | sh
set -e
REPO="muthuishere/agent-skill-log"
case "$(uname -s)" in
  Darwin) OS=darwin ;;
  Linux)  OS=linux ;;
  *) echo "unsupported OS (Windows: download logrepo_windows_*.exe from releases)"; exit 1 ;;
esac
case "$(uname -m)" in
  arm64|aarch64) ARCH=arm64 ;;
  *)             ARCH=amd64 ;;
esac
DEST="${LOGREPO_BIN_DIR:-$HOME/.local/bin}"
mkdir -p "$DEST"
URL="https://github.com/$REPO/releases/latest/download/logrepo_${OS}_${ARCH}"
echo "downloading $URL"
curl -fsSL -o "$DEST/logrepo" "$URL"
chmod +x "$DEST/logrepo"
echo "installed: $DEST/logrepo ($("$DEST/logrepo" version))"
case ":$PATH:" in
  *":$DEST:"*) ;;
  *) echo "note: add $DEST to your PATH" ;;
esac
