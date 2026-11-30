# BibleMate AI Desktop

[![Go Version](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go)](https://go.dev/)
[![Wails v2](https://img.shields.io/badge/Wails-v2-DF0000)](https://wails.io/)
[![Vue 3 + Quasar](https://img.shields.io/badge/Vue%203-Quasar-1976D2?logo=vuedotjs)](https://quasar.dev/)

**A native, local-first, AI-powered Bible study desktop application built with Go (Wails v2) and Vue 3 + Quasar.**

**BibleMate AI Desktop** (`BibleMateAI` / `BibleMateAI.app`) brings together deep biblical scholarship, instant in-memory original-language analysis, local-first study notes, native exports, and agentic AI CLI workflows in a fast, distraction-free two-pane desktop workspace. It directly uses the `~/biblemate/data/` and `~/biblemate/data_custom/` SQLite libraries with **zero database migration**.

---

## Key Features

### Native Two-Pane Workspace
- **Resizable Split View**: Drag the divider between the Bible pane and the Study Tools pane; your preferred width is saved automatically. Switch anytime between **Bible Only**, **Split (Both)**, and **Tools Only** layouts.
- **Up to 10 Bible Tabs & 10 Tool Tabs**: Configure default tab counts in Settings, reorder tabs, close other tabs, or open a **Multi-Tool Workspace** with 1–5 columns, adjustable pane heights (`0.5x`–`2.5x`), and built-in presets (*Chapter Study*, *Verse Deep Dive*, *Word & Topic Study*, *Study & Notes*) plus custom saved presets.
- **Synchronized Navigation & History**: Back/Forward navigation (`Alt+Left` / `Alt+Right`), synced scrolling between panes and tools, dynamic window title (`[NET] John 3:16 · Commentary`), and full **English**, **Traditional Chinese (繁體中文)**, and **Simplified Chinese (简体中文)** localization.

### 6 Bible Reading Modes & Original Languages
- **Standard & Tagged Translations**: Continuous prose paragraphs, section headings, poetry indentation, red-letter words of Jesus, footnotes, cross-reference links, and translation-specific book lists (including Apocrypha/deuterocanonical books and NT-only texts).
- **5 Original-Language Modes**:
  - `ORB` — Original Reader Bible (BHS5 Hebrew RTL / OGNT Greek LTR)
  - `OIB` — Original Interlinear Bible (word-by-word lexeme, Strong's link, gloss)
  - `OPB` — Original Parallel Bible (original text alongside 2 OT + 2 NT clause translations)
  - `ODB` — Original Discourse Bible (dynamic clause injection, main-verb underlining, speech/quotation styling, 1 OT + 1 NT translation)
  - `OLB` — Original Linguistic Bible (interactive `c1`/`°°` clause highlighting)
- **Instant Hover Tooltips & Audio**: Sub-2ms in-memory lookups for Hebrew/Greek morphology (`morphology.sqlite`), Strong's lexicons, study notes, and BHS5/OGNT word & lexeme pronunciation audio.
- **Mutual Highlighting**: Hovering a Hebrew or Greek word highlights its clause, matching Strong's/lexical occurrences across parallel panes, and the focal word.

### Complete Study Tools & Search
- **Commentaries & Analysis**: 30+ classic commentaries (Barnes, Henry, Clarke, Gill, Calvin, Pulpit, etc.) + AI Commentaries, **Book Analysis** (10 structured sections), **Chapter Summaries**, and **Parousia** teaching outlines.
- **Cross-References & Treasury**: ScrollMapper cross-reference expansion with book/chapter distribution bar charts (PNG exportable), filtering, and **Treasury of Scripture Knowledge (TSKe)** with clickable person/place/Strong's links.
- **Morphology & Indexes**: Per-word morphology cards with tag filtering and parsing breakdowns; **Book, Chapter, and Verse Indexes** with People Relationship Graphs, Chapter Maps, and Original/Translation Vocabulary (with `1x` hapax and `2-3x` rare word badges).
- **Comparison**: Sticky **Chapter Comparison** table (Verse-by-Verse with English & Chinese word-diff highlighting, or Side-by-Side) and **Verse Comparison** across up to 6 translations.
- **Search**: Literal, Regular Expression, and **Semantic Search** (via local Ollama `paraphrase-multilingual` embeddings), plus Promises, Parallels, Topics, Characters, Locations, **Bible Names** (2,619+ names), **Relationships** (interactive Family Graph), **Maps** (OpenStreetMap + Leaflet with distance measurement), **Dictionaries**, **Encyclopedias**, **Lexicons**, **Chronology**, **Timelines**, **365-Day Reading Plan**, and **Reference Books** (`.book`).
- **Audio & Podcasts**: Numeric-sorted **Bible Audio** (including BHS5/OGNT word-by-word verse playback, `0.75×`–`2×` speed, loop, and on-demand downloads) and **Bible Podcast** (classic Mac `.m3u` playlist support, chapter 0 overviews, auto-advance).

### Local-First Notes, Native Exports & Deep Links
- **Markdown Notes & Sync**: Verse, chapter, and book notes plus a global **Notepad** saved locally in `~/biblemate/notes/`, with live reference linking, note indicators in the Bible text, optional two-way **Google Drive** sync, and `.zip` archive import/export.
- **Pure-Go Native Exports**: Export chapters, search results, cross-references, commentaries, morphology tables, indexes, and timelines as `.txt`, `.docx`, `.xlsx`, or `.png` using native OS Save dialogs—no `pandoc` required.
- **Deep Links & Local HTTP API**: Open and share `biblemate://` links and QR codes, and optionally enable the local REST API (`127.0.0.1:33355/api/data`).

### BibleMate Agents
- Unified **BibleMate Agents** panel integrating your signed-in local AI CLIs: **Antigravity (`agy`)**, **Claude Code (`claude`)**, **Grok Build (`grok`)**, and **Codex (`codex`)**.
- Runs inside `~/biblemate` using each CLI's workspace personas, skills, and `/` slash commands, with live thinking/tool/system-log panels, text/verse quoting, workspace file browsing/editing, and instant local `/bible`, `/commentary`, `/lexicon`, `/search`, `/summary`, `/analysis`, and `/testimony` lookups.

---

## Download & Install

Prebuilt binaries are available in [`build/bin/`](build/bin/README.md):

| Platform | Architecture | Download / Install |
| :--- | :--- | :--- |
| **Windows** | `x86-64` (64-bit) | Download and unzip [`BibleMateAI.exe.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Windows/BibleMateAI.exe.zip) |
| **Windows (ARM64)** | `arm64` | Download and unzip [`BibleMateAI.exe.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Windows-arm/BibleMateAI.exe.zip) |
| **macOS** | Universal (`x86_64` Intel + `arm64` Apple Silicon) | Download and unzip [`BibleMateAI.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/macOS/BibleMateAI.zip) |
| **Linux** | `x86-64` (64-bit) | Run the `x86-64` installer below, or download [`BibleMateAI.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Linux/BibleMateAI.zip) |
| **Linux (ARM64)** | `arm64` / `aarch64` | Run the ARM64 installer below, or download [`BibleMateAI.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Linux-arm/BibleMateAI.zip) |

### Linux One-Line Installer (Ubuntu / Desktop)
**`x86-64`:**
```bash
curl -fsSL https://raw.githubusercontent.com/eliranwong/biblematedesktop/main/build/bin/Linux/install.sh | bash
```

**ARM64 (`aarch64`):**
```bash
curl -fsSL https://raw.githubusercontent.com/eliranwong/biblematedesktop/main/build/bin/Linux-arm/install.sh | bash
```
This downloads `BibleMateAI`, installs it to `~/.local/bin/`, and sets up the application icon and `.desktop` launcher entry. See [build/bin/README.md](build/bin/README.md) for manual instructions and macOS Gatekeeper notes.

---

## Quick Start

### 1. First Launch & Automatic Library Setup
When you launch **BibleMate AI Desktop**, it automatically checks `~/biblemate/data/`:
- If libraries are missing or updated on GitHub, the built-in **Library Setup** downloads and unpacks the Bible databases, podcast playlists, default audio (`NET`, `OHGB`, `BHS5`, `OGNT`), and agent workspace into `~/biblemate/`.
- Existing libraries are recognized automatically without re-downloading.
- If you are offline and libraries are already present, the app launches immediately using your local files.

### 2. Enable Semantic Search (Optional)
Semantic search across verses, dictionaries, encyclopedias, topics, promises, parallels, and names uses a local [Ollama](https://ollama.com/download) embedding model:

```bash
ollama pull paraphrase-multilingual
```

### 3. Enable BibleMate Agents (Optional)
Install and sign in to at least one supported CLI tool on your system:
- **Antigravity** (`agy`)
- **Claude Code** (`claude`)
- **Grok Build** (`grok`)
- **Codex** (`codex`)

BibleMate AI Desktop automatically detects installed CLIs on `PATH`, `~/.local/bin`, `~/.grok/bin`, `/opt/homebrew/bin`, `/usr/local/bin`, and `~/.nvm`.

---

## Documentation

Read the standalone, comprehensive documentation in [docs/README.md](docs/README.md):

| Section | Description |
|---|---|
| [Basics](docs/basics/README.md) | First run, library setup, navigation, Quick Search, shortcuts, languages & appearance |
| [Layout & Workspace](docs/layout/README.md) | Two-pane layout, tabs, Left Drawer, and Multi-Tool Workspace |
| [Bibles & Original Languages](docs/bibles/README.md) | Translations, `ORB`, `OIB`, `OPB`, `ODB`, `OLB`, tooltips, and mutual highlighting |
| [Study Tools](docs/tools/README.md) | Commentaries, Analysis, Cross-References, Morphology, Indexes, Comparison, Audio, Notes |
| [Search & Reference](docs/search/README.md) | Verse search (Literal/Regex/Semantic), Lexicons, Dictionaries, Maps, Family Graph |
| [BibleMate Agents](docs/agents/README.md) | Local CLI agents (`agy`, `claude`, `grok`, `codex`), personas, skills, slash commands |
| [Integrations & API](docs/integrations/README.md) | `data_custom/`, Google Drive sync, `biblemate://` deep links, Local HTTP API |
| [Settings Reference](docs/settings/README.md) | Complete guide to Settings and `~/biblemate/settings.json` |
| [Development & Building](docs/development/README.md) | Architecture, Go/Wails + Vue/Quasar stack, building from source, running tests |

---

## Building from Source

### Prerequisites
- **Go 1.23+** (module targets Go 1.26)
- **Node.js 20+**
- **Wails CLI v2**: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- **Linux only**: `libgtk-3-dev` and `libwebkit2gtk-4.0-dev` (or `libwebkit2gtk-4.1-dev` with `-tags webkit2_41`)

### Build Commands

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

### Running Tests

```bash
go test ./internal/parser/ ./internal/db/ . -count=1
cd frontend && npm run build
```
