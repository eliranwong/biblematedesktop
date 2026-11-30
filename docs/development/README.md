# Development Guide

## Architecture Overview

**BibleMate AI Desktop** is built with **Go (Wails v2)** for the native backend and **Vue 3 + Quasar + Pinia + TypeScript** for the frontend.

### Key Stack Components
- **Backend**: Go (`BibleMateDesktop` module), `wails/v2`, `modernc.org/sqlite` (pure-Go SQLite, no CGO required), `xuri/excelize/v2` (native `.xlsx` export), `skip2/go-qrcode` (QR generation), and pure-Go `.docx` / `.txt` exporters.
- **Frontend**: Vue 3, Quasar 2, Vite, Pinia (`appStore.ts`), `marked` (Markdown rendering), `diff` (word-diff highlighting), `leaflet` (OpenStreetMap maps).
- **Local Media Server & Asset Middleware**: Serves `/audio/`, `/bhs5_audio/`, `/ognt_audio/`, `/podcast/`, `/timelines/`, `/bookmedia/`, and `/dbimage/` (extracting blobs from `images.sqlite`).
- **Single-Instance & Deep Links**: Uses Wails `SingleInstanceLock` (`com.eliranwong.biblematedesktop`) and `OnUrlOpen` / `OnSecondInstanceLaunch` to route `biblemate://` links to the active window.

---

## Project Structure

```text
biblematedesktop/
├── main.go                 # Wails app entry, media middleware, optional local HTTP API
├── app.go                  # Bound Go methods exposed to the Vue frontend
├── playlist.go             # Podcast .m3u playlist parser (CR/LF/CRLF/tab)
├── workspace_files.go      # ~/biblemate workspace file browser & editor helpers
├── wails.json              # Wails config (BibleMateAI binary, biblemate:// protocol)
├── internal/
│   ├── ai/                 # Local CLI runners (agy, claude, grok, codex), live transcripts, local lookups
│   ├── api/                # Triple-colon query engine (.help, .resources, verses, search, tools)
│   ├── config/             # UserSettings, highlight palette, resource discovery
│   ├── db/                 # SQLite pool, Bible/tool queries, tooltips, vectors, vocabulary
│   ├── deeplink/           # biblemate:// parser & URL-to-state mapper
│   ├── export/             # Pure-Go .txt, .docx, .xlsx exporters
│   ├── i18n/               # English, Traditional Chinese, Simplified Chinese bundles
│   ├── install/            # GitHub manifest check, download, and unpacker
│   ├── notes/              # Local Markdown notes, zip archive, Google Drive two-way sync
│   ├── parser/             # Reference parser, chapter Markdown, HTML/study sanitizers, word diff
│   └── staticdata/         # Embedded chronology, names, locations, CR books
└── frontend/
    └── src/
        ├── App.vue         # Main two-pane shell, toolbar, splitter, shortcuts
        ├── stores/         # Pinia store (appStore.ts)
        ├── composables/    # Event wiring, tooltips, original-language highlights, sync scroll
        └── components/     # BibleReaderView, AiChatView, SettingsDialog, tools/, search/
```

---

## Building & Running Tests

### Development Mode
```bash
wails dev
```

### Production Builds
```bash
# macOS (Universal)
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

### Verification Tests
Run Go unit/integration tests and verify the TypeScript + Vite frontend build:
```bash
go test ./internal/parser/ ./internal/db/ . -count=1
cd frontend && npm run build
```
