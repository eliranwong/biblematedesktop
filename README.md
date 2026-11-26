# BibleMate AI Desktop

A native, high-performance desktop application for Bible study built with **Go (Wails v2)** and **Vue 3 + Quasar**, directly reusing your existing `~/biblemate/data/` and `~/biblemate/data_custom/` SQLite databases.

## Features

- **Zero Database Migration**: Directly reads `.bible`, `.clause`, `.commentary`, `.lexicon`, `.book`, `.sqlite`, `.data`, `vectors/*.db`, audio, and podcast files in `~/biblemate/data/`.
- **6 Bible Reading Modes**: Standard/Tagged Translations, Original Reader (`ORB`), Original Interlinear (`OIB`), Original Parallel (`OPB`), Original Discourse (`ODB` with dynamic clause injection), and Original Linguistic (`OLB`).
- **Instant Hover Tooltips & Audio**: Sub-2ms in-memory lookup for Hebrew/Greek morphology (`morphology.sqlite`), Strong's lexicons, study notes, and BHS5/OGNT word & lexeme audio.
- **Complete Study Tools & Search**: Commentary, Morphology table (with `.xlsx` export), Cross-References, TSKE, Chapter Comparison, Multi-Tool Grid, Literal/Regex Bible Search, Lexicons, Dictionaries, Encyclopedias, Topics, Characters, Locations, Names, Relationships, Promises, Parallels, Chronology, Timelines, Reading Plan, Reference Books, Indexes, Summaries, Book Analysis, Audio, Podcasts.
- **Local-First Notes**: Verse/chapter/book notes and global Notepad saved locally as Markdown in `~/biblemate/notes/`.
- **Native Exports**: Pure-Go `.txt`, `.docx`, and `.xlsx` exporters with native OS Save dialogs (no external `pandoc` needed).
- **AI Modes & Agentic Workspace**: Streaming Chat, Partner, and Agent modes supporting OpenAI, Anthropic, Gemini, Ollama, Groq, xAI, DeepSeek, Mistral, OpenRouter, plus Agentic Workspace CLI integration (`agy`, `claude`, `codex`, `grok`).

## Building from Source

### Prerequisites
- Go 1.23+
- Node.js 20+
- Wails CLI v2 (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- Linux only: `libgtk-3-dev` and `libwebkit2gtk-4.0-dev` (or `libwebkit2gtk-4.1-dev` with `-tags webkit2_41`)

### Build Commands

```bash
# Development mode with hot reload
wails dev

# Windows (amd64 + NSIS installer)
wails build -platform windows/amd64 -nsis -clean

# macOS (Universal binary for Apple Silicon + Intel)
wails build -platform darwin/universal -clean

# Linux (amd64)
wails build -platform linux/amd64 -clean
```
