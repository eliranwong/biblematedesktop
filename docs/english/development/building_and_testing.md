# Building, Testing & Signing

## Prerequisites

- **Go 1.23+** (module targets Go 1.26)
- **Node.js 20+**
- **Wails CLI v2** (not v3):
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
  > **Troubleshooting (`open ./build/config.yml: no such file or directory`):** This project uses **Wails v2** (`wails.json`), whereas Wails v3 looks for `./build/config.yml`. If you see this error, check `which wails` and `wails version` to make sure you are running Wails v2 (not v3) and that `$(go env GOPATH)/bin` precedes any v3 binary in your `PATH`.
- **Linux only**: `libgtk-3-dev` and `libwebkit2gtk-4.0-dev` (or `libwebkit2gtk-4.1-dev` with `-tags webkit2_41`)

---

## Development & Production Builds

```bash
# Development mode with hot reload
wails dev

# macOS (Universal binary for Apple Silicon + Intel -> build/bin/BibleMateAI.app)
wails build -platform darwin/universal -clean

# Windows (amd64 + NSIS installer)
wails build -platform windows/amd64 -nsis -clean

# Windows (arm64)
wails build -platform windows/arm64 -clean

# Linux (amd64)
wails build -platform linux/amd64 -clean

# Linux (arm64)
wails build -platform linux/arm64 -clean
```

---

## Running Tests

Run the Go unit/integration test suites and verify the TypeScript + Vite frontend build:

```bash
go test ./internal/parser/ ./internal/db/ . -count=1
cd frontend && npm run build
```

You can also run all Go package tests:
```bash
go test ./... -count=1
```

---

## macOS Code Signing & Notarization

By default, `wails build` only ad-hoc signs `BibleMateAI.app`, which triggers macOS Gatekeeper warnings when downloaded. For public distribution:

### Prerequisites
1. An **Apple Developer Program** membership (\$99/year).
2. A **Developer ID Application** certificate in Keychain (`security find-identity -v -p codesigning`).
3. An **App-Specific Password** from `account.apple.com`.

### Steps
1. Build the Universal app:
   ```bash
   wails build -platform darwin/universal -clean
   ```
2. Sign with Hardened Runtime and timestamp:
   ```bash
   codesign --deep --force --verify --verbose \
     --timestamp \
     --options runtime \
     --sign "Developer ID Application: Your Name (TEAMID)" \
     build/bin/BibleMateAI.app
   ```
3. Zip for notarization with `ditto`:
   ```bash
   ditto -c -k --keepParent build/bin/BibleMateAI.app /tmp/BibleMateAI-notarize.zip
   ```
4. Store notarization credentials once:
   ```bash
   xcrun notarytool store-credentials "AC_PASSWORD" \
     --apple-id "your@email.com" \
     --team-id "TEAMID" \
     --password "xxxx-xxxx-xxxx-xxxx"
   ```
5. Submit, wait, and staple:
   ```bash
   xcrun notarytool submit /tmp/BibleMateAI-notarize.zip --keychain-profile "AC_PASSWORD" --wait
   xcrun stapler staple build/bin/BibleMateAI.app
   ```
