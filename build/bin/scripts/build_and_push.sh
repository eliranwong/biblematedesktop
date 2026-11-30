#!/usr/bin/env bash
set -euo pipefail

export PATH="/opt/homebrew/bin:/usr/local/bin:$HOME/go/bin:$PATH"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
BIN_DIR="$REPO_ROOT/build/bin"

COMMIT_MSG="${1:-chore: rebuild macOS and Windows binaries}"

for cmd in wails zip unzip ditto git; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Error: '$cmd' is required but not found in PATH." >&2
    exit 1
  fi
done

cd "$REPO_ROOT"

mkdir -p "$BIN_DIR/macOS" "$BIN_DIR/Windows" "$BIN_DIR/Windows-arm"

echo "==> Building macOS (darwin/universal)..."
wails build -platform darwin/universal
rm -f "$BIN_DIR/macOS/BibleMateAI.zip"
ditto -c -k --keepParent "$BIN_DIR/BibleMateAI.app" "$BIN_DIR/macOS/BibleMateAI.zip"
unzip -tq "$BIN_DIR/macOS/BibleMateAI.zip"

echo "==> Building Windows (windows/amd64)..."
wails build -platform windows/amd64
rm -f "$BIN_DIR/Windows/BibleMateAI.exe.zip"
(cd "$BIN_DIR" && zip -q Windows/BibleMateAI.exe.zip BibleMateAI.exe)
unzip -tq "$BIN_DIR/Windows/BibleMateAI.exe.zip"

echo "==> Building Windows (windows/arm64)..."
wails build -platform windows/arm64
rm -f "$BIN_DIR/Windows-arm/BibleMateAI.exe.zip"
(cd "$BIN_DIR" && zip -q Windows-arm/BibleMateAI.exe.zip BibleMateAI.exe)
unzip -tq "$BIN_DIR/Windows-arm/BibleMateAI.exe.zip"

echo "==> Staging, committing, and pushing archives..."
git add \
  build/bin/macOS/BibleMateAI.zip \
  build/bin/Windows/BibleMateAI.exe.zip \
  build/bin/Windows-arm/BibleMateAI.exe.zip

if git diff --cached --quiet; then
  echo "No changes to the binary archives; skipping commit and push."
  exit 0
fi

git commit -m "$COMMIT_MSG"
git push

echo "==> Done!"
